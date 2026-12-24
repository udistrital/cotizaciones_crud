// Pruebas HTTP del endpoint /v1/solicitudes-cotizacion/listado-versiones con
// la base de datos real (tareas 3.1 y 3.2 del plan de la issue 107): envelope
// 200 con la versión seleccionada, 409 por conflicto de integridad y 400 por
// parámetros inválidos.

package integracion

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// rutaListadoVersionesHTTP es la ruta estática del listado de versiones.
const rutaListadoVersionesHTTP = "/v1/solicitudes-cotizacion/listado-versiones"

// paramsListadoHTTP retorna los parámetros válidos del modo prioritaria con
// la visibilidad de solicitante y la vigencia de aislamiento de los fixtures.
func paramsListadoHTTP() string {
	return fmt.Sprintf("modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoModificandoId=%d&estadoRevisionId=%d&vigencia=%d",
		estadoModListado, estadoRevListado, vigenciaListado)
}

// La petición válida responde el envelope estándar con la versión elegida por
// prioridad y su Total.
func TestListadoVersionesHTTPOk(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	mast := guardarMastListado(t, 1)
	mod := guardarVersionListado(t, mast.Id, estadoModListado, false)

	w := helpers.Peticion(http.MethodGet, rutaListadoVersionesHTTP+"?"+paramsListadoHTTP(), "")
	r := helpers.VerificarExito(t, w, http.StatusOK)
	helpers.VerificarIgual(t, "Total", r.TotalLista(t), 1)
	lista := r.Lista(t)
	if len(lista) != 1 {
		t.Fatalf("Se esperaba 1 fila y se obtuvo %d: %v", len(lista), lista)
	}
	helpers.VerificarIgual(t, "Id de la versión elegida", lista[0]["Id"], float64(mod.Id))
	helpers.VerificarIgual(t, "estado de la versión", lista[0]["EstadoId"], float64(estadoModListado))
}

// Dos versiones prioritarias activas de la misma solicitud responden 409 con
// el Id de la solicitud en el mensaje, sin filas.
func TestListadoVersionesHTTPConflicto(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	mast := guardarMastListado(t, 1)
	guardarVersionListado(t, mast.Id, estadoModListado, false)
	guardarVersionListado(t, mast.Id, estadoRevListado, false)

	w := helpers.Peticion(http.MethodGet, rutaListadoVersionesHTTP+"?"+paramsListadoHTTP(), "")
	r := helpers.VerificarError(t, w, http.StatusConflict)
	if r.Data != nil {
		t.Error("Se esperaba Data nulo y se obtuvo", r.Data)
	}
	if !strings.Contains(r.Message, strconv.Itoa(mast.Id)) {
		t.Errorf("Se esperaba un mensaje con el Id %d y se obtuvo: %s", mast.Id, r.Message)
	}
}

// Los parámetros inválidos responden 400 sin tocar la base.
func TestListadoVersionesHTTPParametrosInvalidos(t *testing.T) {
	helpers.LimpiarSentencia()
	w := helpers.Peticion(http.MethodGet, rutaListadoVersionesHTTP+"?modo=prioritaria", "")
	helpers.VerificarError(t, w, http.StatusBadRequest)
	helpers.VerificarSinConsulta(t)
}
