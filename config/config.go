package config

import (
	"strings"

	beego "github.com/beego/beego/v2/server/web"
)

// Config contiene la configuración de los servicios consumidos por gestion_proveedores_mid.
type Config struct {
	TercerosCRUDURL        string
	ParametrosCRUDURL      string
	GestionPersonasCRUDURL string
	UbicacionesCRUDURL     string
}

// Valor lee una clave de conf/app.conf sin espacios alrededor. Las claves de
// catálogo se llaman igual que la variable de entorno que las alimenta. Si no
// existe, devuelve una cadena vacía.
func Valor(clave string) string {
	valor, _ := beego.AppConfig.String(clave)
	return strings.TrimSpace(valor)
}

// Load lee de conf/app.conf las URL de los servicios. Beego resuelve las
// variables de entorno.
func Load() Config {
	return Config{
		TercerosCRUDURL:        Valor("TercerosCrudHost"),
		ParametrosCRUDURL:      Valor("ParamtrosCrudHost"),
		GestionPersonasCRUDURL: Valor("GestionProveedoresCrudHost"),
		UbicacionesCRUDURL:     Valor("UbicacionesCrudHost"),
	}
}
