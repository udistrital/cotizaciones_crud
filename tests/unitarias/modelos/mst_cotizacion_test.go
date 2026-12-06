// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddMstCotizacion para los campos escalares opcionales, sin base de datos.

// TestMstCotizacionUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestMstCotizacionUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.MstCotizacion{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		if _, err := models.AddMstCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.MstCotizacion{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioModificacionId:             helpers.Ptr(1),
			UsuarioCreacionId:                 nil,
		}
		if _, err := models.AddMstCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.MstCotizacion{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddMstCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestMstCotizacionUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestMstCotizacionUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetMstCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar MstCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetMstCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar MstCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestMstCotizacionUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestMstCotizacionUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.MstCotizacion{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		if err := models.UpdateMstCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar MstCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.MstCotizacion{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioModificacionId:             helpers.Ptr(1),
			UsuarioCreacionId:                 nil,
		}
		if err := models.UpdateMstCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar MstCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.MstCotizacion{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioModificacionId:             helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(7),
		}
		if err := models.UpdateMstCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.MstCotizacion{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioModificacionId:             helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(9),
		}
		if err := models.UpdateMstCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar MstCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestMstCotizacionUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestMstCotizacionUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.MstCotizacion{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioCreacionId:                 helpers.Ptr(1),
		}
		if _, err := models.AddMstCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.MstCotizacion{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             nil,
		}
		if _, err := models.AddMstCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.MstCotizacion{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddMstCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestMstCotizacionUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestMstCotizacionUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetMstCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar MstCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetMstCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar MstCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestMstCotizacionUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestMstCotizacionUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.MstCotizacion{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioCreacionId:                 helpers.Ptr(1),
		}
		if err := models.UpdateMstCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.MstCotizacion{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             nil,
		}
		if err := models.UpdateMstCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.MstCotizacion{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateMstCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar MstCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
