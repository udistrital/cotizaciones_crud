// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de integración de la auditoría de HistDetSolicitudCotizacion en el PUT, contra la base de datos.

// TestHistDetSolicitudCotizacionUsuarioCreacionIdInmutable: un PUT con otro usuario_creacion_id no cambia el
// valor almacenado.
func TestHistDetSolicitudCotizacionUsuarioCreacionIdInmutable(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistDetSolicitudCotizacion(t)
	antes := helpers.Fila(t, tablaHistDetSolicitudCotizacion, creado.Id)
	if antes["usuario_creacion_id"] == nil {
		t.Fatal("El registro de prueba debe tener usuario_creacion_id asignado")
	}
	cuerpo := helpers.ProbarGetOne(t, rutaHistDetSolicitudCotizacion, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	cuerpo["UsuarioCreacionId"] = helpers.IdInexistente
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaHistDetSolicitudCotizacion+"/"+fmt.Sprint(creado.Id), helpers.JSON(t, cuerpo)), http.StatusOK)
	despues := helpers.Fila(t, tablaHistDetSolicitudCotizacion, creado.Id)
	helpers.VerificarIgual(t, "usuario_creacion_id no cambia tras el PUT",
		fmt.Sprint(despues["usuario_creacion_id"]), fmt.Sprint(antes["usuario_creacion_id"]))
}

// TestHistDetSolicitudCotizacionAuditoriaConservadaIntegracion: un PUT sin activo ni usuario_modificacion_id
// conserva los valores almacenados.
func TestHistDetSolicitudCotizacionAuditoriaConservadaIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistDetSolicitudCotizacion(t)
	antes := helpers.Fila(t, tablaHistDetSolicitudCotizacion, creado.Id)
	cuerpo := helpers.ProbarGetOne(t, rutaHistDetSolicitudCotizacion, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	delete(cuerpo, "Activo")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaHistDetSolicitudCotizacion+"/"+fmt.Sprint(creado.Id), helpers.JSON(t, cuerpo)), http.StatusOK)
	despues := helpers.Fila(t, tablaHistDetSolicitudCotizacion, creado.Id)
	helpers.VerificarIgual(t, "activo se conserva tras el PUT", fmt.Sprint(despues["activo"]), fmt.Sprint(antes["activo"]))
	helpers.VerificarIgual(t, "usuario_modificacion_id se conserva tras el PUT",
		fmt.Sprint(despues["usuario_modificacion_id"]), fmt.Sprint(antes["usuario_modificacion_id"]))
}
