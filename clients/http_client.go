// Package clients contiene el cliente HTTP con el que el MID consume los
// servicios externos.
package clients

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	neturl "net/url"

	"github.com/udistrital/utils_oas/v2/request"
)

// HTTPStatusError representa una respuesta HTTP no exitosa de un servicio
// externo. No incluye la URL ni el cuerpo remoto para no filtrar datos internos.
type HTTPStatusError struct {
	StatusCode int
}

func (e *HTTPStatusError) Error() string {
	return fmt.Sprintf("el servicio externo respondió HTTP %d", e.StatusCode)
}

// HTTPClient centraliza el consumo HTTP de servicios externos. Las peticiones
// se hacen con utils_oas/request, que reenvía el encabezado Authorization del
// contexto y registra cada llamada en AWS X-Ray.
type HTTPClient struct{}

// Get realiza una petición GET y decodifica la respuesta JSON.
func (c HTTPClient) Get(
	ctx context.Context,
	url string,
	target any,
) (int, error) {
	status, err := request.GetWithContext(ctx, url, destino(target))
	return status, traducirError(status, target, err)
}

// GetWithTotalCount realiza GET y lee el encabezado Total-Count.
func (c HTTPClient) GetWithTotalCount(
	ctx context.Context,
	url string,
	target any,
) (int, int, error) {
	status, total, err := request.GetWithTotalCount(ctx, url, destino(target))
	return status, total, traducirError(status, target, err)
}

// Post envía un cuerpo JSON mediante POST.
func (c HTTPClient) Post(
	ctx context.Context,
	url string,
	body any,
	target any,
) (int, error) {
	status, err := request.PostWithContext(ctx, url, body, destino(target))
	return status, traducirError(status, target, err)
}

// Put envía un cuerpo JSON mediante PUT.
func (c HTTPClient) Put(
	ctx context.Context,
	url string,
	body any,
	target any,
) (int, error) {
	status, err := request.PutWithContext(ctx, url, body, destino(target))
	return status, traducirError(status, target, err)
}

// Patch envía un cuerpo JSON mediante PATCH.
func (c HTTPClient) Patch(
	ctx context.Context,
	url string,
	body any,
	target any,
) (int, error) {
	status, err := request.PatchWithContext(ctx, url, body, destino(target))
	return status, traducirError(status, target, err)
}

// Delete realiza una petición DELETE.
func (c HTTPClient) Delete(
	ctx context.Context,
	url string,
	target any,
) (int, error) {
	status, err := request.DeleteWithContext(ctx, url, destino(target))
	return status, traducirError(status, target, err)
}

// destino devuelve dónde decodificar la respuesta. La librería siempre
// decodifica, así que un target nil se reemplaza por uno descartable.
func destino(target any) any {
	if target == nil {
		return new(any)
	}
	return target
}

// traducirError lleva el error de utils_oas/request al contrato del MID.
func traducirError(status int, target any, err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, request.ErrResponseDecode) {
		// Sin target o sin contenido no hay respuesta que interpretar.
		if target == nil || status == http.StatusNoContent {
			return nil
		}
		return fmt.Errorf("no se pudo interpretar la respuesta JSON: %w", err)
	}

	if status != 0 {
		return &HTTPStatusError{StatusCode: status}
	}

	// *url.Error incluye la URL completa, con posibles datos sensibles en la
	// query (por ejemplo el número de documento). Se conserva solo la causa.
	var urlErr *neturl.Error
	if errors.As(err, &urlErr) && urlErr.Err != nil {
		err = urlErr.Err
	}
	return fmt.Errorf("falló la petición al servicio externo: %w", err)
}
