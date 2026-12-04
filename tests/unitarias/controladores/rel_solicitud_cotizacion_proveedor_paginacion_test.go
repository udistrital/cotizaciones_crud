// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de paginación del GetAll de RelSolicitudCotizacionProveedorController (/v1/rel_solicitud_cotizacion_proveedor), sin base de datos.

const rutaPaginacionRelSolicitudCotizacionProveedor = "/v1/rel_solicitud_cotizacion_proveedor"

// GetAll con limit u offset no válidos responde 400 sin consultar la base.
func TestRelSolicitudCotizacionProveedorGetAllPaginacionInvalida(t *testing.T) {
	for _, parametros := range []string{"limit=-1", "limit=abc", "limit=1.5", "offset=-1", "offset=abc"} {
		t.Run(parametros, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas(map[string]interface{}{"id": 1})
			helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPaginacionRelSolicitudCotizacionProveedor+"?"+parametros, ""), http.StatusBadRequest)
			helpers.VerificarSinConsulta(t)
		})
	}
}

// GetAll sin limit ni offset usa limit 10 y offset 0.
func TestRelSolicitudCotizacionProveedorGetAllPaginacionPorDefecto(t *testing.T) {
	helpers.ConsultarOrdenado(t, rutaPaginacionRelSolicitudCotizacionProveedor, "", "LIMIT 10")
}

// GetAll con limit=0 no lleva LIMIT: significa sin límite.
func TestRelSolicitudCotizacionProveedorGetAllPaginacionSinLimite(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.ConsultarPagina(t, rutaPaginacionRelSolicitudCotizacionProveedor, "limit=0")
	helpers.VerificarSQLAusente(t, "LIMIT")
}
