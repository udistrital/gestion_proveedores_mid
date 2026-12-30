package config

import "strings"

// CORSAllowedOrigins devuelve los orígenes permitidos por el filtro CORS.
//
// Prioridad:
//  1. configurados (CORS_ALLOWED_ORIGINS en conf/app.conf), separados por comas. El valor "*" permite todos.
//  2. En desarrollo, los orígenes locales del ROOT y del MF.
//  3. En otros entornos, los subdominios institucionales.
func CORSAllowedOrigins(runMode, configurados string) []string {
	if raw := strings.TrimSpace(configurados); raw != "" {
		origenes := make([]string, 0)
		for _, parte := range strings.Split(raw, ",") {
			if origen := strings.TrimSpace(parte); origen != "" {
				origenes = append(origenes, origen)
			}
		}
		if len(origenes) > 0 {
			return origenes
		}
	}

	if runMode == "dev" {
		return []string{
			"http://localhost:4200",
			"http://127.0.0.1:4200",
			"http://localhost:4203",
			"http://127.0.0.1:4203",
		}
	}

	return []string{"*.udistrital.edu.co"}
}
