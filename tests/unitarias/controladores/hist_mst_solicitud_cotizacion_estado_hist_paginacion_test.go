// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de paginación del GetAll de HistMstSolicitudCotizacionEstadoHistController (/v1/hist_mst_solicitud_cotizacion_estado_hist), sin base de datos.

const rutaPaginacionHistMstSolicitudCotizacionEstadoHist = "/v1/hist_mst_solicitud_cotizacion_estado_hist"

// GetAll con limit u offset no válidos responde 400 sin consultar la base.
func TestHistMstSolicitudCotizacionEstadoHistGetAllPaginacionInvalida(t *testing.T) {
	for _, parametros := range []string{"limit=-1", "limit=abc", "limit=1.5", "offset=-1", "offset=abc"} {
		t.Run(parametros, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas(map[string]interface{}{"id": 1})
			helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPaginacionHistMstSolicitudCotizacionEstadoHist+"?"+parametros, ""), http.StatusBadRequest)
			helpers.VerificarSinConsulta(t)
		})
	}
}

// GetAll sin limit ni offset usa limit 10 y offset 0.
func TestHistMstSolicitudCotizacionEstadoHistGetAllPaginacionPorDefecto(t *testing.T) {
	helpers.ConsultarOrdenado(t, rutaPaginacionHistMstSolicitudCotizacionEstadoHist, "", "LIMIT 10")
}

// GetAll con limit=0 no lleva LIMIT: significa sin límite.
func TestHistMstSolicitudCotizacionEstadoHistGetAllPaginacionSinLimite(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.ConsultarPagina(t, rutaPaginacionHistMstSolicitudCotizacionEstadoHist, "limit=0")
	helpers.VerificarSQLAusente(t, "LIMIT")
}
