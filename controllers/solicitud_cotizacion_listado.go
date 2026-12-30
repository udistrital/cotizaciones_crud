package controllers

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/udistrital/cotizaciones_crud/models"

	beeLogger "github.com/beego/bee/v2/logger"
	beego "github.com/beego/beego/v2/server/web"
)

// Límites de los enteros que llegan por consulta en el listado de versiones:
// los Ids de columna son enteros de 32 bits y la vigencia es entero de 16 bits
// en la base de datos; tamanioPorDefecto es el tamaño de página por omisión.
const (
	maximoIdColumna   = math.MaxInt32
	maximoVigencia    = 32767
	tamanioPorDefecto = 10
)

// SolicitudCotizacionListadoController operations for the listing of versions
type SolicitudCotizacionListadoController struct {
	beego.Controller
}

// URLMapping ...
func (c *SolicitudCotizacionListadoController) URLMapping() {
	c.Mapping("GetListadoVersiones", c.GetListadoVersiones)
}

// GetListadoVersiones devuelve versiones de solicitud según su prioridad o los
// estados indicados. Valida los filtros, consulta el modelo y responde con el
// envelope CRUD; puede devolver 400 por parámetros inválidos, 409 por conflicto
// de integridad o 500 por un fallo interno.
// @Title Get Listado Versiones
// @Description Lista versiones activas de maestros activos con visibilidad de solicitante o encargado.
// @Description En modo prioritaria devuelve una versión por solicitud: modificación, revisión y luego RegistroActual como fallback.
// @Description En modo estados devuelve todas las versiones coincidentes, sin deduplicar por maestro ni aplicar fallback.
// @Description Ordena por Id descendente. Total cuenta versiones después de seleccionar y filtrar, antes de paginar.
// @Param modo query string true "Modo de selección: prioritaria o estados"
// @Param visibilidad query string true "Alcance: solicitante o encargado"
// @Param terceroId query int true "Id positivo del tercero usado para filtrar la visibilidad"
// @Param estadoModificandoId query int false "Id positivo de MODIFICANDO_SOL_COT; requerido en modo prioritaria"
// @Param estadoRevisionId query int false "Id positivo de EN_REVISION_ORD_COT y distinto de estadoModificandoId; requerido en modo prioritaria"
// @Param estados query string false "Ids positivos y distintos separados por |; requerido en modo estados"
// @Param vigencia query int false "Vigencia positiva (1 a 32767); opcional"
// @Param unidadEjecutoraId query int false "Id positivo de unidad ejecutora; opcional"
// @Param tipoBienServicioId query int false "Id positivo de clasificación; opcional"
// @Param busqueda query string false "Búsqueda literal sin distinción de mayúsculas en el título; opcional"
// @Param pagina query int false "Página base 0; default 0"
// @Param tamanio query int false "Tamaño de página entre 1 y 100; default 10"
// @Success 200 {object} models.ListadoVersionesResponse "Envelope CRUD con Data y Total"
// @Failure 400 "Parámetros inválidos"
// @Failure 409 "Conflicto de integridad por varias versiones prioritarias activas"
// @Failure 500 "Fallo interno al consultar el listado"
// @router /listado-versiones [get]
func (c *SolicitudCotizacionListadoController) GetListadoVersiones() {
	// Los modos y las visibilidades son listas cerradas: un valor desconocido
	// no puede ampliar el alcance de la consulta.
	modo := c.GetString("modo")
	if modo != models.ModoPrioritaria && modo != models.ModoEstados {
		responderListado400(c, "invalid modo parameter. Expected prioritaria or estados")
		return
	}
	visibilidad := c.GetString("visibilidad")
	if visibilidad != models.VisibilidadSolicitante && visibilidad != models.VisibilidadEncargado {
		responderListado400(c, "invalid visibilidad parameter. Expected solicitante or encargado")
		return
	}
	tercero, presente, valido := leerEnteroListado(&c.Controller, "terceroId", 1, maximoIdColumna)
	if !presente || !valido {
		responderListado400(c, "terceroId must be a positive integer up to 2147483647")
		return
	}
	params := models.ListadoVersionesParams{Modo: modo, Visibilidad: visibilidad, TerceroId: tercero}

	// Cada modo exige sus propios parámetros; los del otro modo se ignoran.
	if modo == models.ModoPrioritaria {
		mod, presenteMod, validoMod := leerEnteroListado(&c.Controller, "estadoModificandoId", 1, maximoIdColumna)
		if !presenteMod || !validoMod {
			responderListado400(c, "estadoModificandoId must be a positive integer in modo prioritaria")
			return
		}
		rev, presenteRev, validoRev := leerEnteroListado(&c.Controller, "estadoRevisionId", 1, maximoIdColumna)
		if !presenteRev || !validoRev {
			responderListado400(c, "estadoRevisionId must be a positive integer in modo prioritaria")
			return
		}
		if mod == rev {
			responderListado400(c, "estadoModificandoId and estadoRevisionId must be different")
			return
		}
		params.EstadoModificandoId = mod
		params.EstadoRevisionId = rev
	} else {
		estados, ok := leerEstadosListado(&c.Controller)
		if !ok {
			responderListado400(c, "estados must be a non-empty list of distinct positive integers separated by |")
			return
		}
		params.Estados = estados
	}

	// Filtros opcionales: ausentes sin filtro, presentes pero inválidos 400.
	if v, presente, valido := leerEnteroListado(&c.Controller, "vigencia", 1, maximoVigencia); presente {
		if !valido {
			responderListado400(c, "vigencia must be an integer between 1 and 32767")
			return
		}
		vigencia := int16(v)
		params.Vigencia = &vigencia
	}
	if v, presente, valido := leerEnteroListado(&c.Controller, "unidadEjecutoraId", 1, maximoIdColumna); presente {
		if !valido {
			responderListado400(c, "unidadEjecutoraId must be a positive integer")
			return
		}
		params.UnidadEjecutoraId = &v
	}
	if v, presente, valido := leerEnteroListado(&c.Controller, "tipoBienServicioId", 1, maximoIdColumna); presente {
		if !valido {
			responderListado400(c, "tipoBienServicioId must be a positive integer")
			return
		}
		params.TipoBienServicioId = &v
	}
	if v := c.GetString("busqueda"); v != "" {
		params.Busqueda = &v
	}

	pagina := 0
	if v, presente, valido := leerEnteroListado(&c.Controller, "pagina", 0, math.MaxInt); presente {
		if !valido {
			responderListado400(c, "pagina must be a non-negative integer")
			return
		}
		pagina = v
	}
	tamanio := tamanioPorDefecto
	if v, presente, valido := leerEnteroListado(&c.Controller, "tamanio", 1, 100); presente {
		if !valido {
			responderListado400(c, "tamanio must be an integer between 1 and 100")
			return
		}
		tamanio = v
	}
	params.Pagina = pagina
	params.Tamanio = tamanio

	lista, total, err := models.ListadoVersionesSolicitud(params)
	if err != nil {
		beeLogger.Log.Error(err.Error())
		abortarSiBaseNoDisponible(&c.Controller, "GetListadoVersiones", err)
		if errors.Is(err, models.ErrConflictoIntegridad) {
			// 409 con el mensaje del error: identifica las solicitudes en
			// conflicto sin elegir una versión arbitraria.
			c.Data["message"] = "Error service GetListadoVersiones: " + err.Error()
			c.Abort("409")
		}
		c.Data["message"] = "Error service GetListadoVersiones: internal error while listing versions"
		c.Abort("500")
	}
	if lista == nil {
		lista = []models.VersionSolicitudListado{}
	}
	c.Data["json"] = models.ListadoVersionesResponse{
		Success: true,
		Status:  "200",
		Message: "Request successful",
		Data:    lista,
		Total:   total,
	}
	c.ServeJSON()
}

