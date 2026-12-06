// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de SolicitudCotizacionNucleoBasicoController (/v1/solicitud_cotizacion_nucleo_basico), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaSolicitudCotizacionNucleoBasico = "/v1/solicitud_cotizacion_nucleo_basico"

// ejemploSolicitudCotizacionNucleoBasico retorna la entidad con todos sus campos de ejemplo.
func ejemploSolicitudCotizacionNucleoBasico() *models.SolicitudCotizacionNucleoBasico {
	return &models.SolicitudCotizacionNucleoBasico{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		NucleoBasicoId:           1,
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    helpers.Ptr(1),
	}
}

func cuerpoSolicitudCotizacionNucleoBasico(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploSolicitudCotizacionNucleoBasico())
}

// TestPostSolicitudCotizacionNucleoBasicoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostSolicitudCotizacionNucleoBasicoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionNucleoBasico(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionNucleoBasicoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostSolicitudCotizacionNucleoBasicoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionNucleoBasico(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionNucleoBasicoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostSolicitudCotizacionNucleoBasicoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionNucleoBasico()
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpoSolicitudCotizacionNucleoBasico(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetSolicitudCotizacionNucleoBasicoOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetSolicitudCotizacionNucleoBasicoOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionNucleoBasico, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetSolicitudCotizacionNucleoBasicoOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetSolicitudCotizacionNucleoBasicoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionNucleoBasico()
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionNucleoBasico, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutSolicitudCotizacionNucleoBasicoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutSolicitudCotizacionNucleoBasicoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionNucleoBasico(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutSolicitudCotizacionNucleoBasicoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutSolicitudCotizacionNucleoBasicoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionNucleoBasico(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutSolicitudCotizacionNucleoBasicoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutSolicitudCotizacionNucleoBasicoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionNucleoBasico()
	helpers.ProbarPutOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpoSolicitudCotizacionNucleoBasico(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
