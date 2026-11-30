// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de SolicitudCotizacionNucleoBasicoController (/v1/solicitud_cotizacion_nucleo_basico), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaSolicitudCotizacionNucleoBasico = "/v1/solicitud_cotizacion_nucleo_basico"

// ejemploSolicitudCotizacionNucleoBasico retorna la entidad con todos sus campos de ejemplo.
func ejemploSolicitudCotizacionNucleoBasico() *models.SolicitudCotizacionNucleoBasico {
	return &models.SolicitudCotizacionNucleoBasico{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		NucleoBasicoId:           1,
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    1,
	}
}

func cuerpoSolicitudCotizacionNucleoBasico(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploSolicitudCotizacionNucleoBasico())
}

// TestPostSolicitudCotizacionNucleoBasicoOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostSolicitudCotizacionNucleoBasicoOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionNucleoBasico(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionNucleoBasicoOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostSolicitudCotizacionNucleoBasicoOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionNucleoBasico(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostSolicitudCotizacionNucleoBasicoOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostSolicitudCotizacionNucleoBasicoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionNucleoBasico()
	helpers.ProbarPostOpcionales(t, rutaSolicitudCotizacionNucleoBasico, cuerpoSolicitudCotizacionNucleoBasico(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetSolicitudCotizacionNucleoBasicoOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetSolicitudCotizacionNucleoBasicoOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionNucleoBasico, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetSolicitudCotizacionNucleoBasicoOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetSolicitudCotizacionNucleoBasicoOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploSolicitudCotizacionNucleoBasico()
	helpers.ProbarGetOpcionales(t, rutaSolicitudCotizacionNucleoBasico, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutSolicitudCotizacionNucleoBasicoUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutSolicitudCotizacionNucleoBasicoUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoSolicitudCotizacionNucleoBasico(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionNucleoBasico+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
