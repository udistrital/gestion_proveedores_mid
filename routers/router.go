// @APIVersion 1.0.0
// @Title gestion_proveedores_mid
// @Description API MID de gestión de proveedores (Ágora): registro, caracterización, cuenta bancaria y consulta. Las respuestas llegan en el sobre Success, Status, Message y Data; los esquemas de respuesta describen el contenido de Data
// @Contact computo@udistrital.edu.co
// @License GPL-3.0
// @LicenseUrl https://www.gnu.org/licenses/gpl-3.0.html
package routers

import (
	"github.com/udistrital/gestion_proveedores_mid/controllers"

	beego "github.com/beego/beego/v2/server/web"
)

func init() {
	ns := beego.NewNamespace("/v1",
		beego.NSNamespace("/proveedores",
			beego.NSRouter("/natural", &controllers.ProveedorNaturalController{}, "post:Post"),
			beego.NSRouter("/natural/caracterizacion", &controllers.CaracterizacionNaturalController{}, "post:Post"),
			beego.NSRouter("/natural/caracterizacion/proveedor/:proveedorId", &controllers.CaracterizacionNaturalController{}, "put:PutPorProveedor"),
			beego.NSRouter("/natural/caracterizacion/:terceroId", &controllers.CaracterizacionNaturalController{}, "put:Put"),
			beego.NSRouter("/natural/:terceroId", &controllers.ProveedorNaturalController{}, "put:Put"),
			beego.NSRouter("/juridica", &controllers.ProveedorJuridicoController{}, "post:Post"),
			beego.NSRouter("/juridica/caracterizacion", &controllers.CaracterizacionJuridicaController{}, "post:Post"),
			beego.NSRouter("/juridica/caracterizacion/proveedor/:proveedorId", &controllers.CaracterizacionJuridicaController{}, "put:PutPorProveedor"),
			beego.NSRouter("/juridica/caracterizacion/:terceroId", &controllers.CaracterizacionJuridicaController{}, "put:Put"),
			beego.NSRouter("/juridica/:terceroId", &controllers.ProveedorJuridicoController{}, "put:Put"),
			beego.NSRouter("/cuenta-bancaria", &controllers.ProveedorCuentaBancariaController{}, "post:Post"),
			beego.NSRouter("/cuenta-bancaria/:terceroId", &controllers.ProveedorCuentaBancariaController{}, "put:Put"),
			beego.NSRouter("/consulta", &controllers.ConsultaProveedorController{}, "post:Post"),
		),
	)
	beego.AddNamespace(ns)
}
