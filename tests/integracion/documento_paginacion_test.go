// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de paginación del GetAll de Documento contra la base de datos.

// GetAll con limit=0 devuelve el registro creado: no hay límite de filas.
func TestDocumentoGetAllLimitCero(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	lista := helpers.ConsultarGetAll(t, rutaDocumento, "limit=0")
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("Con limit=0 debía aparecer el registro creado")
	}
}

// GetAll con limit negativo responde 400.
func TestDocumentoGetAllLimitNegativo(t *testing.T) {
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaDocumento+"?limit=-1", ""), http.StatusBadRequest)
}
