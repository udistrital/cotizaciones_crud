// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de paginación del GetAll de SolicitudCotizacionObservacionProveedorController (/v1/solicitud_cotizacion_observacion_proveedor), sin base de datos.

const rutaPaginacionSolicitudCotizacionObservacionProveedor = "/v1/solicitud_cotizacion_observacion_proveedor"

// GetAll con limit u offset no válidos responde 400 sin consultar la base.
func TestSolicitudCotizacionObservacionProveedorGetAllPaginacionInvalida(t *testing.T) {
	for _, parametros := range []string{"limit=-1", "limit=abc", "limit=1.5", "offset=-1", "offset=abc"} {
		t.Run(parametros, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas(map[string]interface{}{"id": 1})
			helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPaginacionSolicitudCotizacionObservacionProveedor+"?"+parametros, ""), http.StatusBadRequest)
			helpers.VerificarSinConsulta(t)
		})
	}
}

// GetAll sin limit ni offset usa limit 10 y offset 0.
func TestSolicitudCotizacionObservacionProveedorGetAllPaginacionPorDefecto(t *testing.T) {
	helpers.ConsultarOrdenado(t, rutaPaginacionSolicitudCotizacionObservacionProveedor, "", "LIMIT 10")
}

// GetAll con limit=0 no lleva LIMIT: significa sin límite.
func TestSolicitudCotizacionObservacionProveedorGetAllPaginacionSinLimite(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.ConsultarPagina(t, rutaPaginacionSolicitudCotizacionObservacionProveedor, "limit=0")
	helpers.VerificarSQLAusente(t, "LIMIT")
}
