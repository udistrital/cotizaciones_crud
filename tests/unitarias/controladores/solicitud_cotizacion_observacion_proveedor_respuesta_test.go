// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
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
		RespuestaAId:          &models.SolicitudCotizacionObservacionProveedorRespuesta{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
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
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionObservacionProveedorRespuesta()
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionObservacionProveedorRespuesta()
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutSolicitudCotizacionObservacionProveedorRespuestaOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutSolicitudCotizacionObservacionProveedorRespuestaOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutSolicitudCotizacionObservacionProveedorRespuestaOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutSolicitudCotizacionObservacionProveedorRespuestaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionObservacionProveedorRespuesta()
	helpers.ProbarPutOpcionales(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, cuerpoSolicitudCotizacionObservacionProveedorRespuesta(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
