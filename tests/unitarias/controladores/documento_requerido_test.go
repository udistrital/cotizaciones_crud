// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de DocumentoRequeridoController (/v1/documento_requerido), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaDocumentoRequerido = "/v1/documento_requerido"

// ejemploDocumentoRequerido retorna la entidad con todos sus campos de ejemplo.
func ejemploDocumentoRequerido() *models.DocumentoRequerido {
	return &models.DocumentoRequerido{
		TipoDocumentoId:       1,
		SolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		Descripcion:           "Prueba",
		Obligatorio:           true,
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	}
}

func cuerpoDocumentoRequerido(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploDocumentoRequerido())
}

// TestPostDocumentoRequeridoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostDocumentoRequeridoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoDocumentoRequerido(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaDocumentoRequerido, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostDocumentoRequeridoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostDocumentoRequeridoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDocumentoRequerido(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaDocumentoRequerido, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostDocumentoRequeridoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostDocumentoRequeridoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumentoRequerido()
	helpers.ProbarPostOpcionales(t, rutaDocumentoRequerido, cuerpoDocumentoRequerido(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetDocumentoRequeridoOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetDocumentoRequeridoOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaDocumentoRequerido, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetDocumentoRequeridoOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetDocumentoRequeridoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumentoRequerido()
	helpers.ProbarGetOpcionales(t, rutaDocumentoRequerido, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutDocumentoRequeridoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutDocumentoRequeridoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoDocumentoRequerido(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaDocumentoRequerido, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutDocumentoRequeridoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutDocumentoRequeridoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDocumentoRequerido(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaDocumentoRequerido, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutDocumentoRequeridoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutDocumentoRequeridoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumentoRequerido()
	helpers.ProbarPutOpcionales(t, rutaDocumentoRequerido, cuerpoDocumentoRequerido(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
