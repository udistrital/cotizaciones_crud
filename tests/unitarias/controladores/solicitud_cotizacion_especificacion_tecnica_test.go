// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de SolicitudCotizacionEspecificacionTecnicaController (/v1/solicitud_cotizacion_especificacion_tecnica), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaSolicitudCotizacionEspecificacionTecnica = "/v1/solicitud_cotizacion_especificacion_tecnica"

// ejemploSolicitudCotizacionEspecificacionTecnica retorna la entidad con todos sus campos de ejemplo.
func ejemploSolicitudCotizacionEspecificacionTecnica() *models.SolicitudCotizacionEspecificacionTecnica {
	return &models.SolicitudCotizacionEspecificacionTecnica{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		Enlace:                   "3f2b6c1e-8a4d-4f5e-9b7a-1c2d3e4f5a6b",
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    1,
	}
}

func cuerpoSolicitudCotizacionEspecificacionTecnica(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploSolicitudCotizacionEspecificacionTecnica())
}

// TestPostSolicitudCotizacionEspecificacionTecnicaOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostSolicitudCotizacionEspecificacionTecnicaOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionEspecificacionTecnica(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionEspecificacionTecnica, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionEspecificacionTecnicaOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostSolicitudCotizacionEspecificacionTecnicaOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionEspecificacionTecnica(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionEspecificacionTecnica, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionEspecificacionTecnicaOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostSolicitudCotizacionEspecificacionTecnicaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionEspecificacionTecnica()
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionEspecificacionTecnica, cuerpoSolicitudCotizacionEspecificacionTecnica(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetSolicitudCotizacionEspecificacionTecnicaOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetSolicitudCotizacionEspecificacionTecnicaOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionEspecificacionTecnica, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetSolicitudCotizacionEspecificacionTecnicaOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetSolicitudCotizacionEspecificacionTecnicaOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionEspecificacionTecnica()
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionEspecificacionTecnica, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutSolicitudCotizacionEspecificacionTecnicaUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutSolicitudCotizacionEspecificacionTecnicaUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionEspecificacionTecnica(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionEspecificacionTecnica+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
