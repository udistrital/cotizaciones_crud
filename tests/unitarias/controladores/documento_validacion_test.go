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
// DocumentoController (/v1/documento), sin base de datos.

const rutaValidacionDocumento = "/v1/documento"

// cuerpoValidacionDocumento retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionDocumento(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.Documento{
		TipoDocumentoId:       1,
		Nombre:                helpers.Ptr("Prueba"),
		Enlace:                "Prueba",
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionDocumento, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionDocumento, helpers.JSON(t, cuerpoValidacionDocumento(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionDocumento, "")
}

// La columna tipo_documento_id es NOT NULL: POST sin TipoDocumentoId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestDocumentoPostSinTipoDocumentoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoDocumentoId") },
		"null":    func(c map[string]interface{}) { c["TipoDocumentoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumento(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionDocumento, cuerpo)
		})
	}
}

// La columna tipo_documento_id es NOT NULL: PUT sin TipoDocumentoId, con null
// responde 400 sin actualizar.
func TestDocumentoPutSinTipoDocumentoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoDocumentoId") },
		"null":    func(c map[string]interface{}) { c["TipoDocumentoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumento(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionDocumento, cuerpo)
		})
	}
}

// La columna enlace es NOT NULL: POST sin Enlace, con null o vacío
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestDocumentoPostSinEnlace(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "Enlace") },
		"null":     func(c map[string]interface{}) { c["Enlace"] = nil },
		"vacio":    func(c map[string]interface{}) { c["Enlace"] = "" },
		"espacios": func(c map[string]interface{}) { c["Enlace"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumento(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionDocumento, cuerpo)
		})
	}
}

// La columna enlace es NOT NULL: PUT sin Enlace, con null o vacío
// responde 400 sin actualizar.
func TestDocumentoPutSinEnlace(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "Enlace") },
		"null":     func(c map[string]interface{}) { c["Enlace"] = nil },
		"vacio":    func(c map[string]interface{}) { c["Enlace"] = "" },
		"espacios": func(c map[string]interface{}) { c["Enlace"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumento(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionDocumento, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestDocumentoPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionDocumento(t)
	cuerpo["TipoDocumentoId"] = 0
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionDocumento+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
