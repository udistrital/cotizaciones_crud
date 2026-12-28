package controllers

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/utils_oas/time_bogota"

	beeLogger "github.com/beego/bee/v2/logger"
	beego "github.com/beego/beego/v2/server/web"
)

// SolicitudCotizacionObservacionProveedorController operations for SolicitudCotizacionObservacionProveedor
type SolicitudCotizacionObservacionProveedorController struct {
	beego.Controller
}

// URLMapping ...
func (c *SolicitudCotizacionObservacionProveedorController) URLMapping() {
	c.Mapping("Post", c.Post)
	c.Mapping("GetOne", c.GetOne)
	c.Mapping("GetAll", c.GetAll)
	c.Mapping("Put", c.Put)
	c.Mapping("Delete", c.Delete)
}

// obligatoriosSolicitudCotizacionObservacionProveedor son los campos de columnas NOT NULL que no son llave foránea: en POST y PUT
// no pueden faltar, ser null ni, si son texto, estar vacíos.
var obligatoriosSolicitudCotizacionObservacionProveedor = []string{
	"VistoSolicitante",
}

// Post ...
// @Title Post
// @Description create SolicitudCotizacionObservacionProveedor
// @Param	body		body 	models.SolicitudCotizacionObservacionProveedor	true		"body for SolicitudCotizacionObservacionProveedor content"
// @Success 201 {int} models.SolicitudCotizacionObservacionProveedor
// @Failure 400 the request contains incorrect syntax
// @router / [post]
func (c *SolicitudCotizacionObservacionProveedorController) Post() {
	var v models.SolicitudCotizacionObservacionProveedor
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		// Columnas NOT NULL que no son llave foránea: no pueden faltar, ser null ni estar vacías
		if err := validarObligatorios(c.Ctx.Input.RequestBody, obligatoriosSolicitudCotizacionObservacionProveedor...); err != nil {
			c.Data["message"] = "Error service POST: " + err.Error()
			c.Abort("400")
			return
		}

		// Toda observación nueva debe quedar asociada a una versión de la solicitud.
		// La columna sigue siendo nullable para conservar observaciones históricas.
		if err := validarRelacionRequerida(c.Ctx.Input.RequestBody, "HistMstSolicitudCotizacionId"); err != nil {
			c.Data["message"] = "Error service POST: " + err.Error()
			c.Abort("400")
			return
		}

		// El Id lo asigna la base de datos (serial): se ignora el enviado por el cliente
		v.Id = 0
		v.Activo = true
		// usuario_creacion_id es opcional (admite null para migrar los datos del modelo anterior)
		v.FechaCreacion = time_bogota.Tiempo_bogota()
		v.FechaModificacion = time_bogota.Tiempo_bogota()
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(&v); err == nil {
			c.Ctx.Output.SetStatus(201)
			c.Data["json"] = map[string]interface{}{"Success": true, "Status": "201", "Message": "Registration successful", "Data": v}
		} else {
			beeLogger.Log.Error(err.Error())
			abortarSiBaseNoDisponible(&c.Controller, "POST", err)
			c.Data["message"] = "Error service POST: The request contains an incorrect data type or an invalid parameter"
			c.Abort("400")
		}
	} else {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service POST: The request contains an incorrect data type or an invalid parameter"
		c.Abort("400")
	}
	c.ServeJSON()
}

// GetOne ...
// @Title Get One
// @Description get SolicitudCotizacionObservacionProveedor by id
// @Param	id		path 	string	true		"The key for staticblock"
// @Success 200 {object} models.SolicitudCotizacionObservacionProveedor
// @Failure 404 not found resource
// @router /:id [get]
func (c *SolicitudCotizacionObservacionProveedorController) GetOne() {
	idStr := c.Ctx.Input.Param(":id")
	// El Id de la ruta debe ser numérico: no se convierte en 0 ni se consulta la base
	id, err := strconv.Atoi(idStr)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service GetOne: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	}
	v, err := models.GetSolicitudCotizacionObservacionProveedorById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		abortarSiBaseNoDisponible(&c.Controller, "GetOne", err)
		c.Data["message"] = "Error service GetOne: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	} else {
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Request successful", "Data": v}
	}
	c.ServeJSON()
}

