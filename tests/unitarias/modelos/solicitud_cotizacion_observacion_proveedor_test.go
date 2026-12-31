// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"
	"time"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddSolicitudCotizacionObservacionProveedor para los campos escalares opcionales, sin base de datos.

// TestSolicitudCotizacionObservacionProveedorTexto verifica el valor de texto en el INSERT para
// los tres casos del campo Texto.
func TestSolicitudCotizacionObservacionProveedorTexto(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "texto", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
			Texto:                             nil,
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "texto", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Texto)
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "texto", esperado)
	})
}

// TestSolicitudCotizacionObservacionProveedorTextoGet verifica la lectura de texto: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestSolicitudCotizacionObservacionProveedorTextoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"texto": nil})
		v, err := models.GetSolicitudCotizacionObservacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "Texto", nil, helpers.Desreferenciar(v.Texto))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"texto": esperado})
		v, err := models.GetSolicitudCotizacionObservacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "Texto", esperado, helpers.Desreferenciar(v.Texto))
	})
}

// TestSolicitudCotizacionObservacionProveedorTextoUpdate verifica el valor de texto en el UPDATE
// para los tres casos del campo Texto.
func TestSolicitudCotizacionObservacionProveedorTextoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "texto", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
			Texto:                             nil,
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "texto", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Texto)
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "texto", esperado)
	})
}

// TestSolicitudCotizacionObservacionProveedorFechaVistoSolicitante verifica el valor de fecha_visto_solicitante en el INSERT para
// los tres casos del campo FechaVistoSolicitante.
func TestSolicitudCotizacionObservacionProveedorFechaVistoSolicitante(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_visto_solicitante", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
			FechaVistoSolicitante:             nil,
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_visto_solicitante", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.FechaVistoSolicitante)
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_visto_solicitante", esperado)
	})
}

// TestSolicitudCotizacionObservacionProveedorFechaVistoSolicitanteGet verifica la lectura de fecha_visto_solicitante: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestSolicitudCotizacionObservacionProveedorFechaVistoSolicitanteGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"fecha_visto_solicitante": nil})
		v, err := models.GetSolicitudCotizacionObservacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "FechaVistoSolicitante", nil, helpers.Desreferenciar(v.FechaVistoSolicitante))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)))
		helpers.DefinirFila(map[string]interface{}{"fecha_visto_solicitante": esperado})
		v, err := models.GetSolicitudCotizacionObservacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "FechaVistoSolicitante", esperado, helpers.Desreferenciar(v.FechaVistoSolicitante))
	})
}

// TestSolicitudCotizacionObservacionProveedorFechaVistoSolicitanteUpdate verifica el valor de fecha_visto_solicitante en el UPDATE
// para los tres casos del campo FechaVistoSolicitante.
func TestSolicitudCotizacionObservacionProveedorFechaVistoSolicitanteUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_visto_solicitante", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
			FechaVistoSolicitante:             nil,
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_visto_solicitante", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.FechaVistoSolicitante)
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_visto_solicitante", esperado)
	})
}

// TestSolicitudCotizacionObservacionProveedorUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestSolicitudCotizacionObservacionProveedorUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioModificacionId:             helpers.Ptr(1),
			UsuarioCreacionId:                 nil,
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestSolicitudCotizacionObservacionProveedorUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestSolicitudCotizacionObservacionProveedorUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetSolicitudCotizacionObservacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetSolicitudCotizacionObservacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestSolicitudCotizacionObservacionProveedorUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestSolicitudCotizacionObservacionProveedorUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioModificacionId:             helpers.Ptr(1),
			UsuarioCreacionId:                 nil,
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioModificacionId:             helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(7),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioModificacionId:             helpers.Ptr(1),
			UsuarioCreacionId:                 helpers.Ptr(9),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestSolicitudCotizacionObservacionProveedorUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestSolicitudCotizacionObservacionProveedorUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             nil,
		}
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.SolicitudCotizacionObservacionProveedor{
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddSolicitudCotizacionObservacionProveedor(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestSolicitudCotizacionObservacionProveedorUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestSolicitudCotizacionObservacionProveedorUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetSolicitudCotizacionObservacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetSolicitudCotizacionObservacionProveedorById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestSolicitudCotizacionObservacionProveedorUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestSolicitudCotizacionObservacionProveedorUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             nil,
		}
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionObservacionProveedor{
			Id:                                1,
			Texto:                             helpers.Ptr("Prueba"),
			RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
			HistMstSolicitudCotizacionId:      &models.HistMstSolicitudCotizacion{Id: 1},
			VistoSolicitante:                  true,
			FechaVistoSolicitante:             helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			UsuarioCreacionId:                 helpers.Ptr(1),
			UsuarioModificacionId:             helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateSolicitudCotizacionObservacionProveedorById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionObservacionProveedor:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