// responderListado400 responde 400 con el envelope institucional y el motivo
// indicado, sin consultar la base de datos.
func responderListado400(c *SolicitudCotizacionListadoController, motivo string) {
	c.Ctx.Output.SetStatus(400)
	c.Data["json"] = map[string]interface{}{"Success": false, "Status": "400", "Message": "Error service GetListadoVersiones: " + motivo, "Data": nil}
	c.ServeJSON()
}

// leerEnteroListado lee un parámetro entero de la consulta con los límites
// indicados. presente es false si el parámetro no llegó o llegó vacío; valido
// es false si el valor no es un entero dentro de los límites.
func leerEnteroListado(c *beego.Controller, nombre string, minimo, maximo int) (valor int, presente, valido bool) {
	texto := c.GetString(nombre)
	if texto == "" {
		return 0, false, true
	}
	n, err := strconv.Atoi(texto)
	if err != nil || n < minimo || n > maximo {
		return 0, true, false
	}
	return n, true, true
}

// leerEstadosListado lee la lista de estados de la consulta, separada por |.
// El segundo valor es false si la lista está vacía o contiene valores no
// numéricos, no positivos, fuera de rango o repetidos.
func leerEstadosListado(c *beego.Controller) ([]int, bool) {
	texto := c.GetString("estados")
	if texto == "" {
		return nil, false
	}
	parts := strings.Split(texto, "|")
	estados := make([]int, 0, len(parts))
	vistos := make(map[int]bool, len(parts))
	for _, parte := range parts {
		n, err := strconv.Atoi(parte)
		if err != nil || n < 1 || n > maximoIdColumna || vistos[n] {
			return nil, false
		}
		vistos[n] = true
		estados = append(estados, n)
	}
	return estados, true
}
