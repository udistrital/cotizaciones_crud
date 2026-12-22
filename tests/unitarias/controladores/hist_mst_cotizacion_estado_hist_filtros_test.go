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

// Pruebas de los filtros del GetAll de HistMstCotizacionEstadoHistController (/v1/hist_mst_cotizacion_estado_hist), sin base de datos.

const rutaFiltroHistMstCotizacionEstadoHist = "/v1/hist_mst_cotizacion_estado_hist"

// Un campo de filtro inexistente responde 400 en JSON sin consultar la base.
func TestHistMstCotizacionEstadoHistGetAllFiltroInexistente400(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaFiltroHistMstCotizacionEstadoHist+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
	helpers.VerificarSinConsulta(t)
}

// La documentación Swagger del query indica la sintaxis de | y de \|.
func TestHistMstCotizacionEstadoHistSwaggerFiltros(t *testing.T) {
	fuente, err := os.ReadFile("../../../controllers/hist_mst_cotizacion_estado_hist.go")
	if err != nil {
		t.Fatal("No se pudo leer el controlador:", err)
	}
	if !strings.Contains(string(fuente), "|") || !strings.Contains(string(fuente), "\\|") {
		t.Error("La documentación de @Param query debe indicar la sintaxis de | y de \\|")
	}
}
