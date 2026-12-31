// Pruebas del GET /v1/solicitudes-cotizacion/listado-versiones con la base
// falsa, sin base de datos: envelope estándar, página vacía con Total, 409 por
// conflicto de integridad y 500 cuando la base no está disponible (tareas 3.2
// y 3.3 del plan de la issue 107).

package controladores

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// filaListadoFalsa retorna una fila completa del listado para la base falsa,
// con conflicto 0 para que la respuesta sea exitosa.
func filaListadoFalsa() map[string]interface{} {
	return map[string]interface{}{
		"id":                          7,
		"mst_solicitud_cotizacion_id": 15,
		"estado_id":                   9101,
		"numero_solicitud":            "SOL-1",
		"vigencia":                    2031,
		"unidad_ejecutora_id":         5,
		"tipo_bien_servicio_id":       6,
		"titulo":                      "Título de prueba",
		"fecha_apertura":              "2026-03-01",
		"fecha_cierre":                "2026-04-01",
		"dependencia_solicitante_id":  7,
		"total":                       1,
		"conflicto":                   0,
		"conflicto_ids":               "",
	}
}

// La consulta responde el envelope estándar con la lista de versiones y el
// Total del conjunto final, y cada fila expone los campos del DTO.
func TestListadoVersionesGetEnvelope(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFila(filaListadoFalsa())
	w := helpers.Peticion(http.MethodGet, rutaListadoVersiones+"?"+baseListadoPrioritaria(), "")
	r := helpers.VerificarExito(t, w, http.StatusOK)
	lista := r.Lista(t)
	if len(lista) != 1 {
		t.Fatalf("Se esperaba 1 fila y se obtuvo %d: %v", len(lista), lista)
	}
	fila := lista[0]
	helpers.VerificarIgual(t, "Id de la versión", fila["Id"], float64(7))
	helpers.VerificarIgual(t, "Id del maestro", fila["MstSolicitudCotizacionId"], float64(15))
	helpers.VerificarIgual(t, "estado", fila["EstadoId"], float64(9101))
	helpers.VerificarIgual(t, "número de solicitud", fila["NumeroSolicitud"], "SOL-1")
	helpers.VerificarIgual(t, "vigencia", fila["Vigencia"], float64(2031))
	helpers.VerificarIgual(t, "fecha de apertura", fila["FechaApertura"], "2026-03-01")
	helpers.VerificarIgual(t, "fecha de cierre", fila["FechaCierre"], "2026-04-01")
	helpers.VerificarIgual(t, "Total", r.TotalLista(t), 1)
}

// El modo estados conserva el envelope y envía la lista de estados y filtros
// como argumentos enlazados a la consulta SQL.
func TestListadoVersionesGetEstadosConFiltrosYEnvelope(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFila(filaListadoFalsa())
	parametros := baseListadoEstados() +
		"&vigencia=2031&unidadEjecutoraId=77101&tipoBienServicioId=77201" +
		"&busqueda=Coincidencia%20literal&pagina=1&tamanio=2"

	w := helpers.Peticion(http.MethodGet, rutaListadoVersiones+"?"+parametros, "")
	r := helpers.VerificarExito(t, w, http.StatusOK)
	lista := r.Lista(t)
	if len(lista) != 1 {
		t.Fatalf("Se esperaba 1 fila y se obtuvo %d: %v", len(lista), lista)
	}
	helpers.VerificarIgual(t, "Id de la versión", lista[0]["Id"], float64(7))
	helpers.VerificarIgual(t, "Total", r.TotalLista(t), 1)

	sentencia := helpers.UltimaSentencia()
	if got := len(sentencia.Args); got != 16 {
		t.Fatalf("Se esperaban 16 argumentos enlazados y se obtuvieron %d: %v", got, sentencia.Args)
	}
	args := fmt.Sprint(sentencia.Args)
	for _, valor := range []string{"9101", "9102", "2031", "1", "77101", "77201", "Coincidencia literal", "2"} {
		if !strings.Contains(args, valor) {
			t.Errorf("Se esperaba el valor %q entre los argumentos enlazados: %s", valor, args)
		}
	}
	helpers.VerificarSQL(t, "h.estado_id IN")
	helpers.VerificarSQL(t, "h.unidad_ejecutora_id")
	helpers.VerificarSQL(t, "h.tipo_bien_servicio_id")
	helpers.VerificarSQL(t, "strpos(lower(h.titulo)")
}

// Una página fuera del rango responde lista vacía (no nula) con el Total del
// conjunto final.
func TestListadoVersionesGetPaginaVacia(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFila(map[string]interface{}{"id": nil, "total": 3, "conflicto": 0, "conflicto_ids": ""})
	w := helpers.Peticion(http.MethodGet, rutaListadoVersiones+"?"+baseListadoPrioritaria()+"&pagina=5&tamanio=10", "")
	r := helpers.VerificarExito(t, w, http.StatusOK)
	if lista := r.Lista(t); len(lista) != 0 {
		t.Errorf("Se esperaba una lista vacía y se obtuvo: %v", lista)
	}
	helpers.VerificarIgual(t, "Total", r.TotalLista(t), 3)
}

// El conflicto de integridad responde 409 con Data nulo y un mensaje que
// identifica las solicitudes en conflicto, sin devolver filas.
func TestListadoVersionesGetConflicto(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFila(map[string]interface{}{"id": 7, "total": 1, "conflicto": 1, "conflicto_ids": "42"})
	w := helpers.Peticion(http.MethodGet, rutaListadoVersiones+"?"+baseListadoPrioritaria(), "")
	r := helpers.VerificarError(t, w, http.StatusConflict)
	if r.Data != nil {
		t.Error("Se esperaba Data nulo y se obtuvo", r.Data)
	}
	if !strings.Contains(r.Message, "Error service GetListadoVersiones") {
		t.Errorf("Se esperaba un mensaje del servicio y se obtuvo: %s", r.Message)
	}
	if !strings.Contains(r.Message, "42") {
		t.Errorf("Se esperaba un mensaje con las solicitudes en conflicto y se obtuvo: %s", r.Message)
	}
	helpers.VerificarSQL(t, "SELECT")
}

// Un fallo de conexión con la base responde 500 sin exponer detalles internos.
func TestListadoVersionesGetBaseNoDisponible(t *testing.T) {
	helpers.ProbarErrorPersistencia(t, http.MethodGet, rutaListadoVersiones+"?"+baseListadoPrioritaria(), "", "SELECT", helpers.ErrBaseNoDisponible, http.StatusInternalServerError, "GetListadoVersiones")
}
