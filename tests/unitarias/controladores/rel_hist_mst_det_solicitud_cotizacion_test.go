// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de RelHistMstDetSolicitudCotizacionController (/v1/rel_hist_mst_det_solicitud_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaRelHistMstDetSolicitudCotizacion = "/v1/rel_hist_mst_det_solicitud_cotizacion"

// ejemploRelHistMstDetSolicitudCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploRelHistMstDetSolicitudCotizacion() *models.RelHistMstDetSolicitudCotizacion {
	return &models.RelHistMstDetSolicitudCotizacion{
		MaestroId:             &models.HistMstSolicitudCotizacion{Id: 1},
		DetalleId:             &models.HistDetSolicitudCotizacion{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	}
}

func cuerpoRelHistMstDetSolicitudCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploRelHistMstDetSolicitudCotizacion())
}

// TestPostRelHistMstDetSolicitudCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostRelHistMstDetSolicitudCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostRelHistMstDetSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostRelHistMstDetSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostRelHistMstDetSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostRelHistMstDetSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetSolicitudCotizacion()
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpoRelHistMstDetSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetRelHistMstDetSolicitudCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetRelHistMstDetSolicitudCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetRelHistMstDetSolicitudCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetRelHistMstDetSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetSolicitudCotizacion()
	helpers.ProbarGetOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutRelHistMstDetSolicitudCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutRelHistMstDetSolicitudCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutRelHistMstDetSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutRelHistMstDetSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutRelHistMstDetSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutRelHistMstDetSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetSolicitudCotizacion()
	helpers.ProbarPutOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpoRelHistMstDetSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
