// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de integración de los filtros del GetAll de HistMstSolicitudCotizacionEstadoHist contra la base de datos.

// Un campo de filtro inexistente responde 400 con la base real.
func TestHistMstSolicitudCotizacionEstadoHistGetAllFiltroInexistente400Integracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaHistMstSolicitudCotizacionEstadoHist+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
}

// Id__in con el Id creado y uno inexistente devuelve el registro creado.
func TestHistMstSolicitudCotizacionEstadoHistGetAllFiltroInIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstSolicitudCotizacionEstadoHist(t)
	lista := helpers.ConsultarGetAll(t, rutaHistMstSolicitudCotizacionEstadoHist, fmt.Sprintf("query=Id__in:%d|%d", creado.Id, helpers.IdInexistente))
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("Id__in con dos valores debía incluir el registro creado")
	}
}

// __icontains con | devuelve el registro creado si contiene cualquiera de los textos.
func TestHistMstSolicitudCotizacionEstadoHistGetAllFiltroIcontainsOrIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstSolicitudCotizacionEstadoHist(t)
	lista := helpers.ConsultarGetAll(t, rutaHistMstSolicitudCotizacionEstadoHist, "query=Justificacion__icontains:zzzzzz|pru")
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("__icontains con | debía incluir el registro creado")
	}
}
