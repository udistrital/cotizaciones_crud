// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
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
		UsuarioModificacionId: 1,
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
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostRelHistMstDetCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostRelHistMstDetCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostRelHistMstDetCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostRelHistMstDetCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetCotizacion()
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetCotizacion, cuerpoRelHistMstDetCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetRelHistMstDetCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetRelHistMstDetCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaRelHistMstDetCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetRelHistMstDetCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetRelHistMstDetCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetCotizacion()
	helpers.ProbarGetOpcionales(t, rutaRelHistMstDetCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutRelHistMstDetCotizacionUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutRelHistMstDetCotizacionUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetCotizacion(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaRelHistMstDetCotizacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
