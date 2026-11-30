// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de HistDetCotizacionController (/v1/hist_det_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaHistDetCotizacion = "/v1/hist_det_cotizacion"

// ejemploHistDetCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploHistDetCotizacion() *models.HistDetCotizacion {
	return &models.HistDetCotizacion{
		DetCotizacionId:          1,
		MstCotizacionId:          &models.MstCotizacion{Id: 1},
		DetSolicitudCotizacionId: 1,
		ValorUnitario:            helpers.Ptr(1.5),
		Iva:                      1.5,
		FichaTecnica:             "Prueba",
		RegistroActual:           true,
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    1,
	}
}

func cuerpoHistDetCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploHistDetCotizacion())
}

// TestPostHistDetCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostHistDetCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistDetCotizacion(t)
	delete(cuerpo, "ValorUnitario")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaHistDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "ValorUnitario", Columna: "valor_unitario", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostHistDetCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostHistDetCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistDetCotizacion(t)
	cuerpo["ValorUnitario"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaHistDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "ValorUnitario", Columna: "valor_unitario", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostHistDetCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostHistDetCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistDetCotizacion()
	helpers.ProbarPostOpcionales(t, rutaHistDetCotizacion, cuerpoHistDetCotizacion(t), []helpers.CampoOpcional{
		{Campo: "ValorUnitario", Columna: "valor_unitario", Valor: helpers.Desreferenciar(ejemplo.ValorUnitario)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetHistDetCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetHistDetCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaHistDetCotizacion, []helpers.CampoOpcional{
		{Campo: "ValorUnitario", Columna: "valor_unitario", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetHistDetCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetHistDetCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistDetCotizacion()
	helpers.ProbarGetOpcionales(t, rutaHistDetCotizacion, []helpers.CampoOpcional{
		{Campo: "ValorUnitario", Columna: "valor_unitario", Valor: helpers.Desreferenciar(ejemplo.ValorUnitario)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutHistDetCotizacionUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutHistDetCotizacionUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoHistDetCotizacion(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaHistDetCotizacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}

// Las pruebas de PUT solo cubren los campos opcionales que el PUT actualiza.

// TestPutHistDetCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutHistDetCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistDetCotizacion(t)
	delete(cuerpo, "ValorUnitario")
	helpers.ProbarPutOpcionales(t, rutaHistDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "ValorUnitario", Columna: "valor_unitario", Valor: nil},
	})
}

// TestPutHistDetCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutHistDetCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistDetCotizacion(t)
	cuerpo["ValorUnitario"] = nil
	helpers.ProbarPutOpcionales(t, rutaHistDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "ValorUnitario", Columna: "valor_unitario", Valor: nil},
	})
}

// TestPutHistDetCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutHistDetCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistDetCotizacion()
	helpers.ProbarPutOpcionales(t, rutaHistDetCotizacion, cuerpoHistDetCotizacion(t), []helpers.CampoOpcional{
		{Campo: "ValorUnitario", Columna: "valor_unitario", Valor: helpers.Desreferenciar(ejemplo.ValorUnitario)},
	})
}
