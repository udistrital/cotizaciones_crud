// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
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
		UsuarioModificacionId: helpers.Ptr(1),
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
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaNotificacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostNotificacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostNotificacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoNotificacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaNotificacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostNotificacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostNotificacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploNotificacion()
	helpers.ProbarPostOpcionales(t, rutaNotificacion, cuerpoNotificacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetNotificacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetNotificacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaNotificacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetNotificacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetNotificacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploNotificacion()
	helpers.ProbarGetOpcionales(t, rutaNotificacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutNotificacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutNotificacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoNotificacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaNotificacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutNotificacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutNotificacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoNotificacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaNotificacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutNotificacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutNotificacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploNotificacion()
	helpers.ProbarPutOpcionales(t, rutaNotificacion, cuerpoNotificacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
