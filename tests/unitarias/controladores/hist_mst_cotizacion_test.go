// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"
	"time"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de HistMstCotizacionController (/v1/hist_mst_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaHistMstCotizacion = "/v1/hist_mst_cotizacion"

// ejemploHistMstCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploHistMstCotizacion() *models.HistMstCotizacion {
	return &models.HistMstCotizacion{
		MstCotizacionId:       &models.MstCotizacion{Id: 1},
		FechaEnvio:            time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
		Descripcion:           helpers.Ptr("Prueba"),
		InformacionEntrega:    helpers.Ptr("Prueba"),
		Descuentos:            helpers.Ptr("Prueba"),
		Observaciones:         helpers.Ptr("Prueba"),
		FechaVencimiento:      time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC),
		SoporteCotizacion:     "3f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
		RegistroActual:        true,
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoHistMstCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploHistMstCotizacion())
}

// TestPostHistMstCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostHistMstCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacion(t)
	delete(cuerpo, "Descripcion")
	delete(cuerpo, "InformacionEntrega")
	delete(cuerpo, "Descuentos")
	delete(cuerpo, "Observaciones")
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaHistMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "Descripcion", Columna: "descripcion", Valor: nil},
		{Campo: "InformacionEntrega", Columna: "informacion_entrega", Valor: nil},
		{Campo: "Descuentos", Columna: "descuentos", Valor: nil},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostHistMstCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostHistMstCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacion(t)
	cuerpo["Descripcion"] = nil
	cuerpo["InformacionEntrega"] = nil
	cuerpo["Descuentos"] = nil
	cuerpo["Observaciones"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaHistMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "Descripcion", Columna: "descripcion", Valor: nil},
		{Campo: "InformacionEntrega", Columna: "informacion_entrega", Valor: nil},
		{Campo: "Descuentos", Columna: "descuentos", Valor: nil},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostHistMstCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostHistMstCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstCotizacion()
	helpers.ProbarPostOpcionales(t, rutaHistMstCotizacion, cuerpoHistMstCotizacion(t), []helpers.CampoOpcional{
		{Campo: "Descripcion", Columna: "descripcion", Valor: helpers.Desreferenciar(ejemplo.Descripcion)},
		{Campo: "InformacionEntrega", Columna: "informacion_entrega", Valor: helpers.Desreferenciar(ejemplo.InformacionEntrega)},
		{Campo: "Descuentos", Columna: "descuentos", Valor: helpers.Desreferenciar(ejemplo.Descuentos)},
		{Campo: "Observaciones", Columna: "observaciones", Valor: helpers.Desreferenciar(ejemplo.Observaciones)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetHistMstCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetHistMstCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaHistMstCotizacion, []helpers.CampoOpcional{
		{Campo: "Descripcion", Columna: "descripcion", Valor: nil},
		{Campo: "InformacionEntrega", Columna: "informacion_entrega", Valor: nil},
		{Campo: "Descuentos", Columna: "descuentos", Valor: nil},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetHistMstCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetHistMstCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstCotizacion()
	helpers.ProbarGetOpcionales(t, rutaHistMstCotizacion, []helpers.CampoOpcional{
		{Campo: "Descripcion", Columna: "descripcion", Valor: helpers.Desreferenciar(ejemplo.Descripcion)},
		{Campo: "InformacionEntrega", Columna: "informacion_entrega", Valor: helpers.Desreferenciar(ejemplo.InformacionEntrega)},
		{Campo: "Descuentos", Columna: "descuentos", Valor: helpers.Desreferenciar(ejemplo.Descuentos)},
		{Campo: "Observaciones", Columna: "observaciones", Valor: helpers.Desreferenciar(ejemplo.Observaciones)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutHistMstCotizacionUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutHistMstCotizacionUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacion(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaHistMstCotizacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}

// Las pruebas de PUT solo cubren los campos opcionales que el PUT actualiza.

// TestPutHistMstCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutHistMstCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacion(t)
	delete(cuerpo, "Descripcion")
	delete(cuerpo, "InformacionEntrega")
	delete(cuerpo, "Descuentos")
	delete(cuerpo, "Observaciones")
	helpers.ProbarPutOpcionales(t, rutaHistMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "Descripcion", Columna: "descripcion", Valor: nil},
		{Campo: "InformacionEntrega", Columna: "informacion_entrega", Valor: nil},
		{Campo: "Descuentos", Columna: "descuentos", Valor: nil},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil},
	})
}

// TestPutHistMstCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutHistMstCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistMstCotizacion(t)
	cuerpo["Descripcion"] = nil
	cuerpo["InformacionEntrega"] = nil
	cuerpo["Descuentos"] = nil
	cuerpo["Observaciones"] = nil
	helpers.ProbarPutOpcionales(t, rutaHistMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "Descripcion", Columna: "descripcion", Valor: nil},
		{Campo: "InformacionEntrega", Columna: "informacion_entrega", Valor: nil},
		{Campo: "Descuentos", Columna: "descuentos", Valor: nil},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil},
	})
}

// TestPutHistMstCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutHistMstCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstCotizacion()
	helpers.ProbarPutOpcionales(t, rutaHistMstCotizacion, cuerpoHistMstCotizacion(t), []helpers.CampoOpcional{
		{Campo: "Descripcion", Columna: "descripcion", Valor: helpers.Desreferenciar(ejemplo.Descripcion)},
		{Campo: "InformacionEntrega", Columna: "informacion_entrega", Valor: helpers.Desreferenciar(ejemplo.InformacionEntrega)},
		{Campo: "Descuentos", Columna: "descuentos", Valor: helpers.Desreferenciar(ejemplo.Descuentos)},
		{Campo: "Observaciones", Columna: "observaciones", Valor: helpers.Desreferenciar(ejemplo.Observaciones)},
	})
}
