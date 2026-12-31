// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de la capa de controlador de la validación de entradas de
// HistMstCotizacionEstadoHistController (/v1/hist_mst_cotizacion_estado_hist), sin base de datos.

const rutaValidacionHistMstCotizacionEstadoHist = "/v1/hist_mst_cotizacion_estado_hist"

// cuerpoValidacionHistMstCotizacionEstadoHist retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionHistMstCotizacionEstadoHist(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.HistMstCotizacionEstadoHist{
		ResponsableTerceroId:  1,
		Justificacion:         "Prueba",
		EstadoHistId:          1,
		HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestHistMstCotizacionEstadoHistGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionHistMstCotizacionEstadoHist, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestHistMstCotizacionEstadoHistPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionHistMstCotizacionEstadoHist, helpers.JSON(t, cuerpoValidacionHistMstCotizacionEstadoHist(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestHistMstCotizacionEstadoHistDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionHistMstCotizacionEstadoHist, "")
}

// La columna responsable_tercero_id es NOT NULL: POST sin ResponsableTerceroId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestHistMstCotizacionEstadoHistPostSinResponsableTerceroId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ResponsableTerceroId") },
		"null":    func(c map[string]interface{}) { c["ResponsableTerceroId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstCotizacionEstadoHist(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionHistMstCotizacionEstadoHist, cuerpo)
		})
	}
}

// La columna responsable_tercero_id es NOT NULL: PUT sin ResponsableTerceroId, con null
// responde 400 sin actualizar.
func TestHistMstCotizacionEstadoHistPutSinResponsableTerceroId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "ResponsableTerceroId") },
		"null":    func(c map[string]interface{}) { c["ResponsableTerceroId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstCotizacionEstadoHist(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionHistMstCotizacionEstadoHist, cuerpo)
		})
	}
}

// La columna justificacion es NOT NULL: POST sin Justificacion, con null o vacío
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestHistMstCotizacionEstadoHistPostSinJustificacion(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "Justificacion") },
		"null":     func(c map[string]interface{}) { c["Justificacion"] = nil },
		"vacio":    func(c map[string]interface{}) { c["Justificacion"] = "" },
		"espacios": func(c map[string]interface{}) { c["Justificacion"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstCotizacionEstadoHist(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionHistMstCotizacionEstadoHist, cuerpo)
		})
	}
}

// La columna justificacion es NOT NULL: PUT sin Justificacion, con null o vacío
// responde 400 sin actualizar.
func TestHistMstCotizacionEstadoHistPutSinJustificacion(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "Justificacion") },
		"null":     func(c map[string]interface{}) { c["Justificacion"] = nil },
		"vacio":    func(c map[string]interface{}) { c["Justificacion"] = "" },
		"espacios": func(c map[string]interface{}) { c["Justificacion"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstCotizacionEstadoHist(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionHistMstCotizacionEstadoHist, cuerpo)
		})
	}
}

// La columna estado_hist_id es NOT NULL: POST sin EstadoHistId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestHistMstCotizacionEstadoHistPostSinEstadoHistId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "EstadoHistId") },
		"null":    func(c map[string]interface{}) { c["EstadoHistId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstCotizacionEstadoHist(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionHistMstCotizacionEstadoHist, cuerpo)
		})
	}
}

// La columna estado_hist_id es NOT NULL: PUT sin EstadoHistId, con null
// responde 400 sin actualizar.
func TestHistMstCotizacionEstadoHistPutSinEstadoHistId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "EstadoHistId") },
		"null":    func(c map[string]interface{}) { c["EstadoHistId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionHistMstCotizacionEstadoHist(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionHistMstCotizacionEstadoHist, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestHistMstCotizacionEstadoHistPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionHistMstCotizacionEstadoHist(t)
	cuerpo["ResponsableTerceroId"] = 0
	cuerpo["EstadoHistId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionHistMstCotizacionEstadoHist+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
