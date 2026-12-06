// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de RelHistMstDetCotizacionController (/v1/rel_hist_mst_det_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaRelHistMstDetCotizacion = "/v1/rel_hist_mst_det_cotizacion"

// ejemploRelHistMstDetCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploRelHistMstDetCotizacion() *models.RelHistMstDetCotizacion {
	return &models.RelHistMstDetCotizacion{
		MaestroId:             &models.HistMstCotizacion{Id: 1},
		DetalleId:             &models.HistDetCotizacion{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	}
}

func cuerpoRelHistMstDetCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploRelHistMstDetCotizacion())
}

// TestPostRelHistMstDetCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostRelHistMstDetCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostRelHistMstDetCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostRelHistMstDetCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostRelHistMstDetCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostRelHistMstDetCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetCotizacion()
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetCotizacion, cuerpoRelHistMstDetCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetRelHistMstDetCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetRelHistMstDetCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaRelHistMstDetCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetRelHistMstDetCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetRelHistMstDetCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetCotizacion()
	helpers.ProbarGetOpcionales(t, rutaRelHistMstDetCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutRelHistMstDetCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutRelHistMstDetCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaRelHistMstDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutRelHistMstDetCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutRelHistMstDetCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaRelHistMstDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutRelHistMstDetCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutRelHistMstDetCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetCotizacion()
	helpers.ProbarPutOpcionales(t, rutaRelHistMstDetCotizacion, cuerpoRelHistMstDetCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
