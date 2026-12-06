// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddSolicitudCotizacionEspecificacionTecnica para los campos escalares opcionales, sin base de datos.

// TestSolicitudCotizacionEspecificacionTecnicaUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestSolicitudCotizacionEspecificacionTecnicaUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.SolicitudCotizacionEspecificacionTecnica{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Enlace:                   "3f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
			UsuarioModificacionId:    1,
		}
		if _, err := models.AddSolicitudCotizacionEspecificacionTecnica(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionEspecificacionTecnica:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.SolicitudCotizacionEspecificacionTecnica{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Enlace:                   "3f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
			UsuarioModificacionId:    1,
			UsuarioCreacionId:        nil,
		}
		if _, err := models.AddSolicitudCotizacionEspecificacionTecnica(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionEspecificacionTecnica:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.SolicitudCotizacionEspecificacionTecnica{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Enlace:                   "3f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddSolicitudCotizacionEspecificacionTecnica(m); err != nil {
			t.Fatal("No se pudo agregar SolicitudCotizacionEspecificacionTecnica:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestSolicitudCotizacionEspecificacionTecnicaUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestSolicitudCotizacionEspecificacionTecnicaUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetSolicitudCotizacionEspecificacionTecnicaById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionEspecificacionTecnica:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetSolicitudCotizacionEspecificacionTecnicaById(1)
		if err != nil {
			t.Fatal("No se pudo consultar SolicitudCotizacionEspecificacionTecnica:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestSolicitudCotizacionEspecificacionTecnicaUsuarioCreacionIdUpdate verifica el valor de usuario_creacion_id en el UPDATE
// para los tres casos del campo UsuarioCreacionId.
func TestSolicitudCotizacionEspecificacionTecnicaUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionEspecificacionTecnica{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Enlace:                   "3f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
			UsuarioModificacionId:    1,
		}
		if err := models.UpdateSolicitudCotizacionEspecificacionTecnicaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionEspecificacionTecnica:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionEspecificacionTecnica{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Enlace:                   "3f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
			UsuarioModificacionId:    1,
			UsuarioCreacionId:        nil,
		}
		if err := models.UpdateSolicitudCotizacionEspecificacionTecnicaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionEspecificacionTecnica:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.SolicitudCotizacionEspecificacionTecnica{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Enlace:                   "3f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    1,
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if err := models.UpdateSolicitudCotizacionEspecificacionTecnicaById(m); err != nil {
			t.Fatal("No se pudo actualizar SolicitudCotizacionEspecificacionTecnica:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}
