// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de HistMstSolicitudCotizacionEstadoHistController (/v1/hist_mst_solicitud_cotizacion_estado_hist), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaHistMstSolicitudCotizacionEstadoHist = "/v1/hist_mst_solicitud_cotizacion_estado_hist"

// ejemploHistMstSolicitudCotizacionEstadoHist retorna la entidad con todos sus campos de ejemplo.
func ejemploHistMstSolicitudCotizacionEstadoHist() *models.HistMstSolicitudCotizacionEstadoHist {
	return &models.HistMstSolicitudCotizacionEstadoHist{
		ResponsableTerceroId:         1,
		Justificacion:                "Prueba",
		EstadoHistId:                 1,
		HistMstSolicitudCotizacionId: &models.HistMstSolicitudCotizacion{Id: 1},
		UsuarioCreacionId:            helpers.Ptr(1),
		UsuarioModificacionId:        1,
	}
}

func cuerpoHistMstSolicitudCotizacionEstadoHist(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploHistMstSolicitudCotizacionEstadoHist())
}

// TestPostHistMstSolicitudCotizacionEstadoHistOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostHistMstSolicitudCotizacionEstadoHistOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistMstSolicitudCotizacionEstadoHist(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaHistMstSolicitudCotizacionEstadoHist, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostHistMstSolicitudCotizacionEstadoHistOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostHistMstSolicitudCotizacionEstadoHistOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistMstSolicitudCotizacionEstadoHist(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaHistMstSolicitudCotizacionEstadoHist, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostHistMstSolicitudCotizacionEstadoHistOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostHistMstSolicitudCotizacionEstadoHistOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstSolicitudCotizacionEstadoHist()
	helpers.ProbarPostOpcionales(t, rutaHistMstSolicitudCotizacionEstadoHist, cuerpoHistMstSolicitudCotizacionEstadoHist(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetHistMstSolicitudCotizacionEstadoHistOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetHistMstSolicitudCotizacionEstadoHistOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaHistMstSolicitudCotizacionEstadoHist, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetHistMstSolicitudCotizacionEstadoHistOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetHistMstSolicitudCotizacionEstadoHistOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstSolicitudCotizacionEstadoHist()
	helpers.ProbarGetOpcionales(t, rutaHistMstSolicitudCotizacionEstadoHist, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutHistMstSolicitudCotizacionEstadoHistUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutHistMstSolicitudCotizacionEstadoHistUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoHistMstSolicitudCotizacionEstadoHist(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaHistMstSolicitudCotizacionEstadoHist+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
