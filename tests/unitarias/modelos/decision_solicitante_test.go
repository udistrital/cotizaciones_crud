// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddDecisionSolicitante para los campos escalares opcionales, sin base de datos.

// TestDecisionSolicitanteUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestDecisionSolicitanteUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.DecisionSolicitante{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			MensajeAProveedor:                 "Prueba",
			ResultadoId:                       1,
			UsuarioModificacionId:             1,
		}
		if _, err := models.AddDecisionSolicitante(m); err != nil {
			t.Fatal("No se pudo agregar DecisionSolicitante:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.DecisionSolicitante{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			MensajeAProveedor:                 "Prueba",
			ResultadoId:                       1,
			UsuarioModificacionId:             1,
			UsuarioCreacionId:                 nil,
		}
		if _, err := models.AddDecisionSolicitante(m); err != nil {
			t.Fatal("No se pudo agregar DecisionSolicitante:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.DecisionSolicitante{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			MensajeAProveedor:                 "Prueba",
			ResultadoId:                       1,
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddDecisionSolicitante(m); err != nil {
			t.Fatal("No se pudo agregar DecisionSolicitante:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestDecisionSolicitanteUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestDecisionSolicitanteUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetDecisionSolicitanteById(1)
		if err != nil {
			t.Fatal("No se pudo consultar DecisionSolicitante:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetDecisionSolicitanteById(1)
		if err != nil {
			t.Fatal("No se pudo consultar DecisionSolicitante:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestDecisionSolicitanteUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestDecisionSolicitanteUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.DecisionSolicitante{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			MensajeAProveedor:                 "Prueba",
			ResultadoId:                       1,
			UsuarioModificacionId:             1,
		}
		if err := models.UpdateDecisionSolicitanteById(m); err != nil {
			t.Fatal("No se pudo actualizar DecisionSolicitante:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.DecisionSolicitante{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			MensajeAProveedor:                 "Prueba",
			ResultadoId:                       1,
			UsuarioModificacionId:             1,
			UsuarioCreacionId:                 nil,
		}
		if err := models.UpdateDecisionSolicitanteById(m); err != nil {
			t.Fatal("No se pudo actualizar DecisionSolicitante:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.DecisionSolicitante{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			MensajeAProveedor:                 "Prueba",
			ResultadoId:                       1,
			UsuarioModificacionId:             1,
			UsuarioCreacionId:                 helpers.Ptr(7),
		}
		if err := models.UpdateDecisionSolicitanteById(m); err != nil {
			t.Fatal("No se pudo actualizar DecisionSolicitante:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.DecisionSolicitante{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			MensajeAProveedor:                 "Prueba",
			ResultadoId:                       1,
			UsuarioModificacionId:             1,
			UsuarioCreacionId:                 helpers.Ptr(9),
		}
		if err := models.UpdateDecisionSolicitanteById(m); err != nil {
			t.Fatal("No se pudo actualizar DecisionSolicitante:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}
