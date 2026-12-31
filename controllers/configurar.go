package controllers

import (
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/udistrital/gestion_proveedores_mid/config"
	"github.com/udistrital/gestion_proveedores_mid/services"
)

// Configurar lee la configuración, construye los servicios y los asigna a los
// controladores. Se llama desde main antes de beego.Run().
func Configurar(ctx context.Context) error {
	urls := config.Load().URLs()
	codigos, err := config.CargarCodigos()
	if err != nil {
		return err
	}

	relaciones := config.MustLoadRelaciones("config", urls)
	terceroConfig, ok := relaciones["tercero"]
	if !ok {
		return errors.New("no existe la configuración de relaciones del servicio tercero")
	}

	tercerosService := services.TercerosService{
		BaseURL: urls["terceros"],
	}

	ids, err := config.CargarIDsCatalogo(ctx, tercerosService)
	if err != nil {
		return fmt.Errorf("resolviendo los catálogos del dominio 1: %w", err)
	}

	catalogos := services.NewCatalogosService(
		urls["terceros"],
		urls["ubicaciones"],
	)
	overridesInfoComplementaria, err := config.CargarOverridesInfoComplementaria()
	if err != nil {
		return fmt.Errorf("resolviendo overrides de info_complementaria: %w", err)
	}
	catalogos.InfoComplementariaOverrides = overridesInfoComplementaria
	if err := catalogos.PrecargarInfoComplementaria(ctx); err != nil {
		log.Printf("info_complementaria: no se pudo precargar: %v", err)
	}
	parametros := services.NewParametrosService(
		urls["parametros"],
	)

	terceroWriteService := services.NewTerceroWriteService(
		urls,
		terceroConfig,
		ids.TipoContribuyenteNatural.Valor,
		ids.TipoContribuyenteJuridica.Valor,
		ids.TipoDocumentoNIT.Valor,
		catalogos,
	)
	ConfigurarTerceroWriteService(terceroWriteService)
	ConfigurarTerceroJuridicoWriteService(terceroWriteService)
	cuentaBancaria := services.NewCuentaBancariaService(
		catalogos,
		parametros,
		services.CuentaBancariaConfig{
			TipoParametroEntidadBancaria: codigos.TipoParametroEntidadBancaria,
			TipoParametroTipoCuenta:      codigos.TipoParametroTipoCuenta,
			TipoParametroCanalContacto:   codigos.TipoParametroCanalContacto,
			CodigoCanalContactoPago:      codigos.CodigoCanalContactoPago,
			PropositoContactoPago:        codigos.PropositoContactoPago,
			GrupoProveedorNatural:        codigos.GrupoProveedorNatural,
			GrupoProveedorJuridico:       codigos.GrupoProveedorJuridico,
			TipoProveedorNatural:         codigos.TipoProveedorNatural,
			TipoProveedorJuridico:        codigos.TipoProveedorJuridico,
			TipoContribuyenteNatural:     ids.TipoContribuyenteNatural.Valor,
			TipoContribuyenteJuridica:    ids.TipoContribuyenteJuridica.Valor,
		},
	)
	ConfigurarCuentaBancariaWriter(cuentaBancaria)

	consultaProveedor := services.NewConsultaProveedorService(
		catalogos,
		parametros,
		services.ConsultaProveedorConfig{
			TipoProveedorNatural:  codigos.TipoProveedorNatural,
			TipoProveedorJuridico: codigos.TipoProveedorJuridico,
		},
	)
	ConfigurarConsultaProveedorService(consultaProveedor)

	caracterizacionNatural := services.NewCaracterizacionNaturalService(
		catalogos,
		parametros,
		ids.TipoContribuyenteNatural.Valor,
		codigos.TipoProveedorNatural,
		codigos.TipoParametroCIIU,
		codigos.TipoParametroCanalContacto,
	)
	ConfigurarCaracterizacionNaturalWriteService(caracterizacionNatural)

	caracterizacionJuridica := services.NewCaracterizacionJuridicaService(
		catalogos,
		catalogos,
		parametros,
		ids.TipoContribuyenteJuridica.Valor,
		ids.TipoContribuyenteNatural.Valor,
		codigos.TipoProveedorJuridico,
		codigos.TipoProveedorNatural,
		codigos.TipoParametroCIIU,
		codigos.TipoParametroCanalContacto,
		codigos.TipoParametroRegimenContributivo,
		codigos.TipoParametroTipoConformacion,
		codigos.GrupoProcedencia,
		codigos.GrupoCargo,
		codigos.GrupoProveedorJuridico,
	)
	ConfigurarCaracterizacionJuridicaWriteService(caracterizacionJuridica)

	return nil
}
