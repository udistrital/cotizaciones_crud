// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddRelSolicitudCotizacionProveedor para los campos escalares opcionales, sin base de datos.

// TestRelSolicitudCotizacionProveedorUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestRelSolicitudCotizacionProveedorUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.RelSolicitudCotizacionProveedor{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddRelSolicitudCotizacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.RelSolicitudCotizacionProveedor{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        nil,
		}
		if _, err := models.AddRelSolicitudCotizacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.RelSolicitudCotizacionProveedor{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddRelSolicitudCotizacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestRelSolicitudCotizacionProveedorUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestRelSolicitudCotizacionProveedorUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetRelSolicitudCotizacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetRelSolicitudCotizacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestRelSolicitudCotizacionProveedorUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestRelSolicitudCotizacionProveedorUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.RelSolicitudCotizacionProveedor{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateRelSolicitudCotizacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.RelSolicitudCotizacionProveedor{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        nil,
		}
		if err := models.UpdateRelSolicitudCotizacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.RelSolicitudCotizacionProveedor{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        helpers.Ptr(7),
		}
		if err := models.UpdateRelSolicitudCotizacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.RelSolicitudCotizacionProveedor{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        helpers.Ptr(9),
		}
		if err := models.UpdateRelSolicitudCotizacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestRelSolicitudCotizacionProveedorUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestRelSolicitudCotizacionProveedorUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.RelSolicitudCotizacionProveedor{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
		}
		if _, err := models.AddRelSolicitudCotizacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.RelSolicitudCotizacionProveedor{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    nil,
		}
		if _, err := models.AddRelSolicitudCotizacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.RelSolicitudCotizacionProveedor{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddRelSolicitudCotizacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestRelSolicitudCotizacionProveedorUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestRelSolicitudCotizacionProveedorUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetRelSolicitudCotizacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetRelSolicitudCotizacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestRelSolicitudCotizacionProveedorUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestRelSolicitudCotizacionProveedorUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.RelSolicitudCotizacionProveedor{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
		}
		if err := models.UpdateRelSolicitudCotizacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.RelSolicitudCotizacionProveedor{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    nil,
		}
		if err := models.UpdateRelSolicitudCotizacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.RelSolicitudCotizacionProveedor{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			ProveedorId:              1,
			NotificacionId:           &models.Notificacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateRelSolicitudCotizacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar RelSolicitudCotizacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
