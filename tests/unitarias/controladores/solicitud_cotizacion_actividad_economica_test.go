// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de SolicitudCotizacionActividadEconomicaController (/v1/solicitud_cotizacion_actividad_economica), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaSolicitudCotizacionActividadEconomica = "/v1/solicitud_cotizacion_actividad_economica"

// ejemploSolicitudCotizacionActividadEconomica retorna la entidad con todos sus campos de ejemplo.
func ejemploSolicitudCotizacionActividadEconomica() *models.SolicitudCotizacionActividadEconomica {
	return &models.SolicitudCotizacionActividadEconomica{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		ActividadEconomicaId:     1,
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    1,
	}
}

func cuerpoSolicitudCotizacionActividadEconomica(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploSolicitudCotizacionActividadEconomica())
}

// TestPostSolicitudCotizacionActividadEconomicaOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostSolicitudCotizacionActividadEconomicaOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionActividadEconomica(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionActividadEconomica, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionActividadEconomicaOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostSolicitudCotizacionActividadEconomicaOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionActividadEconomica(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionActividadEconomica, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionActividadEconomicaOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostSolicitudCotizacionActividadEconomicaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionActividadEconomica()
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionActividadEconomica, cuerpoSolicitudCotizacionActividadEconomica(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetSolicitudCotizacionActividadEconomicaOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetSolicitudCotizacionActividadEconomicaOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionActividadEconomica, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetSolicitudCotizacionActividadEconomicaOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetSolicitudCotizacionActividadEconomicaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionActividadEconomica()
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionActividadEconomica, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutSolicitudCotizacionActividadEconomicaUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutSolicitudCotizacionActividadEconomicaUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionActividadEconomica(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionActividadEconomica+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
