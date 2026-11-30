// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de SolicitudCotizacionObservacionProveedorRespuestaController (/v1/solicitud_cotizacion_observacion_proveedor_respuesta), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaSolicitudCotizacionObservacionProveedorRespuesta = "/v1/solicitud_cotizacion_observacion_proveedor_respuesta"

// ejemploSolicitudCotizacionObservacionProveedorRespuesta retorna la entidad con todos sus campos de ejemplo.
func ejemploSolicitudCotizacionObservacionProveedorRespuesta() *models.SolicitudCotizacionObservacionProveedorRespuesta {
	return &models.SolicitudCotizacionObservacionProveedorRespuesta{
		ObservacionId:         &models.SolicitudCotizacionObservacionProveedor{Id: 1},
		Texto:                 "Prueba",
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: 1,
	}
}

func cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploSolicitudCotizacionObservacionProveedorRespuesta())
}

// TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionObservacionProveedorRespuesta()
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionObservacionProveedorRespuesta()
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedorRespuesta+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
