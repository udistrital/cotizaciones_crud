// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddHistMstCotizacionEstadoHist para los campos escalares opcionales, sin base de datos.

// TestHistMstCotizacionEstadoHistUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestHistMstCotizacionEstadoHistUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstCotizacionEstadoHist{
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if _, err := models.AddHistMstCotizacionEstadoHist(m); err != nil {
			t.Fatal("No se pudo agregar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstCotizacionEstadoHist{
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddHistMstCotizacionEstadoHist(m); err != nil {
			t.Fatal("No se pudo agregar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstCotizacionEstadoHist{
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddHistMstCotizacionEstadoHist(m); err != nil {
			t.Fatal("No se pudo agregar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestHistMstCotizacionEstadoHistUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstCotizacionEstadoHistUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetHistMstCotizacionEstadoHistById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetHistMstCotizacionEstadoHistById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestHistMstCotizacionEstadoHistUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestHistMstCotizacionEstadoHistUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistMstCotizacionEstadoHist{
			Id:                    1,
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if err := models.UpdateHistMstCotizacionEstadoHistById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistMstCotizacionEstadoHist{
			Id:                    1,
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdateHistMstCotizacionEstadoHistById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistMstCotizacionEstadoHist{
			Id:                    1,
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdateHistMstCotizacionEstadoHistById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.HistMstCotizacionEstadoHist{
			Id:                    1,
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdateHistMstCotizacionEstadoHistById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestHistMstCotizacionEstadoHistUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestHistMstCotizacionEstadoHistUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstCotizacionEstadoHist{
			ResponsableTerceroId: 1,
			Justificacion:        "Prueba",
			EstadoHistId:         1,
			HistMstCotizacionId:  &models.HistMstCotizacion{Id: 1},
			UsuarioCreacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstCotizacionEstadoHist(m); err != nil {
			t.Fatal("No se pudo agregar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstCotizacionEstadoHist{
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: nil,
		}
		if _, err := models.AddHistMstCotizacionEstadoHist(m); err != nil {
			t.Fatal("No se pudo agregar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstCotizacionEstadoHist{
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddHistMstCotizacionEstadoHist(m); err != nil {
			t.Fatal("No se pudo agregar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestHistMstCotizacionEstadoHistUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstCotizacionEstadoHistUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetHistMstCotizacionEstadoHistById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetHistMstCotizacionEstadoHistById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestHistMstCotizacionEstadoHistUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestHistMstCotizacionEstadoHistUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstCotizacionEstadoHist{
			Id:                   1,
			ResponsableTerceroId: 1,
			Justificacion:        "Prueba",
			EstadoHistId:         1,
			HistMstCotizacionId:  &models.HistMstCotizacion{Id: 1},
			UsuarioCreacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstCotizacionEstadoHistById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstCotizacionEstadoHist{
			Id:                    1,
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: nil,
		}
		if err := models.UpdateHistMstCotizacionEstadoHistById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstCotizacionEstadoHist{
			Id:                    1,
			ResponsableTerceroId:  1,
			Justificacion:         "Prueba",
			EstadoHistId:          1,
			HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateHistMstCotizacionEstadoHistById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstCotizacionEstadoHist:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
