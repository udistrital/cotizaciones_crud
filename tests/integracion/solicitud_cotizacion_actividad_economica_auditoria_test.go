// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de integración de la auditoría de SolicitudCotizacionActividadEconomica en el PUT, contra la base de datos.

// TestSolicitudCotizacionActividadEconomicaUsuarioCreacionIdInmutable: un PUT con otro usuario_creacion_id no cambia el
// valor almacenado.
func TestSolicitudCotizacionActividadEconomicaUsuarioCreacionIdInmutable(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearSolicitudCotizacionActividadEconomica(t)
	antes := helpers.Fila(t, tablaSolicitudCotizacionActividadEconomica, creado.Id)
	if antes["usuario_creacion_id"] == nil {
		t.Fatal("El registro de prueba debe tener usuario_creacion_id asignado")
	}
	cuerpo := helpers.ProbarGetOne(t, rutaSolicitudCotizacionActividadEconomica, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	cuerpo["UsuarioCreacionId"] = helpers.IdInexistente
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionActividadEconomica+"/"+fmt.Sprint(creado.Id), helpers.JSON(t, cuerpo)), http.StatusOK)
	despues := helpers.Fila(t, tablaSolicitudCotizacionActividadEconomica, creado.Id)
	helpers.VerificarIgual(t, "usuario_creacion_id no cambia tras el PUT",
		fmt.Sprint(despues["usuario_creacion_id"]), fmt.Sprint(antes["usuario_creacion_id"]))
}

// TestSolicitudCotizacionActividadEconomicaAuditoriaConservadaIntegracion: un PUT sin activo ni usuario_modificacion_id
// conserva los valores almacenados.
func TestSolicitudCotizacionActividadEconomicaAuditoriaConservadaIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearSolicitudCotizacionActividadEconomica(t)
	antes := helpers.Fila(t, tablaSolicitudCotizacionActividadEconomica, creado.Id)
	cuerpo := helpers.ProbarGetOne(t, rutaSolicitudCotizacionActividadEconomica, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	delete(cuerpo, "Activo")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionActividadEconomica+"/"+fmt.Sprint(creado.Id), helpers.JSON(t, cuerpo)), http.StatusOK)
	despues := helpers.Fila(t, tablaSolicitudCotizacionActividadEconomica, creado.Id)
	helpers.VerificarIgual(t, "activo se conserva tras el PUT", fmt.Sprint(despues["activo"]), fmt.Sprint(antes["activo"]))
	helpers.VerificarIgual(t, "usuario_modificacion_id se conserva tras el PUT",
		fmt.Sprint(despues["usuario_modificacion_id"]), fmt.Sprint(antes["usuario_modificacion_id"]))
}
