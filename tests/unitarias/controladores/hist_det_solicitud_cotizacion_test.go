// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de HistDetSolicitudCotizacionController (/v1/hist_det_solicitud_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaHistDetSolicitudCotizacion = "/v1/hist_det_solicitud_cotizacion"

// ejemploHistDetSolicitudCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploHistDetSolicitudCotizacion() *models.HistDetSolicitudCotizacion {
	return &models.HistDetSolicitudCotizacion{
		DetSolicitudCotizacionId: 1,
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		Nombre:                   "Prueba",
		Descripcion:              "Prueba",
		TipoBienServicioId:       1,
		UnidadMedidaId:           1,
		Cantidad:                 1.5,
		RegistroActual:           true,
		TipoRegistro:             "Prueba",
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    helpers.Ptr(1),
	}
}

func cuerpoHistDetSolicitudCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploHistDetSolicitudCotizacion())
}

// TestPostHistDetSolicitudCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostHistDetSolicitudCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistDetSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaHistDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostHistDetSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostHistDetSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistDetSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaHistDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostHistDetSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostHistDetSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistDetSolicitudCotizacion()
	helpers.ProbarPostOpcionales(t, rutaHistDetSolicitudCotizacion, cuerpoHistDetSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetHistDetSolicitudCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetHistDetSolicitudCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaHistDetSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetHistDetSolicitudCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetHistDetSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistDetSolicitudCotizacion()
	helpers.ProbarGetOpcionales(t, rutaHistDetSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutHistDetSolicitudCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutHistDetSolicitudCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistDetSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaHistDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutHistDetSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutHistDetSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistDetSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaHistDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutHistDetSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutHistDetSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistDetSolicitudCotizacion()
	helpers.ProbarPutOpcionales(t, rutaHistDetSolicitudCotizacion, cuerpoHistDetSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
