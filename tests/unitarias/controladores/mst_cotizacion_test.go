// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de MstCotizacionController (/v1/mst_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaMstCotizacion = "/v1/mst_cotizacion"

// ejemploMstCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploMstCotizacion() *models.MstCotizacion {
	return &models.MstCotizacion{
		RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
		UsuarioCreacionId:                 helpers.Ptr(1),
		UsuarioModificacionId:             helpers.Ptr(1),
	}
}

func cuerpoMstCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploMstCotizacion())
}

// TestPostMstCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostMstCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoMstCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostMstCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostMstCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoMstCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostMstCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostMstCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploMstCotizacion()
	helpers.ProbarPostOpcionales(t, rutaMstCotizacion, cuerpoMstCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetMstCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetMstCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaMstCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetMstCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetMstCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploMstCotizacion()
	helpers.ProbarGetOpcionales(t, rutaMstCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutMstCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutMstCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoMstCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutMstCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutMstCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoMstCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutMstCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutMstCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploMstCotizacion()
	helpers.ProbarPutOpcionales(t, rutaMstCotizacion, cuerpoMstCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
