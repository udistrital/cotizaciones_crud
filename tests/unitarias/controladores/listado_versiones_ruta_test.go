// Pruebas de enrutamiento del listado de versiones, sin base de datos: la
// ruta estática resuelve al controlador nuevo y no colisiona con el :id ni
// con el GET genérico de hist_mst_solicitud_cotizacion (tarea 3.3 del plan
// de la issue 107).

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// La ruta estática sin parámetros llega al controlador del listado, que
// responde 400 en la validación antes de consultar la base.
func TestListadoVersionesRutaEstaticaResuelve(t *testing.T) {
	helpers.LimpiarSentencia()
	w := helpers.Peticion(http.MethodGet, rutaListadoVersiones, "")
	helpers.VerificarError(t, w, http.StatusBadRequest)
	helpers.VerificarSinConsulta(t)
}

// La ruta del listado con parámetros válidos responde 200.
func TestListadoVersionesRutaEstaticaValida(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFila(filaListadoFalsa())
	w := helpers.Peticion(http.MethodGet, rutaListadoVersiones+"?"+baseListadoPrioritaria(), "")
	helpers.VerificarExito(t, w, http.StatusOK)
}

// El GET genérico de hist_mst_solicitud_cotizacion sigue resolviendo con su
// paginación: la ruta nueva vive en otro espacio de nombres.
func TestListadoVersionesNoColisionaConGetAllGenerico(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	lista, total := helpers.ConsultarPagina(t, "/v1/hist_mst_solicitud_cotizacion", "limit=1")
	if len(lista) != 1 || total < 1 {
		t.Errorf("Se esperaba al menos 1 fila del GET genérico y se obtuvo %d con Total %d", len(lista), total)
	}
}

// El espacio de nombres nuevo no define una ruta con :id: no hay una ruta
// paramétrica que pueda sombrear la ruta estática del listado.
func TestListadoVersionesRutaConIdNoExiste(t *testing.T) {
	helpers.LimpiarSentencia()
	w := helpers.Peticion(http.MethodGet, "/v1/solicitudes-cotizacion/999", "")
	helpers.VerificarError(t, w, http.StatusNotFound)
	helpers.VerificarSinConsulta(t)
}
