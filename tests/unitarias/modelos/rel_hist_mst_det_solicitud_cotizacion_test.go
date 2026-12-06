// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddRelHistMstDetSolicitudCotizacion para los campos escalares opcionales, sin base de datos.

// TestRelHistMstDetSolicitudCotizacionUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestRelHistMstDetSolicitudCotizacionUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.RelHistMstDetSolicitudCotizacion{
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if _, err := models.AddRelHistMstDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.RelHistMstDetSolicitudCotizacion{
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddRelHistMstDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.RelHistMstDetSolicitudCotizacion{
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddRelHistMstDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestRelHistMstDetSolicitudCotizacionUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestRelHistMstDetSolicitudCotizacionUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetRelHistMstDetSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetRelHistMstDetSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestRelHistMstDetSolicitudCotizacionUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestRelHistMstDetSolicitudCotizacionUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.RelHistMstDetSolicitudCotizacion{
			Id:                    1,
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if err := models.UpdateRelHistMstDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.RelHistMstDetSolicitudCotizacion{
			Id:                    1,
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdateRelHistMstDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.RelHistMstDetSolicitudCotizacion{
			Id:                    1,
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdateRelHistMstDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.RelHistMstDetSolicitudCotizacion{
			Id:                    1,
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdateRelHistMstDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestRelHistMstDetSolicitudCotizacionUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestRelHistMstDetSolicitudCotizacionUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.RelHistMstDetSolicitudCotizacion{
			MaestroId:         &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:         &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioCreacionId: helpers.Ptr(1),
		}
		if _, err := models.AddRelHistMstDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.RelHistMstDetSolicitudCotizacion{
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: nil,
		}
		if _, err := models.AddRelHistMstDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.RelHistMstDetSolicitudCotizacion{
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddRelHistMstDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestRelHistMstDetSolicitudCotizacionUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestRelHistMstDetSolicitudCotizacionUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetRelHistMstDetSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetRelHistMstDetSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestRelHistMstDetSolicitudCotizacionUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestRelHistMstDetSolicitudCotizacionUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.RelHistMstDetSolicitudCotizacion{
			Id:                1,
			MaestroId:         &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:         &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioCreacionId: helpers.Ptr(1),
		}
		if err := models.UpdateRelHistMstDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.RelHistMstDetSolicitudCotizacion{
			Id:                    1,
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: nil,
		}
		if err := models.UpdateRelHistMstDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.RelHistMstDetSolicitudCotizacion{
			Id:                    1,
			MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
			DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateRelHistMstDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar RelHistMstDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
