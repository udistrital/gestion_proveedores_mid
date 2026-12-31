package clients

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestHTTPClientPropagaAuthorizationDesdeContexto(t *testing.T) {
	const token = "Bearer token-ficticio-prueba"

	var receivedAuthorization string

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedAuthorization = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"resultado": "ok"})
	}))
	defer server.Close()

	ctx := context.WithValue(context.Background(), "Authorization", token)

	client := HTTPClient{}

	var response map[string]string

	_, err := client.Get(ctx, server.URL, &response)
	if err != nil {
		t.Fatalf("la petición HTTP falló: %v", err)
	}

	if receivedAuthorization != token {
		t.Fatalf(
			"Authorization recibido incorrecto: esperado %q, recibido %q",
			token,
			receivedAuthorization,
		)
	}

	if response["resultado"] != "ok" {
		t.Fatalf("respuesta inesperada: %#v", response)
	}
}

func servidorFijo(t *testing.T, status int, cuerpo string) string {
	t.Helper()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Total-Count", "7")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(cuerpo))
	}))
	t.Cleanup(server.Close)
	return server.URL
}

func TestHTTPClientRechazoDevuelveHTTPStatusError(t *testing.T) {
	for _, status := range []int{400, 404, 409, 500} {
		url := servidorFijo(t, status, `{"Message":"detalle interno"}`)
		var respuesta any
		obtenido, err := HTTPClient{}.Post(context.Background(), url, map[string]int{"Id": 1}, &respuesta)

		var statusErr *HTTPStatusError
		if !errors.As(err, &statusErr) || statusErr.StatusCode != status || obtenido != status {
			t.Errorf("HTTP %d: status=%d err=%v", status, obtenido, err)
		}
	}
}

func TestHTTPClientSinContenidoNoEsError(t *testing.T) {
	var respuesta any
	if status, err := (HTTPClient{}).Get(context.Background(), servidorFijo(t, 204, ""), &respuesta); status != 204 || err != nil {
		t.Errorf("204: status=%d err=%v", status, err)
	}
	for _, cuerpo := range []string{"", "eliminado", `{"Id":1}`} {
		if status, err := (HTTPClient{}).Delete(context.Background(), servidorFijo(t, 200, cuerpo), nil); status != 200 || err != nil {
			t.Errorf("sin target, cuerpo %q: status=%d err=%v", cuerpo, status, err)
		}
	}
}

func TestHTTPClientRespuestaInvalida(t *testing.T) {
	var respuesta any
	status, err := HTTPClient{}.Get(context.Background(), servidorFijo(t, 200, "<html>"), &respuesta)
	var statusErr *HTTPStatusError
	if status != 200 || err == nil || errors.As(err, &statusErr) {
		t.Errorf("status=%d err=%v", status, err)
	}
}

func TestHTTPClientGetWithTotalCount(t *testing.T) {
	var respuesta []any
	status, total, err := HTTPClient{}.GetWithTotalCount(context.Background(), servidorFijo(t, 200, "[]"), &respuesta)
	if status != 200 || total != 7 || err != nil {
		t.Errorf("status=%d total=%d err=%v", status, total, err)
	}
}

func TestHTTPClientFalloDeConexionNoExponeURL(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	url := server.URL
	server.Close()

	var respuesta any
	status, err := HTTPClient{}.Get(context.Background(), url+"/v1/x?query=Numero:1012345678", &respuesta)
	if status != 0 || err == nil {
		t.Fatalf("status=%d err=%v", status, err)
	}
	if strings.Contains(err.Error(), "1012345678") {
		t.Errorf("el error expone la consulta: %v", err)
	}
}

func TestHTTPClientConservaTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(2 * time.Second):
		}
	}))
	defer server.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	var respuesta any
	if _, err := (HTTPClient{}).Get(ctx, server.URL, &respuesta); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("se esperaba DeadlineExceeded; se recibió %v", err)
	}
}