// GetAll ...
// @Title Get All
// @Description get SolicitudCotizacionObservacionProveedor
// @Param	query	query	string	false	"Filter. e.g. col1:v1,col2:v2 ... Varios valores con |, e.g. Id__in:1|2 o campo__icontains:a|b. Un | literal se escribe \|"
// @Param	fields	query	string	false	"Fields returned. e.g. col1,col2 ..."
// @Param	sortby	query	string	false	"Sorted-by fields. e.g. col1,col2 ..."
// @Param	order	query	string	false	"Order corresponding to each sortby field, if single value, apply to all sortby fields. e.g. desc,asc ..."
// @Param	limit	query	string	false	"Limit the size of result set. Must be a non-negative integer; 0 means no limit"
// @Param	offset	query	string	false	"Start position of result set. Must be a non-negative integer"
// @Success 200 {object} models.SolicitudCotizacionObservacionProveedor
// @Failure 404 not found resource
// @router / [get]
func (c *SolicitudCotizacionObservacionProveedorController) GetAll() {
	var fields []string
	var sortby []string
	var order []string
	var query = make(map[string]string)

	// fields: col1,col2,entity.col3
	if v := c.GetString("fields"); v != "" {
		fields = strings.Split(v, ",")
	}
	// limit y offset: valores no válidos responden 400; limit=0 significa sin límite
	limit, offset, errPaginacion := parsearPaginacion(&c.Controller)
	if errPaginacion != nil {
		c.Ctx.Output.SetStatus(400)
		c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service GetAll: invalid limit or offset parameter. limit and offset must be integers; limit 0 means no limit", "Data": nil}
		c.ServeJSON()
		return
	}
	// sortby: col1,col2
	if v := c.GetString("sortby"); v != "" {
		sortby = strings.Split(v, ",")
	}
	// order: desc,asc
	if v := c.GetString("order"); v != "" {
		order = strings.Split(v, ",")
	}
	// query: k:v,k:v
	if v := c.GetString("query"); v != "" {
		for _, cond := range strings.Split(v, ",") {
			kv := strings.SplitN(cond, ":", 2)
			if len(kv) != 2 {
				c.Ctx.Output.SetStatus(400)
				c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service GetAll: invalid query parameter. Expected format: query=campo:valor,campo2:valor2", "Data": nil}
				c.ServeJSON()
				return
			}
			k, v := kv[0], kv[1]
			query[k] = v
		}
	}

	l, total, err := models.GetAllSolicitudCotizacionObservacionProveedor(query, fields, sortby, order, offset, limit)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		abortarSiBaseNoDisponible(&c.Controller, "GetAll", err)
		if errors.Is(err, models.ErrSortInvalido) || errors.Is(err, models.ErrFiltroInvalido) {
			c.Data["message"] = "Error service GetAll: The request contains an invalid sortby, order or query parameter"
			c.Abort("400")
		} else {
			c.Data["message"] = "Error service GetAll: The request contains an incorrect parameter or no record exists"
			c.Abort("404")
		}
	} else {
		if l == nil {
			l = []interface{}{}
		}
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Request successful", "Data": l, "Total": total}
	}
	c.ServeJSON()
}

