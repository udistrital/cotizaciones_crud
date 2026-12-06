// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddSolicitudCotizacionObservacionProveedorRespuesta para los campos escalares opcionales, sin base de datos.

// TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedorRespuesta(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedorRespuesta(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddSolicitudCotizacionObservacionProveedorRespuesta(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetSolicitudCotizacionObservacionProveedorRespuestaById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetSolicitudCotizacionObservacionProveedorRespuestaById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			Id:                    1,
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorRespuestaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			Id:                    1,
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorRespuestaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			Id:                    1,
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorRespuestaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			Id:                    1,
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorRespuestaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			ObservacionId:     &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:             "Prueba",
			RespuestaAId:      &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioCreacionId: helpers.Ptr(1),
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedorRespuesta(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: nil,
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedorRespuesta(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddSolicitudCotizacionObservacionProveedorRespuesta(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetSolicitudCotizacionObservacionProveedorRespuestaById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetSolicitudCotizacionObservacionProveedorRespuestaById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			Id:                1,
			ObservacionId:     &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:             "Prueba",
			RespuestaAId:      &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioCreacionId: helpers.Ptr(1),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorRespuestaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			Id:                    1,
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: nil,
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorRespuestaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedorRespuesta{
			Id:                    1,
			ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
			Texto:                 "Prueba",
			RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateSolicitudCotizacionObservacionProveedorRespuestaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedorRespuesta:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
