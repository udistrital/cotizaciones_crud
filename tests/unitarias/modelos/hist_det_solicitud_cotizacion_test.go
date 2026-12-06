// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddHistDetSolicitudCotizacion para los campos escalares opcionales, sin base de datos.

// TestHistDetSolicitudCotizacionUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestHistDetSolicitudCotizacionUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistDetSolicitudCotizacion{
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistDetSolicitudCotizacion{
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        nil,
		}
		if _, err := models.AddHistDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistDetSolicitudCotizacion{
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddHistDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestHistDetSolicitudCotizacionUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistDetSolicitudCotizacionUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetHistDetSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetHistDetSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestHistDetSolicitudCotizacionUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestHistDetSolicitudCotizacionUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistDetSolicitudCotizacion{
			Id:                       1,
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistDetSolicitudCotizacion{
			Id:                       1,
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        nil,
		}
		if err := models.UpdateHistDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistDetSolicitudCotizacion{
			Id:                       1,
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        helpers.Ptr(7),
		}
		if err := models.UpdateHistDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.HistDetSolicitudCotizacion{
			Id:                       1,
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        helpers.Ptr(9),
		}
		if err := models.UpdateHistDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestHistDetSolicitudCotizacionUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestHistDetSolicitudCotizacionUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistDetSolicitudCotizacion{
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioCreacionId:        helpers.Ptr(1),
		}
		if _, err := models.AddHistDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistDetSolicitudCotizacion{
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    nil,
		}
		if _, err := models.AddHistDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistDetSolicitudCotizacion{
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddHistDetSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestHistDetSolicitudCotizacionUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistDetSolicitudCotizacionUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetHistDetSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetHistDetSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestHistDetSolicitudCotizacionUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestHistDetSolicitudCotizacionUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetSolicitudCotizacion{
			Id:                       1,
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioCreacionId:        helpers.Ptr(1),
		}
		if err := models.UpdateHistDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetSolicitudCotizacion{
			Id:                       1,
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    nil,
		}
		if err := models.UpdateHistDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetSolicitudCotizacion{
			Id:                       1,
			DetSolicitudCotizacionId: 1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Nombre:                   "Prueba",
			Descripcion:              "Prueba",
			TipoBienServicioId:       1,
			UnidadMedidaId:           1,
			Cantidad:                 1.5,
			RegistroActual:           true,
			TipoRegistro:             "Prueba",
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateHistDetSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
