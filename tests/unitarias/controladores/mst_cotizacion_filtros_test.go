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

// Pruebas de los filtros del GetAll de MstCotizacionController (/v1/mst_cotizacion), sin base de datos.

const rutaFiltroMstCotizacion = "/v1/mst_cotizacion"

// Un campo de filtro inexistente responde 400 en JSON sin consultar la base.
func TestMstCotizacionGetAllFiltroInexistente400(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaFiltroMstCotizacion+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
	helpers.VerificarSinConsulta(t)
}

// La documentación Swagger del query indica la sintaxis de | y de \|.
func TestMstCotizacionSwaggerFiltros(t *testing.T) {
	fuente, err := os.ReadFile("../../../controllers/mst_cotizacion.go")
	if err != nil {
		t.Fatal("No se pudo leer el controlador:", err)
	}
	if !strings.Contains(string(fuente), "|") || !strings.Contains(string(fuente), "\\|") {
		t.Error("La documentación de @Param query debe indicar la sintaxis de | y de \\|")
	}
}
