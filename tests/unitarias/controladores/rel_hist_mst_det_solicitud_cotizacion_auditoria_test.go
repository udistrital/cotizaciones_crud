// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de auditoría del PUT de RelHistMstDetSolicitudCotizacionController (/v1/rel_hist_mst_det_solicitud_cotizacion), sin base de datos.

// TestPutRelHistMstDetSolicitudCotizacionUsuarioCreacionIdInmutable: con usuario_creacion_id ya asignado, el PUT
// responde 200, no incluye la columna en el UPDATE y devuelve el valor almacenado.
func TestPutRelHistMstDetSolicitudCotizacionUsuarioCreacionIdInmutable(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
	cuerpo := cuerpoValidacionRelHistMstDetSolicitudCotizacion(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	r := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaRelHistMstDetSolicitudCotizacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	helpers.VerificarValorLeido(t, "UsuarioCreacionId", float64(5), r.Dato(t)["UsuarioCreacionId"])
}

// TestPutRelHistMstDetSolicitudCotizacionUsuarioCreacionIdAsignaNull: con usuario_creacion_id null, el PUT
// asigna el valor enviado.
func TestPutRelHistMstDetSolicitudCotizacionUsuarioCreacionIdAsignaNull(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
	cuerpo := cuerpoValidacionRelHistMstDetSolicitudCotizacion(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaRelHistMstDetSolicitudCotizacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 999)
}

// TestPutRelHistMstDetSolicitudCotizacionAuditoriaConservada: un PUT sin activo ni usuario_modificacion_id
// conserva los valores almacenados y no escribe ceros.
func TestPutRelHistMstDetSolicitudCotizacionAuditoriaConservada(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"activo": true, "usuario_modificacion_id": 7})
	cuerpo := cuerpoValidacionRelHistMstDetSolicitudCotizacion(t)
	cuerpo["Id"] = 1
	delete(cuerpo, "Activo")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaRelHistMstDetSolicitudCotizacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "activo", true)
	helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", 7)
}
