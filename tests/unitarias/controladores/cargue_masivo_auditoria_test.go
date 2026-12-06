// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de auditoría del PUT de CargueMasivoController (/v1/cargue_masivo), sin base de datos.

// TestPutCargueMasivoUsuarioCreacionIdInmutable: con usuario_creacion_id ya asignado, el PUT
// responde 200, no incluye la columna en el UPDATE y devuelve el valor almacenado.
func TestPutCargueMasivoUsuarioCreacionIdInmutable(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
	cuerpo := cuerpoValidacionCargueMasivo(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	r := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaCargueMasivo+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	helpers.VerificarValorLeido(t, "UsuarioCreacionId", float64(5), r.Dato(t)["UsuarioCreacionId"])
}

// TestPutCargueMasivoUsuarioCreacionIdAsignaNull: con usuario_creacion_id null, el PUT
// asigna el valor enviado.
func TestPutCargueMasivoUsuarioCreacionIdAsignaNull(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
	cuerpo := cuerpoValidacionCargueMasivo(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaCargueMasivo+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 999)
}

// TestPutCargueMasivoAuditoriaConservada: un PUT sin activo ni usuario_modificacion_id
// conserva los valores almacenados y no escribe ceros.
func TestPutCargueMasivoAuditoriaConservada(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"activo": true, "usuario_modificacion_id": 7})
	cuerpo := cuerpoValidacionCargueMasivo(t)
	cuerpo["Id"] = 1
	delete(cuerpo, "Activo")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaCargueMasivo+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "activo", true)
	helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", 7)
}
