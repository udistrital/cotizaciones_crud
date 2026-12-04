// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de ValidacionOrdenadorController (/v1/validacion_ordenador), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaValidacionOrdenador = "/v1/validacion_ordenador"

// ejemploValidacionOrdenador retorna la entidad con todos sus campos de ejemplo.
func ejemploValidacionOrdenador() *models.ValidacionOrdenador {
	return &models.ValidacionOrdenador{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		Observaciones:            "Prueba",
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    1,
	}
}

func cuerpoValidacionOrdenador(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploValidacionOrdenador())
}

// TestPostValidacionOrdenadorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostValidacionOrdenadorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoValidacionOrdenador(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaValidacionOrdenador, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostValidacionOrdenadorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostValidacionOrdenadorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoValidacionOrdenador(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaValidacionOrdenador, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostValidacionOrdenadorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostValidacionOrdenadorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploValidacionOrdenador()
	helpers.ProbarPostOpcionales(t, rutaValidacionOrdenador, cuerpoValidacionOrdenador(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetValidacionOrdenadorOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetValidacionOrdenadorOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaValidacionOrdenador, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetValidacionOrdenadorOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetValidacionOrdenadorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploValidacionOrdenador()
	helpers.ProbarGetOpcionales(t, rutaValidacionOrdenador, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutValidacionOrdenadorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutValidacionOrdenadorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoValidacionOrdenador(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaValidacionOrdenador, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutValidacionOrdenadorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutValidacionOrdenadorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoValidacionOrdenador(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaValidacionOrdenador, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutValidacionOrdenadorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutValidacionOrdenadorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploValidacionOrdenador()
	helpers.ProbarPutOpcionales(t, rutaValidacionOrdenador, cuerpoValidacionOrdenador(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
