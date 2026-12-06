// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de la capa de controlador de la validación de entradas de
// DocumentoCotizacionController (/v1/documento_cotizacion), sin base de datos.

const rutaValidacionDocumentoCotizacion = "/v1/documento_cotizacion"

// cuerpoValidacionDocumentoCotizacion retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionDocumentoCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.DocumentoCotizacion{
		DocumentoRequeridoId:  &models.DocumentoRequerido{Id: 1},
		CotizacionId:          &models.MstCotizacion{Id: 1},
		DocumentoId:           &models.Documento{Id: 1},
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoCotizacionGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionDocumentoCotizacion, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoCotizacionPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionDocumentoCotizacion, helpers.JSON(t, cuerpoValidacionDocumentoCotizacion(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoCotizacionDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionDocumentoCotizacion, "")
}
