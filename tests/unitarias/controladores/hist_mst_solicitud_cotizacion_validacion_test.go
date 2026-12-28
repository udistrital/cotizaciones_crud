// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"
	"time"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de la capa de controlador de la validación de entradas de
// HistMstSolicitudCotizacionController (/v1/hist_mst_solicitud_cotizacion), sin base de datos.

const rutaValidacionHistMstSolicitudCotizacion = "/v1/hist_mst_solicitud_cotizacion"

// cuerpoValidacionHistMstSolicitudCotizacion retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionHistMstSolicitudCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.HistMstSolicitudCotizacion{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		NumeroSolicitud:          helpers.Ptr("Prueba"),
		Vigencia:                 helpers.Ptr(int16(2026)),
		Consecutivo:              helpers.Ptr(1),
		FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
		EstadoId:                 1,
		UnidadEjecutoraId:        helpers.Ptr(1),
		TipoBienServicioId:       helpers.Ptr(1),
		Titulo:                   helpers.Ptr("Prueba"),
		FechaApertura:            models.NuevaFecha(2026, time.January, 15),
		FechaCierre:              models.NuevaFecha(2026, time.January, 15),
		FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
		Objetivo:                 helpers.Ptr("Prueba"),
		Requisitos:               helpers.Ptr("Prueba"),
		Observaciones:            helpers.Ptr("Prueba"),
		OrdenadorGastoId:         helpers.Ptr(1),
		DependenciaSolicitanteId: helpers.Ptr(1),
		JustificacionSeleccion:   helpers.Ptr("Prueba"),
		MedioPagoId:              helpers.Ptr(1),
		PlanAccion:               helpers.Ptr("Prueba"),
		ResponsableTerceroId:     helpers.Ptr(1),
		MetodoSeleccionId:        helpers.Ptr(1),
		NumeroNecesidad:          helpers.Ptr(1.5),
		DependenciaDestinoId:     helpers.Ptr(1),
		TipoContratoId:           helpers.Ptr(1),
		CriterioSeleccion:        helpers.Ptr("Prueba"),
		PlazoEjecucion:           helpers.Ptr("Prueba"),
		RegistroActual:           true,
		AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    helpers.Ptr(1),
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestHistMstSolicitudCotizacionGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionHistMstSolicitudCotizacion, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestHistMstSolicitudCotizacionPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionHistMstSolicitudCotizacion, helpers.JSON(t, cuerpoValidacionHistMstSolicitudCotizacion(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestHistMstSolicitudCotizacionDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionHistMstSolicitudCotizacion, "")
}

// La columna estado_id es NOT NULL: POST sin EstadoId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestHistMstSolicitudCotizacionPostSinEstadoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "EstadoId") },
		"null":    func(c map[string]interface{}) { c["EstadoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstSolicitudCotizacion(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionHistMstSolicitudCotizacion, cuerpo)
		})
	}
}

// La columna estado_id es NOT NULL: PUT sin EstadoId, con null
// responde 400 sin actualizar.
func TestHistMstSolicitudCotizacionPutSinEstadoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "EstadoId") },
		"null":    func(c map[string]interface{}) { c["EstadoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstSolicitudCotizacion(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionHistMstSolicitudCotizacion, cuerpo)
		})
	}
}

// La columna registro_actual es NOT NULL: POST sin RegistroActual, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestHistMstSolicitudCotizacionPostSinRegistroActual(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "RegistroActual") },
		"null":    func(c map[string]interface{}) { c["RegistroActual"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstSolicitudCotizacion(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionHistMstSolicitudCotizacion, cuerpo)
		})
	}
}

// La columna registro_actual es NOT NULL: PUT sin RegistroActual, con null
// responde 400 sin actualizar.
func TestHistMstSolicitudCotizacionPutSinRegistroActual(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "RegistroActual") },
		"null":    func(c map[string]interface{}) { c["RegistroActual"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstSolicitudCotizacion(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionHistMstSolicitudCotizacion, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestHistMstSolicitudCotizacionPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionHistMstSolicitudCotizacion(t)
	cuerpo["EstadoId"] = 0
	cuerpo["RegistroActual"] = false
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionHistMstSolicitudCotizacion+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
