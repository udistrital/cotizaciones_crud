// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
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
		UsuarioModificacionId:             1,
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
	helpers.ProbarPostOpcionales(t, rutaDecisionSolicitante, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostDecisionSolicitanteOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostDecisionSolicitanteOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDecisionSolicitante(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaDecisionSolicitante, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostDecisionSolicitanteOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostDecisionSolicitanteOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDecisionSolicitante()
	helpers.ProbarPostOpcionales(t, rutaDecisionSolicitante, cuerpoDecisionSolicitante(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetDecisionSolicitanteOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetDecisionSolicitanteOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaDecisionSolicitante, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetDecisionSolicitanteOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetDecisionSolicitanteOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDecisionSolicitante()
	helpers.ProbarGetOpcionales(t, rutaDecisionSolicitante, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutDecisionSolicitanteUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutDecisionSolicitanteUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoDecisionSolicitante(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaDecisionSolicitante+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
