// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de HistMstCotizacionEstadoHistController (/v1/hist_mst_cotizacion_estado_hist), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaHistMstCotizacionEstadoHist = "/v1/hist_mst_cotizacion_estado_hist"

// ejemploHistMstCotizacionEstadoHist retorna la entidad con todos sus campos de ejemplo.
func ejemploHistMstCotizacionEstadoHist() *models.HistMstCotizacionEstadoHist {
	return &models.HistMstCotizacionEstadoHist{
		ResponsableTerceroId:  1,
		Justificacion:         "Prueba",
		EstadoHistId:          1,
		HistMstCotizacionId:   &models.HistMstCotizacion{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	}
}

func cuerpoHistMstCotizacionEstadoHist(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploHistMstCotizacionEstadoHist())
}

// TestPostHistMstCotizacionEstadoHistOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostHistMstCotizacionEstadoHistOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacionEstadoHist(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaHistMstCotizacionEstadoHist, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostHistMstCotizacionEstadoHistOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostHistMstCotizacionEstadoHistOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacionEstadoHist(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaHistMstCotizacionEstadoHist, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostHistMstCotizacionEstadoHistOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostHistMstCotizacionEstadoHistOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstCotizacionEstadoHist()
	helpers.ProbarPostOpcionales(t, rutaHistMstCotizacionEstadoHist, cuerpoHistMstCotizacionEstadoHist(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetHistMstCotizacionEstadoHistOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetHistMstCotizacionEstadoHistOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaHistMstCotizacionEstadoHist, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetHistMstCotizacionEstadoHistOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetHistMstCotizacionEstadoHistOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstCotizacionEstadoHist()
	helpers.ProbarGetOpcionales(t, rutaHistMstCotizacionEstadoHist, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutHistMstCotizacionEstadoHistOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutHistMstCotizacionEstadoHistOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacionEstadoHist(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaHistMstCotizacionEstadoHist, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutHistMstCotizacionEstadoHistOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutHistMstCotizacionEstadoHistOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacionEstadoHist(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaHistMstCotizacionEstadoHist, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutHistMstCotizacionEstadoHistOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutHistMstCotizacionEstadoHistOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstCotizacionEstadoHist()
	helpers.ProbarPutOpcionales(t, rutaHistMstCotizacionEstadoHist, cuerpoHistMstCotizacionEstadoHist(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
