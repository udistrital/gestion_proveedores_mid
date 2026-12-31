package config

import (
	"strings"
	"testing"
)

func TestCargarOverridesInfoComplementaria(t *testing.T) {
	configurar(t, map[string]string{
		"MID_INFOCOMP_DESCRIPCION": "53",
		"MID_INFOCOMP_EPS":         "308",
	})
	overrides, err := CargarOverridesInfoComplementaria()
	if err != nil {
		t.Fatalf("CargarOverridesInfoComplementaria no debe fallar: %v", err)
	}
	if overrides["DESCRIPCIÓN"] != 53 || overrides["EPS"] != 308 {
		t.Fatalf("overrides inesperados: %+v", overrides)
	}
	if _, existe := overrides["MIGRANTE"]; existe {
		t.Fatalf("MIGRANTE no estaba definido: %+v", overrides)
	}
}

func TestCargarOverridesInfoComplementariaRechazaValorInvalido(t *testing.T) {
	configurar(t, map[string]string{"MID_INFOCOMP_MIGRANTE": "abc"})
	_, err := CargarOverridesInfoComplementaria()
	if err == nil {
		t.Fatal("se esperaba error para un override inválido")
	}
	if !strings.Contains(err.Error(), "MID_INFOCOMP_MIGRANTE") {
		t.Fatalf("el error debe nombrar la variable: %v", err)
	}
}
