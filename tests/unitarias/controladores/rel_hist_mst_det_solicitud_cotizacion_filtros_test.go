// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de los filtros del GetAll de RelHistMstDetSolicitudCotizacionController (/v1/rel_hist_mst_det_solicitud_cotizacion), sin base de datos.

const rutaFiltroRelHistMstDetSolicitudCotizacion = "/v1/rel_hist_mst_det_solicitud_cotizacion"

// Un campo de filtro inexistente responde 400 en JSON sin consultar la base.
func TestRelHistMstDetSolicitudCotizacionGetAllFiltroInexistente400(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaFiltroRelHistMstDetSolicitudCotizacion+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
	helpers.VerificarSinConsulta(t)
}

// La documentación Swagger del query indica la sintaxis de | y de \|.
func TestRelHistMstDetSolicitudCotizacionSwaggerFiltros(t *testing.T) {
	fuente, err := os.ReadFile("../../../controllers/rel_hist_mst_det_solicitud_cotizacion.go")
	if err != nil {
		t.Fatal("No se pudo leer el controlador:", err)
	}
	if !strings.Contains(string(fuente), "|") || !strings.Contains(string(fuente), "\\|") {
		t.Error("La documentación de @Param query debe indicar la sintaxis de | y de \\|")
	}
}
