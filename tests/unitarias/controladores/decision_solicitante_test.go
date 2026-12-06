// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de DecisionSolicitanteController (/v1/decision_solicitante), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaDecisionSolicitante = "/v1/decision_solicitante"

// ejemploDecisionSolicitante retorna la entidad con todos sus campos de ejemplo.
func ejemploDecisionSolicitante() *models.DecisionSolicitante {
	return &models.DecisionSolicitante{
		RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
		MensajeAProveedor:                 "Prueba",
		ResultadoId:                       1,
		UsuarioCreacionId:                 helpers.Ptr(1),
		UsuarioModificacionId:             helpers.Ptr(1),
	}
}

func cuerpoDecisionSolicitante(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploDecisionSolicitante())
}

// TestPostDecisionSolicitanteOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostDecisionSolicitanteOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoDecisionSolicitante(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaDecisionSolicitante, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostDecisionSolicitanteOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostDecisionSolicitanteOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDecisionSolicitante(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaDecisionSolicitante, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostDecisionSolicitanteOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostDecisionSolicitanteOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDecisionSolicitante()
	helpers.ProbarPostOpcionales(t, rutaDecisionSolicitante, cuerpoDecisionSolicitante(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetDecisionSolicitanteOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetDecisionSolicitanteOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaDecisionSolicitante, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetDecisionSolicitanteOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetDecisionSolicitanteOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDecisionSolicitante()
	helpers.ProbarGetOpcionales(t, rutaDecisionSolicitante, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutDecisionSolicitanteOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutDecisionSolicitanteOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoDecisionSolicitante(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaDecisionSolicitante, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutDecisionSolicitanteOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutDecisionSolicitanteOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDecisionSolicitante(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaDecisionSolicitante, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutDecisionSolicitanteOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutDecisionSolicitanteOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDecisionSolicitante()
	helpers.ProbarPutOpcionales(t, rutaDecisionSolicitante, cuerpoDecisionSolicitante(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
