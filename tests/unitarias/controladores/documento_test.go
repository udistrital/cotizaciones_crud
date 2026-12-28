// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de DocumentoController (/v1/documento), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaDocumento = "/v1/documento"

// ejemploDocumento retorna la entidad con todos sus campos de ejemplo.
func ejemploDocumento() *models.Documento {
	return &models.Documento{
		TipoDocumentoId:       1,
		Nombre:                helpers.Ptr("Prueba"),
		Enlace:                "Prueba",
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	}
}

func cuerpoDocumento(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploDocumento())
}

// TestPostDocumentoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostDocumentoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoDocumento(t)
	delete(cuerpo, "Nombre")
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaDocumento, cuerpo, []helpers.CampoOpcional{
		{Campo: "Nombre", Columna: "nombre", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostDocumentoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostDocumentoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDocumento(t)
	cuerpo["Nombre"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaDocumento, cuerpo, []helpers.CampoOpcional{
		{Campo: "Nombre", Columna: "nombre", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostDocumentoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostDocumentoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumento()
	helpers.ProbarPostOpcionales(t, rutaDocumento, cuerpoDocumento(t), []helpers.CampoOpcional{
		{Campo: "Nombre", Columna: "nombre", Valor: helpers.Desreferenciar(ejemplo.Nombre)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetDocumentoOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetDocumentoOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaDocumento, []helpers.CampoOpcional{
		{Campo: "Nombre", Columna: "nombre", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetDocumentoOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetDocumentoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumento()
	helpers.ProbarGetOpcionales(t, rutaDocumento, []helpers.CampoOpcional{
		{Campo: "Nombre", Columna: "nombre", Valor: helpers.Desreferenciar(ejemplo.Nombre)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutDocumentoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutDocumentoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoDocumento(t)
	delete(cuerpo, "Nombre")
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaDocumento, cuerpo, []helpers.CampoOpcional{
		{Campo: "Nombre", Columna: "nombre", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutDocumentoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutDocumentoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDocumento(t)
	cuerpo["Nombre"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaDocumento, cuerpo, []helpers.CampoOpcional{
		{Campo: "Nombre", Columna: "nombre", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutDocumentoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutDocumentoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumento()
	helpers.ProbarPutOpcionales(t, rutaDocumento, cuerpoDocumento(t), []helpers.CampoOpcional{
		{Campo: "Nombre", Columna: "nombre", Valor: helpers.Desreferenciar(ejemplo.Nombre)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
