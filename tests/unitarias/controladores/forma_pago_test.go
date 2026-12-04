// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de FormaPagoController (/v1/forma_pago), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaFormaPago = "/v1/forma_pago"

// ejemploFormaPago retorna la entidad con todos sus campos de ejemplo.
func ejemploFormaPago() *models.FormaPago {
	return &models.FormaPago{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		TipoFormaPagoId:          1,
		Condicion:                "Prueba",
		PorcentajePago:           1.5,
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    1,
	}
}

func cuerpoFormaPago(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploFormaPago())
}

// TestPostFormaPagoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostFormaPagoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoFormaPago(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaFormaPago, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostFormaPagoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostFormaPagoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoFormaPago(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaFormaPago, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostFormaPagoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostFormaPagoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploFormaPago()
	helpers.ProbarPostOpcionales(t, rutaFormaPago, cuerpoFormaPago(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetFormaPagoOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetFormaPagoOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaFormaPago, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetFormaPagoOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetFormaPagoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploFormaPago()
	helpers.ProbarGetOpcionales(t, rutaFormaPago, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutFormaPagoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutFormaPagoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoFormaPago(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPutOpcionales(t, rutaFormaPago, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutFormaPagoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutFormaPagoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoFormaPago(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaFormaPago, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
	})
}

// TestPutFormaPagoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutFormaPagoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploFormaPago()
	helpers.ProbarPutOpcionales(t, rutaFormaPago, cuerpoFormaPago(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}