// Put ...
// @Title Put
// @Description update the SolicitudCotizacionObservacionProveedor
// @Param	id		path 	string	true		"The id you want to update"
// @Param	body		body 	models.SolicitudCotizacionObservacionProveedor	true		"body for SolicitudCotizacionObservacionProveedor content"
// @Success 200 {object} models.SolicitudCotizacionObservacionProveedor
// @Failure 400 the request contains incorrect syntax
// @router /:id [put]
func (c *SolicitudCotizacionObservacionProveedorController) Put() {
	idStr := c.Ctx.Input.Param(":id")
	// El Id de la ruta debe ser numérico: no se convierte en 0 ni se consulta la base
	id, err := strconv.Atoi(idStr)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service Put: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	}
	v := models.SolicitudCotizacionObservacionProveedor{Id: id}
	if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err == nil {
		// Columnas NOT NULL que no son llave foránea: no pueden faltar, ser null ni estar vacías
		if err := validarObligatorios(c.Ctx.Input.RequestBody, obligatoriosSolicitudCotizacionObservacionProveedor...); err != nil {
			c.Data["message"] = "Error service Put: " + err.Error()
			c.Abort("400")
		}
		if v.Id != id {
			c.Data["message"] = "Error service Put: The id cannot be modified"
			c.Abort("400")
		}
		if v.Id == 0 {
			v.Id = id
		}
		almacenado, errActual := models.GetSolicitudCotizacionObservacionProveedorById(id)
		if errActual != nil {
			beeLogger.Log.Error(errActual.Error())
			abortarSiBaseNoDisponible(&c.Controller, "Put", errActual)
			c.Data["message"] = "Error service Put: The request contains an incorrect parameter or no record exists"
			c.Abort("404")
		}
		// Las relaciones de una observación son inmutables después de su creación.
		var idRelacion *int
		if almacenado.RelSolicitudCotizacionProveedorId != nil {
			idRelacion = &almacenado.RelSolicitudCotizacionProveedorId.Id
		}
		if err := validarRelacionInmutable(c.Ctx.Input.RequestBody, "RelSolicitudCotizacionProveedorId", idRelacion); err != nil {
			c.Data["message"] = "Error service Put: " + err.Error()
			c.Abort("400")
			return
		}
		var idVersion *int
		if almacenado.HistMstSolicitudCotizacionId != nil {
			idVersion = &almacenado.HistMstSolicitudCotizacionId.Id
		}
		if err := validarRelacionInmutable(c.Ctx.Input.RequestBody, "HistMstSolicitudCotizacionId", idVersion); err != nil {
			c.Data["message"] = "Error service Put: " + err.Error()
			c.Abort("400")
			return
		}

		// Los campos que el cuerpo omite conservan su valor almacenado (D3); usuario_creacion_id
		// con valor no cambia por PUT (D2)
		v = *almacenado
		// json escribe sobre los punteros existentes: se limpia usuario_creacion_id para no
		// modificar el valor almacenado
		v.UsuarioCreacionId = nil
		if err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err != nil {
			beeLogger.Log.Error(err.Error())
			c.Data["message"] = "Error service Put: The request contains an incorrect data type or an invalid parameter"
			c.Abort("400")
		}
		// Las relaciones originales de la observación no pueden modificarse mediante PUT.
		v.RelSolicitudCotizacionProveedorId = almacenado.RelSolicitudCotizacionProveedorId
		v.HistMstSolicitudCotizacionId = almacenado.HistMstSolicitudCotizacionId
		if almacenado.UsuarioCreacionId != nil {
			v.UsuarioCreacionId = almacenado.UsuarioCreacionId
		}
		v.FechaModificacion = time_bogota.Tiempo_bogota()
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(&v); err == nil {
			c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Update successful", "Data": v}
		} else {
			beeLogger.Log.Error(err.Error())
			abortarSiBaseNoDisponible(&c.Controller, "Put", err)
			c.Data["message"] = "Error service Put: The request contains an incorrect data type or an invalid parameter"
			c.Abort("400")
		}
	} else {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service Put: The request contains an incorrect data type or an invalid parameter"
		c.Abort("400")
	}
	c.ServeJSON()
}

// Delete ...
// @Title Delete
// @Description delete the SolicitudCotizacionObservacionProveedor
// @Param	id		path 	string	true		"The id you want to delete"
// @Success 200 {string} delete success!
// @Failure 404 not found resource
// @router /:id [delete]
func (c *SolicitudCotizacionObservacionProveedorController) Delete() {
	idStr := c.Ctx.Input.Param(":id")
	// El Id de la ruta debe ser numérico: no se convierte en 0 ni se consulta la base
	id, err := strconv.Atoi(idStr)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		c.Data["message"] = "Error service Delete: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	}
	v, err := models.GetSolicitudCotizacionObservacionProveedorById(id)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		abortarSiBaseNoDisponible(&c.Controller, "Delete", err)
		c.Data["message"] = "Error service Delete: The request contains an incorrect parameter or no record exists"
		c.Abort("404")
	}
	v.Activo = false
	v.FechaModificacion = time_bogota.Tiempo_bogota()
	// Borrado lógico: solo cambian activo y fecha_modificacion
	if err := models.UpdateSolicitudCotizacionObservacionProveedorById(v, "Activo", "FechaModificacion"); err == nil {
		c.Data["json"] = map[string]interface{}{"Success": true, "Status": "200", "Message": "Update successful", "Data": v}
	} else {
		beeLogger.Log.Error(err.Error())
		abortarSiBaseNoDisponible(&c.Controller, "Delete", err)
		c.Data["message"] = "Error service Delete: The request contains an incorrect data type or an invalid parameter"
		c.Abort("400")
	}
	c.ServeJSON()
}
