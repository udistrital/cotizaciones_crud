// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de MstCotizacionController (/v1/mst_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaMstCotizacion = "/v1/mst_cotizacion"

// ejemploMstCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploMstCotizacion() *models.MstCotizacion {
	return &models.MstCotizacion{
		RelSolicitudCotizacionProveedorId: &models.RelSolicitudCotizacionProveedor{Id: 1},
		UsuarioCreacionId:                 helpers.Ptr(1),
		UsuarioModificacionId:             1,
	}
}

func cuerpoMstCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploMstCotizacion())
}

// TestPostMstCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostMstCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoMstCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	helpers.ProbarPostOpcionales(t, rutaMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostMstCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostMstCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoMstCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaMstCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestPostMstCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostMstCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploMstCotizacion()
	helpers.ProbarPostOpcionales(t, rutaMstCotizacion, cuerpoMstCotizacion(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestGetMstCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetMstCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaMstCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
	})
}

// TestGetMstCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetMstCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploMstCotizacion()
	helpers.ProbarGetOpcionales(t, rutaMstCotizacion, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
	})
}

// TestPutMstCotizacionUsuarioCreacionIdInmutable acepta un valor enviado por el
// cliente, pero conserva el valor previamente almacenado.
func TestPutMstCotizacionUsuarioCreacionIdInmutable(t *testing.T) {
	cuerpo := cuerpoMstCotizacion(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 2
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 1})
	respuesta := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaMstCotizacion+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 1)
	helpers.VerificarIgual(t, "La respuesta conserva UsuarioCreacionId", respuesta.Dato(t)["UsuarioCreacionId"], float64(1))
}
