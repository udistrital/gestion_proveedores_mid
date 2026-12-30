package main

import (
	"context"
	"log"
	"strconv"
	"time"

	beego "github.com/beego/beego/v2/server/web"
	"github.com/beego/beego/v2/server/web/filter/cors"
	apistatus "github.com/udistrital/utils_oas/v2/apiStatusLib"
	"github.com/udistrital/utils_oas/v2/auditoria"
	"github.com/udistrital/utils_oas/v2/customerror"
	"github.com/udistrital/utils_oas/v2/security"
	"github.com/udistrital/utils_oas/v2/xray"

	"github.com/udistrital/gestion_proveedores_mid/clients"
	"github.com/udistrital/gestion_proveedores_mid/config"
	"github.com/udistrital/gestion_proveedores_mid/controllers"
	_ "github.com/udistrital/gestion_proveedores_mid/routers"
	"github.com/udistrital/gestion_proveedores_mid/services"
)

func main() {
	if _, err := config.CargarDotEnv(".env"); err != nil {
		log.Printf("config: no se pudo cargar .env: %v", err)
	}

	// Beego lee conf/app.conf durante la inicialización del paquete, antes de
	// main. Se recarga aquí para que las variables cargadas desde .env también
	// apliquen a httpport, runmode y a los hosts de los CRUD.
	if err := beego.LoadAppConfig("ini", "conf/app.conf"); err != nil {
		log.Printf("config: no se pudo recargar conf/app.conf: %v", err)
	}

	cfg := config.Load()
	urls := cfg.URLs()

	relaciones := config.MustLoadRelaciones("config", urls)
	terceroConfig, ok := relaciones["tercero"]
	if !ok {
		log.Fatal("no existe la configuración de relaciones del servicio tercero")
	}

	tercerosService := services.TercerosService{
		BaseURL: urls["terceros"],
		Client:  clients.HTTPClient{},
	}

	ids, err := config.CargarIDsCatalogo(context.Background(), config.Valor, tercerosService)
	if err != nil {
		log.Fatalf("resolviendo los catálogos del dominio 1: %v", err)
	}

	catalogos := services.NewCatalogosService(
		clients.HTTPClient{},
		urls["terceros"],
		urls["ubicaciones"],
	)
	overridesInfoComplementaria, err := config.CargarOverridesInfoComplementaria(config.Valor)
	if err != nil {
		log.Fatalf("resolviendo overrides de info_complementaria: %v", err)
	}
	catalogos.InfoComplementariaOverrides = overridesInfoComplementaria
	if err := catalogos.PrecargarInfoComplementaria(context.Background()); err != nil {
		log.Printf("info_complementaria: no se pudo precargar: %v", err)
	}
	parametros := services.NewParametrosService(
		clients.HTTPClient{},
		urls["parametros"],
	)

	terceroWriteService := services.NewTerceroWriteService(
		clients.HTTPClient{},
		urls,
		terceroConfig,
		ids.TipoContribuyenteNatural.Valor,
		ids.TipoContribuyenteJuridica.Valor,
		ids.TipoDocumentoNIT.Valor,
		catalogos,
	)
	controllers.ConfigurarTerceroWriteService(terceroWriteService)
	controllers.ConfigurarTerceroJuridicoWriteService(terceroWriteService)
	cuentaBancaria := services.NewCuentaBancariaService(
		catalogos,
		parametros,
		services.CuentaBancariaConfig{
			TipoParametroEntidadBancaria: config.Valor("MID_TIPO_PARAMETRO_ENTIDAD_BANCARIA"),
			TipoParametroTipoCuenta:      config.Valor("MID_TIPO_PARAMETRO_TIPO_CUENTA"),
			TipoParametroCanalContacto:   config.Valor("MID_TIPO_PARAMETRO_CANAL_CONTACTO"),
			CodigoCanalContactoPago:      config.Valor("MID_CODIGO_CANAL_CONTACTO_PAGO"),
			PropositoContactoPago:        config.Valor("MID_PROPOSITO_CONTACTO_PAGO"),
			GrupoProveedorNatural:        config.Valor("MID_GRUPO_PROVEEDOR_NATURAL"),
			GrupoProveedorJuridico:       config.Valor("MID_GRUPO_PROVEEDOR_JURIDICO"),
			TipoProveedorNatural:         enteroConfigurado("MID_TIPO_PROVEEDOR_NATURAL", 1),
			TipoProveedorJuridico:        enteroConfigurado("MID_TIPO_PROVEEDOR_JURIDICO", 2),
			TipoContribuyenteNatural:     ids.TipoContribuyenteNatural.Valor,
			TipoContribuyenteJuridica:    ids.TipoContribuyenteJuridica.Valor,
		},
	)
	controllers.ConfigurarCuentaBancariaWriter(cuentaBancaria)

	consultaProveedor := services.NewConsultaProveedorService(
		catalogos,
		parametros,
		services.ConsultaProveedorConfig{
			TipoProveedorNatural:  enteroConfigurado("MID_TIPO_PROVEEDOR_NATURAL", 1),
			TipoProveedorJuridico: enteroConfigurado("MID_TIPO_PROVEEDOR_JURIDICO", 2),
		},
	)
	controllers.ConfigurarConsultaProveedorService(consultaProveedor)

	caracterizacionNatural := services.NewCaracterizacionNaturalService(
		catalogos,
		parametros,
		ids.TipoContribuyenteNatural.Valor,
		enteroConfigurado("MID_TIPO_PROVEEDOR_NATURAL", 1),
		config.Valor("MID_TIPO_PARAMETRO_CIIU"),
		config.Valor("MID_TIPO_PARAMETRO_CANAL_CONTACTO"),
	)
	controllers.ConfigurarCaracterizacionNaturalWriteService(caracterizacionNatural)

	caracterizacionJuridica := services.NewCaracterizacionJuridicaService(
		catalogos,
		catalogos,
		parametros,
		ids.TipoContribuyenteJuridica.Valor,
		ids.TipoContribuyenteNatural.Valor,
		enteroConfigurado("MID_TIPO_PROVEEDOR_JURIDICO", 2),
		enteroConfigurado("MID_TIPO_PROVEEDOR_NATURAL", 1),
		config.Valor("MID_TIPO_PARAMETRO_CIIU"),
		config.Valor("MID_TIPO_PARAMETRO_CANAL_CONTACTO"),
		config.Valor("MID_TIPO_PARAMETRO_REGIMEN_CONTRIBUTIVO"),
		config.Valor("MID_TIPO_PARAMETRO_TIPO_CONFORMACION"),
		config.Valor("MID_GRUPO_PROCEDENCIA"),
		config.Valor("MID_GRUPO_CARGO"),
		config.Valor("MID_GRUPO_PROVEEDOR_JURIDICO"),
	)
	controllers.ConfigurarCaracterizacionJuridicaWriteService(caracterizacionJuridica)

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
	beego.InsertFilter("*", beego.BeforeRouter, cors.Allow(&cors.Options{
		AllowOrigins: config.CORSAllowedOrigins(beego.BConfig.RunMode, config.Valor("CORS_ALLOWED_ORIGINS")),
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

// enteroConfigurado lee un entero positivo desde conf/app.conf. Si la clave está
// vacía usa el valor por defecto; si es inválida, el arranque falla para no
// operar con IDs incorrectos.
func enteroConfigurado(nombre string, defecto int) int {
	valor := config.Valor(nombre)
	if valor == "" {
		return defecto
	}
	id, err := strconv.Atoi(valor)
	if err != nil || id <= 0 {
		log.Fatalf("%s debe ser un entero positivo: %q", nombre, valor)
	}
	return id
}
