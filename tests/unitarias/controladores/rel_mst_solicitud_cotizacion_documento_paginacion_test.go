// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de paginación del GetAll de RelMstSolicitudCotizacionDocumentoController (/v1/rel_mst_solicitud_cotizacion_documento), sin base de datos.

const rutaPaginacionRelMstSolicitudCotizacionDocumento = "/v1/rel_mst_solicitud_cotizacion_documento"

// GetAll con limit u offset no válidos responde 400 sin consultar la base.
func TestRelMstSolicitudCotizacionDocumentoGetAllPaginacionInvalida(t *testing.T) {
	for _, parametros := range []string{"limit=-1", "limit=abc", "limit=1.5", "offset=-1", "offset=abc"} {
		t.Run(parametros, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas(map[string]interface{}{"id": 1})
			helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPaginacionRelMstSolicitudCotizacionDocumento+"?"+parametros, ""), http.StatusBadRequest)
			helpers.VerificarSinConsulta(t)
		})
	}
}

// GetAll sin limit ni offset usa limit 10 y offset 0.
func TestRelMstSolicitudCotizacionDocumentoGetAllPaginacionPorDefecto(t *testing.T) {
	helpers.ConsultarOrdenado(t, rutaPaginacionRelMstSolicitudCotizacionDocumento, "", "LIMIT 10")
}

// GetAll con limit=0 no lleva LIMIT: significa sin límite.
func TestRelMstSolicitudCotizacionDocumentoGetAllPaginacionSinLimite(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.ConsultarPagina(t, rutaPaginacionRelMstSolicitudCotizacionDocumento, "limit=0")
	helpers.VerificarSQLAusente(t, "LIMIT")
}
