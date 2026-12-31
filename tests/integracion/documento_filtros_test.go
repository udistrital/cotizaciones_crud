// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de integración de los filtros del GetAll de Documento contra la base de datos.

// Un campo de filtro inexistente responde 400 con la base real.
func TestDocumentoGetAllFiltroInexistente400Integracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaDocumento+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
}

// Id__in con el Id creado y uno inexistente devuelve el registro creado.
func TestDocumentoGetAllFiltroInIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	lista := helpers.ConsultarGetAll(t, rutaDocumento, fmt.Sprintf("query=Id__in:%d|%d", creado.Id, helpers.IdInexistente))
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("Id__in con dos valores debía incluir el registro creado")
	}
}

// __icontains con | devuelve el registro creado si contiene cualquiera de los textos.
func TestDocumentoGetAllFiltroIcontainsOrIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	lista := helpers.ConsultarGetAll(t, rutaDocumento, "query=Nombre__icontains:zzzzzz|pru")
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("__icontains con | debía incluir el registro creado")
	}
}
func TestDocumentoGetAllFiltroIcontainsOrOpcionalIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	lista := helpers.ConsultarGetAll(t, rutaDocumento, "query=Nombre__icontains:zzzzzz|pru")
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("__icontains opcional con | debía incluir el registro creado")
	}
}
