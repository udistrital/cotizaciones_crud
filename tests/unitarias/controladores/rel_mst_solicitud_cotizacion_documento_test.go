// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de RelMstSolicitudCotizacionDocumentoController (/v1/rel_mst_solicitud_cotizacion_documento), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaRelMstSolicitudCotizacionDocumento = "/v1/rel_mst_solicitud_cotizacion_documento"

// ejemploRelMstSolicitudCotizacionDocumento retorna la entidad con todos sus campos de ejemplo.
func ejemploRelMstSolicitudCotizacionDocumento() *models.RelMstSolicitudCotizacionDocumento {
	return &models.RelMstSolicitudCotizacionDocumento{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		DocumentoId:              &models.Documento{Id: 1},
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    helpers.Ptr(1),
	}
}

func cuerpoRelMstSolicitudCotizacionDocumento(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploRelMstSolicitudCotizacionDocumento())
}

// TestPostRelMstSolicitudCotizacionDocumentoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostRelMstSolicitudCotizacionDocumentoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRelMstSolicitudCotizacionDocumento(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaRelMstSolicitudCotizacionDocumento, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostRelMstSolicitudCotizacionDocumentoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostRelMstSolicitudCotizacionDocumentoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelMstSolicitudCotizacionDocumento(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaRelMstSolicitudCotizacionDocumento, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostRelMstSolicitudCotizacionDocumentoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostRelMstSolicitudCotizacionDocumentoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelMstSolicitudCotizacionDocumento()
	helpers.ProbarPostOpcionales(t, rutaRelMstSolicitudCotizacionDocumento, cuerpoRelMstSolicitudCotizacionDocumento(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetRelMstSolicitudCotizacionDocumentoOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetRelMstSolicitudCotizacionDocumentoOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaRelMstSolicitudCotizacionDocumento, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetRelMstSolicitudCotizacionDocumentoOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetRelMstSolicitudCotizacionDocumentoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelMstSolicitudCotizacionDocumento()
	helpers.ProbarGetOpcionales(t, rutaRelMstSolicitudCotizacionDocumento, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutRelMstSolicitudCotizacionDocumentoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutRelMstSolicitudCotizacionDocumentoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRelMstSolicitudCotizacionDocumento(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaRelMstSolicitudCotizacionDocumento, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutRelMstSolicitudCotizacionDocumentoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutRelMstSolicitudCotizacionDocumentoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelMstSolicitudCotizacionDocumento(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaRelMstSolicitudCotizacionDocumento, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutRelMstSolicitudCotizacionDocumentoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutRelMstSolicitudCotizacionDocumentoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelMstSolicitudCotizacionDocumento()
	helpers.ProbarPutOpcionales(t, rutaRelMstSolicitudCotizacionDocumento, cuerpoRelMstSolicitudCotizacionDocumento(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
