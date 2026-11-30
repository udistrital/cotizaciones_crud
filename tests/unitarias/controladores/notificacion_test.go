// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de NotificacionController (/v1/notificacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaNotificacion = "/v1/notificacion"

// ejemploNotificacion retorna la entidad con todos sus campos de ejemplo.
func ejemploNotificacion() *models.Notificacion {
	return &models.Notificacion{
		ProveedorNotificadoId: 1,
		TerceroNotificaId:     1,
		EstadoEnvioId:         1,
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoNotificacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploNotificacion())
}

// TestPostNotificacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostNotificacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoNotificacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaNotificacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostNotificacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostNotificacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoNotificacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaNotificacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostNotificacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostNotificacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploNotificacion()
	helpers.ProbarPostOpcionales(t, rutaNotificacion, cuerpoNotificacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetNotificacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetNotificacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaNotificacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetNotificacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetNotificacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploNotificacion()
	helpers.ProbarGetOpcionales(t, rutaNotificacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutNotificacionUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutNotificacionUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoNotificacion(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaNotificacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
