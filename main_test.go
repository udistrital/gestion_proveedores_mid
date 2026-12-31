package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/udistrital/utils_oas/v2/auditoria"
)

var middlewareProbeExecuted bool

type middlewareProbeController struct {
	beego.Controller
}

func (c *middlewareProbeController) Get() {
	middlewareProbeExecuted = true
	c.Ctx.Output.Body([]byte("controller reached"))
}

func TestAuthMiddlewareRejectsMissingAuthorization(t *testing.T) {
	previousRunMode := beego.BConfig.RunMode
	beego.BConfig.RunMode = beego.PROD
	defer func() {
		beego.BConfig.RunMode = previousRunMode
	}()

	middlewareProbeExecuted = false

	auditoria.InitWithAuthEnforcer()

	const route = "/v1/__test_auth_enforcer"
	beego.Router(route, &middlewareProbeController{}, "get:Get")
	defer beego.UnregisterFixedRoute(route, "GET")

	req := httptest.NewRequest(http.MethodGet, route, nil)
	rec := httptest.NewRecorder()

	beego.BeeApp.Handlers.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf(
			"se esperaba HTTP %d sin Authorization; se recibió HTTP %d. Respuesta: %s",
			http.StatusUnauthorized,
			rec.Code,
			rec.Body.String(),
		)
	}

	if middlewareProbeExecuted {
		t.Fatal("el controlador se ejecutó pese a no existir Authorization")
	}
}

type authContextProbeController struct {
	beego.Controller
}

func (c *authContextProbeController) Get() {
	token, _ := c.Ctx.Request.Context().Value("Authorization").(string)
	c.Ctx.Output.Body([]byte(token))
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

// TestAuthMiddlewareDejaTokenEnContexto comprueba que auditoria deja el
// encabezado Authorization en el contexto de la petición, de donde lo toman los
// clientes HTTP para reenviarlo a los CRUD. La validación del token se simula.
func TestAuthMiddlewareDejaTokenEnContexto(t *testing.T) {
	const token = "Bearer token-prueba"

	previousRunMode := beego.BConfig.RunMode
	previousTransport := http.DefaultTransport
	beego.BConfig.RunMode = beego.PROD
	http.DefaultTransport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"sub":"usuario-prueba"}`)),
			Request:    r,
		}, nil
	})
	defer func() {
		beego.BConfig.RunMode = previousRunMode
		http.DefaultTransport = previousTransport
	}()

	auditoria.InitWithAuthEnforcer()

	const route = "/v1/__test_auth_context"
	beego.Router(route, &authContextProbeController{}, "get:Get")
	defer beego.UnregisterFixedRoute(route, "GET")

	// La segunda petición toma el usuario del caché de auditoria.
	for _, caso := range []string{"token nuevo", "token en caché"} {
		req := httptest.NewRequest(http.MethodGet, route, nil)
		req.Header.Set("Authorization", token)
		rec := httptest.NewRecorder()

		beego.BeeApp.Handlers.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK || rec.Body.String() != token {
			t.Errorf("%s: se esperaba HTTP 200 y %q; se recibió HTTP %d y %q",
				caso, token, rec.Code, rec.Body.String())
		}
	}
}
