// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de la capa de controlador de RelMstSolicitudCotizacionDocumentoController (/v1/rel_mst_solicitud_cotizacion_documento) ante errores de
// persistencia simulados, sin base de datos.

// cuerpoPutPersistenciaRelMstSolicitudCotizacionDocumento retorna un cuerpo válido para PUT al registro 1.
func cuerpoPutPersistenciaRelMstSolicitudCotizacionDocumento(t *testing.T) string {
	t.Helper()
	cuerpo := cuerpoValidacionRelMstSolicitudCotizacionDocumento(t)
	cuerpo["Id"] = 1
	return helpers.JSON(t, cuerpo)
}

func TestRelMstSolicitudCotizacionDocumentoPostErrorPersistencia(t *testing.T) {
	cuerpo := helpers.JSON(t, cuerpoValidacionRelMstSolicitudCotizacionDocumento(t))
	t.Run("INSERT base no disponible", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodPost, rutaValidacionRelMstSolicitudCotizacionDocumento+"/", cuerpo, "INSERT", helpers.ErrBaseNoDisponible, http.StatusInternalServerError, "POST")
	})
	t.Run("INSERT restriccion", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodPost, rutaValidacionRelMstSolicitudCotizacionDocumento+"/", cuerpo, "INSERT", helpers.ErrRestriccion, http.StatusBadRequest, "POST")
	})
}

func TestRelMstSolicitudCotizacionDocumentoGetOneErrorPersistencia(t *testing.T) {
	t.Run("SELECT base no disponible", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodGet, rutaValidacionRelMstSolicitudCotizacionDocumento+"/1", "", "SELECT", helpers.ErrBaseNoDisponible, http.StatusInternalServerError, "GetOne")
	})
}

func TestRelMstSolicitudCotizacionDocumentoGetAllErrorPersistencia(t *testing.T) {
	t.Run("SELECT base no disponible", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodGet, rutaValidacionRelMstSolicitudCotizacionDocumento+"/", "", "SELECT", helpers.ErrBaseNoDisponible, http.StatusInternalServerError, "GetAll")
	})
}

func TestRelMstSolicitudCotizacionDocumentoPutErrorPersistencia(t *testing.T) {
	cuerpo := cuerpoPutPersistenciaRelMstSolicitudCotizacionDocumento(t)
	t.Run("lectura base no disponible", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodPut, rutaValidacionRelMstSolicitudCotizacionDocumento+"/1", cuerpo, "SELECT", helpers.ErrBaseNoDisponible, http.StatusInternalServerError, "Put")
	})
	t.Run("UPDATE base no disponible", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodPut, rutaValidacionRelMstSolicitudCotizacionDocumento+"/1", cuerpo, "UPDATE", helpers.ErrBaseNoDisponible, http.StatusInternalServerError, "Put")
	})
	t.Run("UPDATE restriccion", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodPut, rutaValidacionRelMstSolicitudCotizacionDocumento+"/1", cuerpo, "UPDATE", helpers.ErrRestriccion, http.StatusBadRequest, "Put")
	})
}

func TestRelMstSolicitudCotizacionDocumentoDeleteErrorPersistencia(t *testing.T) {
	t.Run("lectura base no disponible", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodDelete, rutaValidacionRelMstSolicitudCotizacionDocumento+"/1", "", "SELECT", helpers.ErrBaseNoDisponible, http.StatusInternalServerError, "Delete")
	})
	t.Run("UPDATE base no disponible", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodDelete, rutaValidacionRelMstSolicitudCotizacionDocumento+"/1", "", "UPDATE", helpers.ErrBaseNoDisponible, http.StatusInternalServerError, "Delete")
	})
	t.Run("UPDATE otro error", func(t *testing.T) {
		helpers.ProbarErrorPersistencia(t, http.MethodDelete, rutaValidacionRelMstSolicitudCotizacionDocumento+"/1", "", "UPDATE", helpers.ErrRestriccion, http.StatusBadRequest, "Delete")
	})
}
