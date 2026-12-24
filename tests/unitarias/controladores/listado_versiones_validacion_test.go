// Pruebas de validación de parámetros del GET
// /v1/solicitudes-cotizacion/listado-versiones, sin base de datos: cada
// petición inválida responde 400 con el envelope institucional antes de
// consultar la base (tarea 3.1 del plan de la issue 107).

package controladores

import (
	"net/http"
	"strings"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// rutaListadoVersiones es la ruta estática del listado de versiones.
const rutaListadoVersiones = "/v1/solicitudes-cotizacion/listado-versiones"

// baseListadoPrioritaria retorna los parámetros válidos del modo prioritaria,
// sobre los que cada caso agrega el parámetro inválido a probar.
func baseListadoPrioritaria() string {
	return "modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoModificandoId=9101&estadoRevisionId=9102"
}

// baseListadoEstados retorna los parámetros válidos del modo estados.
func baseListadoEstados() string {
	return "modo=estados&visibilidad=solicitante&terceroId=1&estados=9101|9102"
}

// baseListadoPrioritariaSinTercero retorna los parámetros válidos del modo
// prioritaria sin terceroId, para los casos que prueban ese parámetro.
func baseListadoPrioritariaSinTercero() string {
	return "modo=prioritaria&visibilidad=solicitante&estadoModificandoId=9101&estadoRevisionId=9102"
}

// Cada parámetro inválido responde 400 con un mensaje que lo identifica y sin
// ejecutar ninguna sentencia SQL.
func TestListadoVersionesParametrosInvalidos(t *testing.T) {
	casos := []struct {
		nombre     string
		parametros string
		mencion    string
	}{
		{"sin parámetros", "", "modo"},
		{"modo desconocido", "modo=otra&visibilidad=solicitante&terceroId=1&estadoModificandoId=9101&estadoRevisionId=9102", "modo"},
		{"visibilidad ausente", "modo=prioritaria&terceroId=1&estadoModificandoId=9101&estadoRevisionId=9102", "visibilidad"},
		{"visibilidad desconocida", "modo=prioritaria&visibilidad=publica&terceroId=1&estadoModificandoId=9101&estadoRevisionId=9102", "visibilidad"},
		{"terceroId ausente", "modo=prioritaria&visibilidad=solicitante&estadoModificandoId=9101&estadoRevisionId=9102", "terceroId"},
		{"terceroId vacío", baseListadoPrioritariaSinTercero() + "&terceroId=", "terceroId"},
		{"terceroId cero", baseListadoPrioritariaSinTercero() + "&terceroId=0", "terceroId"},
		{"terceroId negativo", baseListadoPrioritariaSinTercero() + "&terceroId=-3", "terceroId"},
		{"terceroId no numérico", baseListadoPrioritariaSinTercero() + "&terceroId=abc", "terceroId"},
		{"terceroId fuera de rango", baseListadoPrioritariaSinTercero() + "&terceroId=2147483648", "terceroId"},
		{"estadoModificandoId ausente", "modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoRevisionId=9102", "estadoModificandoId"},
		{"estadoModificandoId cero", "modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoModificandoId=0&estadoRevisionId=9102", "estadoModificandoId"},
		{"estadoModificandoId fuera de rango", "modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoModificandoId=2147483648&estadoRevisionId=9102", "estadoModificandoId"},
		{"estadoRevisionId ausente", "modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoModificandoId=9101", "estadoRevisionId"},
		{"estadoRevisionId cero", "modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoModificandoId=9101&estadoRevisionId=0", "estadoRevisionId"},
		{"estadoRevisionId fuera de rango", "modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoModificandoId=9101&estadoRevisionId=2147483648", "estadoRevisionId"},
		{"estados iguales", "modo=prioritaria&visibilidad=solicitante&terceroId=1&estadoModificandoId=9101&estadoRevisionId=9101", "estadoRevisionId"},
		{"modo estados sin estados", "modo=estados&visibilidad=solicitante&terceroId=1", "estados"},
		{"estados vacío", "modo=estados&visibilidad=solicitante&terceroId=1&estados=", "estados"},
		{"estados no numérico", "modo=estados&visibilidad=solicitante&terceroId=1&estados=abc", "estados"},
		{"estados con cero", "modo=estados&visibilidad=solicitante&terceroId=1&estados=0", "estados"},
		{"estados negativo", "modo=estados&visibilidad=solicitante&terceroId=1&estados=-1", "estados"},
		{"estados fuera de rango", "modo=estados&visibilidad=solicitante&terceroId=1&estados=2147483648", "estados"},
		{"estados repetidos", "modo=estados&visibilidad=solicitante&terceroId=1&estados=9101|9101", "estados"},
		{"estados con separador vacío", "modo=estados&visibilidad=solicitante&terceroId=1&estados=9101|", "estados"},
		{"vigencia cero", baseListadoPrioritaria() + "&vigencia=0", "vigencia"},
		{"vigencia no numérica", baseListadoPrioritaria() + "&vigencia=abc", "vigencia"},
		{"vigencia fuera de rango", baseListadoPrioritaria() + "&vigencia=40000", "vigencia"},
		{"unidadEjecutoraId cero", baseListadoPrioritaria() + "&unidadEjecutoraId=0", "unidadEjecutoraId"},
		{"unidadEjecutoraId no numérica", baseListadoPrioritaria() + "&unidadEjecutoraId=abc", "unidadEjecutoraId"},
		{"tipoBienServicioId negativo", baseListadoPrioritaria() + "&tipoBienServicioId=-1", "tipoBienServicioId"},
		{"pagina negativa", baseListadoPrioritaria() + "&pagina=-1", "pagina"},
		{"pagina no numérica", baseListadoPrioritaria() + "&pagina=abc", "pagina"},
		{"tamanio cero", baseListadoPrioritaria() + "&tamanio=0", "tamanio"},
		{"tamanio mayor que 100", baseListadoPrioritaria() + "&tamanio=101", "tamanio"},
		{"tamanio negativo", baseListadoPrioritaria() + "&tamanio=-1", "tamanio"},
		{"tamanio no numérico", baseListadoPrioritaria() + "&tamanio=abc", "tamanio"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			helpers.LimpiarSentencia()
			w := helpers.Peticion(http.MethodGet, rutaListadoVersiones+"?"+caso.parametros, "")
			r := helpers.VerificarError(t, w, http.StatusBadRequest)
			if r.Data != nil {
				t.Error("Se esperaba Data nulo y se obtuvo", r.Data)
			}
			if !strings.Contains(r.Message, caso.mencion) {
				t.Errorf("Se esperaba un mensaje que mencione %q y se obtuvo: %s", caso.mencion, r.Message)
			}
			helpers.VerificarSinConsulta(t)
		})
	}
}

// Los parámetros de un modo que no se usa se ignoran: no producen 400.
func TestListadoVersionesParametrosDeOtroModoIgnorados(t *testing.T) {
	casos := []struct {
		nombre     string
		parametros string
	}{
		{"estados extra en prioritaria", baseListadoPrioritaria() + "&estados=9101|9102"},
		{"prioritaria extra en estados", baseListadoEstados() + "&estadoModificandoId=9101&estadoRevisionId=9102"},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFila(map[string]interface{}{"id": 7, "total": 1, "conflicto": 0, "conflicto_ids": ""})
			w := helpers.Peticion(http.MethodGet, rutaListadoVersiones+"?"+caso.parametros, "")
			helpers.VerificarExito(t, w, http.StatusOK)
		})
	}
}
