// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de DocumentoCotizacionController (/v1/documento_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaDocumentoCotizacion = "/v1/documento_cotizacion"

// ejemploDocumentoCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploDocumentoCotizacion() *models.DocumentoCotizacion {
	return &models.DocumentoCotizacion{
		DocumentoRequeridoId:  &models.DocumentoRequerido{Id: 1},
		CotizacionId:          &models.MstCotizacion{Id: 1},
		DocumentoId:           &models.Documento{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	}
}

func cuerpoDocumentoCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploDocumentoCotizacion())
}

// TestPostDocumentoCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostDocumentoCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoDocumentoCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaDocumentoCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostDocumentoCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostDocumentoCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDocumentoCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaDocumentoCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostDocumentoCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostDocumentoCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumentoCotizacion()
	helpers.ProbarPostOpcionales(t, rutaDocumentoCotizacion, cuerpoDocumentoCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetDocumentoCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetDocumentoCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaDocumentoCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetDocumentoCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetDocumentoCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumentoCotizacion()
	helpers.ProbarGetOpcionales(t, rutaDocumentoCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutDocumentoCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutDocumentoCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoDocumentoCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaDocumentoCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutDocumentoCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutDocumentoCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoDocumentoCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaDocumentoCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutDocumentoCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutDocumentoCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploDocumentoCotizacion()
	helpers.ProbarPutOpcionales(t, rutaDocumentoCotizacion, cuerpoDocumentoCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
