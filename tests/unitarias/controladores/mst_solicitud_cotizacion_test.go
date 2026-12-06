// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de MstSolicitudCotizacionController (/v1/mst_solicitud_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaMstSolicitudCotizacion = "/v1/mst_solicitud_cotizacion"

// ejemploMstSolicitudCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploMstSolicitudCotizacion() *models.MstSolicitudCotizacion {
	return &models.MstSolicitudCotizacion{
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	}
}

func cuerpoMstSolicitudCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploMstSolicitudCotizacion())
}

// TestPostMstSolicitudCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostMstSolicitudCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoMstSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaMstSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostMstSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostMstSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoMstSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaMstSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostMstSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostMstSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploMstSolicitudCotizacion()
	helpers.ProbarPostOpcionales(t, rutaMstSolicitudCotizacion, cuerpoMstSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetMstSolicitudCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetMstSolicitudCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaMstSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetMstSolicitudCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetMstSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploMstSolicitudCotizacion()
	helpers.ProbarGetOpcionales(t, rutaMstSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutMstSolicitudCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutMstSolicitudCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoMstSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaMstSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutMstSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutMstSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoMstSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaMstSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutMstSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutMstSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploMstSolicitudCotizacion()
	helpers.ProbarPutOpcionales(t, rutaMstSolicitudCotizacion, cuerpoMstSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
