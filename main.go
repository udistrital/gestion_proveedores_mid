package main

import (
	"context"
	"log"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/filter/cors"
	apistatus "github.com/udistrital/utils_oas/v2/apiStatusLib"
	"github.com/udistrital/utils_oas/v2/auditoria"
	"github.com/udistrital/utils_oas/v2/customerror"
	"github.com/udistrital/utils_oas/v2/security"
	"github.com/udistrital/utils_oas/v2/xray"

	"github.com/udistrital/gestion_proveedores_mid/controllers"
	_ "github.com/udistrital/gestion_proveedores_mid/routers"
)

func main() {
	if err := controllers.Configurar(context.Background()); err != nil {
		log.Fatalf("no se pudo configurar el MID: %v", err)
	}

	if beego.BConfig.RunMode == "dev" {
		beego.BConfig.WebConfig.DirectoryIndex = true
		beego.BConfig.WebConfig.StaticDir["/swagger"] = "swagger"
	}

	configurarCORS()
	auditoria.InitWithAuthEnforcer()
	apistatus.Init()
	security.SetSecurityHeaders()
	xray.Init()
	beego.ErrorController(&customerror.CustomErrorController{})
	beego.Run()
}

// configurarCORS registra el filtro que responde los preflight OPTIONS y
// agrega los encabezados CORS a las respuestas del MID. Debe ejecutarse antes
// del router para que un OPTIONS no termine en 404.
func configurarCORS() {
	origenes := []string{"*.udistrital.edu.co"}
	if beego.BConfig.RunMode == beego.DEV {
		origenes = []string{"*"}
	}

	beego.InsertFilter("*", beego.BeforeRouter, cors.Allow(&cors.Options{
		AllowOrigins: origenes,
		AllowMethods: []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders: []string{
			"Accept",
			"Authorization",
			"Content-Type",
			"User-Agent",
			"X-Amzn-Trace-Id",
		},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))
}
