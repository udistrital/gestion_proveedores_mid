package config

import (
	"testing"

	beego "github.com/beego/beego/v2/server/web"
)

func TestLoadLeeLasURLDeAppConf(t *testing.T) {
	t.Setenv("TERCEROS_CRUD_SERVICE", "http://terceros")
	t.Setenv("PARAMETROS_CRUD_SERVICE", "http://parametros")
	t.Setenv("GESTION_PROVEEDORES_CRUD_SERVICE", "http://proveedores")
	t.Setenv("UBICACIONES_CRUD_SERVICE", "http://ubicaciones/v1")
	anterior := beego.AppConfig
	t.Cleanup(func() { beego.AppConfig = anterior })
	if err := beego.LoadAppConfig("ini", "../conf/app.conf"); err != nil {
		t.Fatal(err)
	}

	esperado := Config{
		TercerosCRUDURL:        "http://terceros",
		ParametrosCRUDURL:      "http://parametros",
		GestionPersonasCRUDURL: "http://proveedores",
		UbicacionesCRUDURL:     "http://ubicaciones/v1",
	}
	if cfg := Load(); cfg != esperado {
		t.Errorf("Load() = %+v, se esperaba %+v", cfg, esperado)
	}
}
