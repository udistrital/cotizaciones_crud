package controllers

import (
	"math"
	"strconv"
	"strings"

	beeLogger "github.com/beego/bee/v2/logger"
	beego "github.com/beego/beego/v2/server/web"

	"github.com/udistrital/cotizaciones_crud/models"
)

// LeerTiposBienServicio devuelve el texto de las claves tipo_bien_servicio_bien y
// tipo_bien_servicio_servicio de conf/app.conf. Cada clave es una lista de IDs separada
// por comas. Es una variable para que las pruebas fijen las listas sin cargar el archivo.
var LeerTiposBienServicio = func() (bien, servicio string, err error) {
	if bien, err = beego.AppConfig.String("tipo_bien_servicio_bien"); err != nil {
		return "", "", err
	}
	servicio, err = beego.AppConfig.String("tipo_bien_servicio_servicio")
	return bien, servicio, err
}

// HistMstSolicitudCotizacionPorTipoController lista las solicitudes vigentes que cumplen una
// clase de bien o servicio.
type HistMstSolicitudCotizacionPorTipoController struct {
	beego.Controller
}

// Get devuelve la página de solicitudes vigentes para tipo (BIEN, SERVICIO o MIXTO), con el
// total del filtro. El valor de tipo no distingue mayúsculas.
// @Title Get Por Tipo
// @Description Solicitudes vigentes cuyos detalles activos son de bien, de servicio o mixtos
// @Param	tipo	query	string	true	"BIEN, SERVICIO o MIXTO"
// @Param	limit	query	string	false	"Número de solicitudes por página. 0 significa sin límite. Por defecto 10"
// @Param	offset	query	string	false	"Posición de inicio de la página. Por defecto 0"
// @Success 200 {object} models.HistMstSolicitudCotizacion
// @Failure 400 tipo, limit u offset no válidos
// @Failure 500 error de configuración o de base de datos
// @router /por-tipo [get]
func (c *HistMstSolicitudCotizacionPorTipoController) Get() {
	tipo := strings.ToUpper(c.GetString("tipo"))
	if tipo != "BIEN" && tipo != "SERVICIO" && tipo != "MIXTO" {
		responderErrorPorTipo(&c.Controller, 400, "Error service GetAll: invalid tipo parameter. Expected BIEN, SERVICIO or MIXTO")
		return
	}

	limit, offset, errPaginacion := parsearPaginacion(&c.Controller)
	if errPaginacion != nil {
		responderErrorPorTipo(&c.Controller, 400, "Error service GetAll: invalid limit or offset parameter. limit and offset must be integers; limit 0 means no limit")
		return
	}
	// parsearPaginacion usa -1 para limit=0 (sin límite). LIMIT de PostgreSQL necesita un entero.
	if limit == -1 {
		limit = math.MaxInt64
	}

	bienTxt, servicioTxt, err := LeerTiposBienServicio()
	if err != nil {
		beeLogger.Log.Error(err.Error())
		responderErrorPorTipo(&c.Controller, 500, "Error service GetAll: invalid tipo_bien_servicio configuration")
		return
	}
	bien, err := models.ParsearIdsTipo(bienTxt)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		responderErrorPorTipo(&c.Controller, 500, "Error service GetAll: invalid tipo_bien_servicio configuration")
		return
	}
	servicio, err := models.ParsearIdsTipo(servicioTxt)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		responderErrorPorTipo(&c.Controller, 500, "Error service GetAll: invalid tipo_bien_servicio configuration")
		return
	}

	l, total, err := models.GetAllHistMstSolicitudCotizacionPorTipo(tipo, bien, servicio, offset, limit)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		abortarSiBaseNoDisponible(&c.Controller, "GetAll", err)
		responderErrorPorTipo(&c.Controller, 500, "Error service GetAll: The request could not be completed")
		return
	}
	if l == nil {
		l = []interface{}{}
	}
	c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Request successful", "Data": l, "Total": total}
	c.ServeJSON()
}

// responderErrorPorTipo escribe la respuesta de error con la estructura institucional.
func responderErrorPorTipo(c *beego.Controller, estado int, mensaje string) {
	c.Ctx.Output.SetStatus(estado)
	c.Data["json"] = map[string]interface{}{"Success": false, "Status": strconv.Itoa(estado), "Message": mensaje, "Data": nil}
	c.ServeJSON()
}
