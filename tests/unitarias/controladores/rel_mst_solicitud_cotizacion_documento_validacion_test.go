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
// RelMstSolicitudCotizacionDocumentoController (/v1/rel_mst_solicitud_cotizacion_documento), sin base de datos.

const rutaValidacionRelMstSolicitudCotizacionDocumento = "/v1/rel_mst_solicitud_cotizacion_documento"

// cuerpoValidacionRelMstSolicitudCotizacionDocumento retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionRelMstSolicitudCotizacionDocumento(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.RelMstSolicitudCotizacionDocumento{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		DocumentoId:              &models.Documento{Id: 1},
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    helpers.Ptr(1),
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestRelMstSolicitudCotizacionDocumentoGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionRelMstSolicitudCotizacionDocumento, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestRelMstSolicitudCotizacionDocumentoPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionRelMstSolicitudCotizacionDocumento, helpers.JSON(t, cuerpoValidacionRelMstSolicitudCotizacionDocumento(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestRelMstSolicitudCotizacionDocumentoDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionRelMstSolicitudCotizacionDocumento, "")
}
