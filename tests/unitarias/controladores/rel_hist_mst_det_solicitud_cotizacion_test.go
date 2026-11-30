// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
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
		UsuarioModificacionId: 1,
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
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostRelHistMstDetSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostRelHistMstDetSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostRelHistMstDetSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostRelHistMstDetSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetSolicitudCotizacion()
	helpers.ProbarPostOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, cuerpoRelHistMstDetSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetRelHistMstDetSolicitudCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetRelHistMstDetSolicitudCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetRelHistMstDetSolicitudCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetRelHistMstDetSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelHistMstDetSolicitudCotizacion()
	helpers.ProbarGetOpcionales(t, rutaRelHistMstDetSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutRelHistMstDetSolicitudCotizacionUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutRelHistMstDetSolicitudCotizacionUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoRelHistMstDetSolicitudCotizacion(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaRelHistMstDetSolicitudCotizacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
