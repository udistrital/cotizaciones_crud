// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddDocumento para los campos escalares opcionales, sin base de datos.

// TestDocumentoNombre verifica el valor de nombre en el INSERT para
// los tres casos del campo Nombre.
func TestDocumentoNombre(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:       1,
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:       1,
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
			Nombre:                nil,
		}
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Nombre)
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre", esperado)
	})
}

// TestDocumentoNombreGet verifica la lectura de nombre: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestDocumentoNombreGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"nombre": nil})
		v, err := models.GetDocumentoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Documento:", err)
		}
		helpers.VerificarValorLeido(t, "Nombre", nil, helpers.Desreferenciar(v.Nombre))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"nombre": esperado})
		v, err := models.GetDocumentoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Documento:", err)
		}
		helpers.VerificarValorLeido(t, "Nombre", esperado, helpers.Desreferenciar(v.Nombre))
	})
}

// TestDocumentoNombreUpdate verifica el valor de nombre en el UPDATE
// para los tres casos del campo Nombre.
func TestDocumentoNombreUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
			Nombre:                nil,
		}
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Nombre)
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "nombre", esperado)
	})
}

// TestDocumentoUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestDocumentoUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     nil,
		}
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestDocumentoUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestDocumentoUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetDocumentoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Documento:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetDocumentoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Documento:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestDocumentoUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestDocumentoUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioModificacionId: helpers.Ptr(1),
		}
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     nil,
		}
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(7),
		}
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioModificacionId: helpers.Ptr(1),
			UsuarioCreacionId:     helpers.Ptr(9),
		}
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestDocumentoUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestDocumentoUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:   1,
			Nombre:            helpers.Ptr("Prueba"),
			Enlace:            "Prueba",
			UsuarioCreacionId: helpers.Ptr(1),
		}
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: nil,
		}
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.Documento{
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddDocumento(m); err != nil {
			t.Fatal("No se pudo agregar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestDocumentoUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestDocumentoUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetDocumentoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Documento:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetDocumentoById(1)
		if err != nil {
			t.Fatal("No se pudo consultar Documento:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestDocumentoUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestDocumentoUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Documento{
			Id:                1,
			TipoDocumentoId:   1,
			Nombre:            helpers.Ptr("Prueba"),
			Enlace:            "Prueba",
			UsuarioCreacionId: helpers.Ptr(1),
		}
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: nil,
		}
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.Documento{
			Id:                    1,
			TipoDocumentoId:       1,
			Nombre:                helpers.Ptr("Prueba"),
			Enlace:                "Prueba",
			UsuarioCreacionId:     helpers.Ptr(1),
			UsuarioModificacionId: helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateDocumentoById(m); err != nil {
			t.Fatal("No se pudo actualizar Documento:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
