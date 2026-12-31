package config

import (
	"fmt"
	"strconv"
)

// Codigos agrupa los códigos de catálogo y los tipos de proveedor definidos en
// conf/app.conf.
type Codigos struct {
	TipoProveedorNatural  int
	TipoProveedorJuridico int

	TipoParametroCIIU                string
	TipoParametroCanalContacto       string
	TipoParametroRegimenContributivo string
	TipoParametroTipoConformacion    string
	TipoParametroEntidadBancaria     string
	TipoParametroTipoCuenta          string
	CodigoCanalContactoPago          string
	PropositoContactoPago            string
	GrupoProveedorNatural            string
	GrupoProveedorJuridico           string
	GrupoProcedencia                 string
	GrupoCargo                       string
}

// CargarCodigos lee los códigos de conf/app.conf. Devuelve error si un tipo de
// proveedor no es un entero positivo, para no operar con Id incorrectos.
func CargarCodigos() (Codigos, error) {
	natural, err := enteroPositivo("MID_TIPO_PROVEEDOR_NATURAL")
	if err != nil {
		return Codigos{}, err
	}
	juridico, err := enteroPositivo("MID_TIPO_PROVEEDOR_JURIDICO")
	if err != nil {
		return Codigos{}, err
	}

	return Codigos{
		TipoProveedorNatural:  natural,
		TipoProveedorJuridico: juridico,

		TipoParametroCIIU:                Valor("MID_TIPO_PARAMETRO_CIIU"),
		TipoParametroCanalContacto:       Valor("MID_TIPO_PARAMETRO_CANAL_CONTACTO"),
		TipoParametroRegimenContributivo: Valor("MID_TIPO_PARAMETRO_REGIMEN_CONTRIBUTIVO"),
		TipoParametroTipoConformacion:    Valor("MID_TIPO_PARAMETRO_TIPO_CONFORMACION"),
		TipoParametroEntidadBancaria:     Valor("MID_TIPO_PARAMETRO_ENTIDAD_BANCARIA"),
		TipoParametroTipoCuenta:          Valor("MID_TIPO_PARAMETRO_TIPO_CUENTA"),
		CodigoCanalContactoPago:          Valor("MID_CODIGO_CANAL_CONTACTO_PAGO"),
		PropositoContactoPago:            Valor("MID_PROPOSITO_CONTACTO_PAGO"),
		GrupoProveedorNatural:            Valor("MID_GRUPO_PROVEEDOR_NATURAL"),
		GrupoProveedorJuridico:           Valor("MID_GRUPO_PROVEEDOR_JURIDICO"),
		GrupoProcedencia:                 Valor("MID_GRUPO_PROCEDENCIA"),
		GrupoCargo:                       Valor("MID_GRUPO_CARGO"),
	}, nil
}

func enteroPositivo(clave string) (int, error) {
	valor := Valor(clave)
	id, err := strconv.Atoi(valor)
	if err != nil || id <= 0 {
		return 0, fmt.Errorf("%s debe ser un entero positivo: %q", clave, valor)
	}
	return id, nil
}
