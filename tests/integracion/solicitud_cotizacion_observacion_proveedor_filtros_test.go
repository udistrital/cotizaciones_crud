// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de integración de los filtros del GetAll de SolicitudCotizacionObservacionProveedor contra la base de datos.

// Un campo de filtro inexistente responde 400 con la base real.
func TestSolicitudCotizacionObservacionProveedorGetAllFiltroInexistente400Integracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaSolicitudCotizacionObservacionProveedor+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
}

// Id__in con el Id creado y uno inexistente devuelve el registro creado.
func TestSolicitudCotizacionObservacionProveedorGetAllFiltroInIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearSolicitudCotizacionObservacionProveedor(t)
	lista := helpers.ConsultarGetAll(t, rutaSolicitudCotizacionObservacionProveedor, fmt.Sprintf("query=Id__in:%d|%d", creado.Id, helpers.IdInexistente))
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("Id__in con dos valores debía incluir el registro creado")
	}
}
func TestSolicitudCotizacionObservacionProveedorGetAllFiltroIcontainsOrOpcionalIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearSolicitudCotizacionObservacionProveedor(t)
	lista := helpers.ConsultarGetAll(t, rutaSolicitudCotizacionObservacionProveedor, "query=Texto__icontains:zzzzzz|pru")
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("__icontains opcional con | debía incluir el registro creado")
	}
}
