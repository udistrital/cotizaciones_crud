// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddHistDetCotizacion para los campos escalares opcionales, sin base de datos.

// TestHistDetCotizacionValorUnitario verifica el valor de valor_unitario en el INSERT para
// los tres casos del campo ValorUnitario.
func TestHistDetCotizacionValorUnitario(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_unitario", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			ValorUnitario:            nil,
		}
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_unitario", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.ValorUnitario)
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_unitario", esperado)
	})
}

// TestHistDetCotizacionValorUnitarioGet verifica la lectura de valor_unitario: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistDetCotizacionValorUnitarioGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"valor_unitario": nil})
		v, err := models.GetHistDetCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "ValorUnitario", nil, helpers.Desreferenciar(v.ValorUnitario))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1.5))
		helpers.DefinirFila(map[string]interface{}{"valor_unitario": esperado})
		v, err := models.GetHistDetCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "ValorUnitario", esperado, helpers.Desreferenciar(v.ValorUnitario))
	})
}

// TestHistDetCotizacionValorUnitarioUpdate verifica el valor de valor_unitario en el UPDATE
// para los tres casos del campo ValorUnitario.
func TestHistDetCotizacionValorUnitarioUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_unitario", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			ValorUnitario:            nil,
		}
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_unitario", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.ValorUnitario)
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "valor_unitario", esperado)
	})
}

// TestHistDetCotizacionUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestHistDetCotizacionUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        nil,
		}
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestHistDetCotizacionUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistDetCotizacionUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetHistDetCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetHistDetCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestHistDetCotizacionUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestHistDetCotizacionUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        nil,
		}
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        helpers.Ptr(7),
		}
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        helpers.Ptr(9),
		}
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestHistDetCotizacionUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestHistDetCotizacionUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
		}
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    nil,
		}
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistDetCotizacion{
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddHistDetCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestHistDetCotizacionUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistDetCotizacionUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetHistDetCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetHistDetCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistDetCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestHistDetCotizacionUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestHistDetCotizacionUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
		}
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    nil,
		}
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistDetCotizacion{
			Id:                       1,
			DetCotizacionId:          1,
			MstCotizacionId:          &models.MstCotizacion{Id: 1},
			DetSolicitudCotizacionId: 1,
			ValorUnitario:            helpers.Ptr(1.5),
			Iva:                      1.5,
			FichaTecnica:             "Prueba",
			RegistroActual:           true,
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateHistDetCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistDetCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
