package config

import (
	"strings"
	"testing"
)

func TestCargarCodigos(t *testing.T) {
	configurar(t, map[string]string{
		"MID_TIPO_PROVEEDOR_NATURAL":  "1",
		"MID_TIPO_PROVEEDOR_JURIDICO": "2",
		"MID_GRUPO_CARGO":             "Grupo_5",
	})
	codigos, err := CargarCodigos()
	if err != nil {
		t.Fatal(err)
	}
	if codigos.TipoProveedorNatural != 1 || codigos.TipoProveedorJuridico != 2 || codigos.GrupoCargo != "Grupo_5" {
		t.Errorf("códigos inesperados: %+v", codigos)
	}
}

func TestCargarCodigosRechazaTipoInvalido(t *testing.T) {
	for _, valor := range []string{"", "abc", "0", "-1"} {
		configurar(t, map[string]string{
			"MID_TIPO_PROVEEDOR_NATURAL":  "1",
			"MID_TIPO_PROVEEDOR_JURIDICO": valor,
		})
		if _, err := CargarCodigos(); err == nil || !strings.Contains(err.Error(), "MID_TIPO_PROVEEDOR_JURIDICO") {
			t.Errorf("valor %q: error inesperado: %v", valor, err)
		}
	}
}
