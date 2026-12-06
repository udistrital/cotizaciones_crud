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
// DocumentoRequeridoController (/v1/documento_requerido), sin base de datos.

const rutaValidacionDocumentoRequerido = "/v1/documento_requerido"

// cuerpoValidacionDocumentoRequerido retorna un cuerpo válido para POST y PUT, con todos los campos de ejemplo.
func cuerpoValidacionDocumentoRequerido(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, &models.DocumentoRequerido{
		TipoDocumentoId:       1,
		SolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		Descripcion:           "Prueba",
		Obligatorio:           true,
		UsuarioCreacionId:     helpers.Ptr(1),
		UsuarioModificacionId: helpers.Ptr(1),
	})
}

// GetOne con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoRequeridoGetOneIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodGet, rutaValidacionDocumentoRequerido, "")
}

// PUT con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoRequeridoPutIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodPut, rutaValidacionDocumentoRequerido, helpers.JSON(t, cuerpoValidacionDocumentoRequerido(t)))
}

// DELETE con un Id de ruta no numérico responde 404 sin consultar la base.
func TestDocumentoRequeridoDeleteIdNoNumerico(t *testing.T) {
	helpers.ProbarIdNoNumerico(t, http.MethodDelete, rutaValidacionDocumentoRequerido, "")
}

// La columna tipo_documento_id es NOT NULL: POST sin TipoDocumentoId, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestDocumentoRequeridoPostSinTipoDocumentoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoDocumentoId") },
		"null":    func(c map[string]interface{}) { c["TipoDocumentoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumentoRequerido(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionDocumentoRequerido, cuerpo)
		})
	}
}

// La columna tipo_documento_id es NOT NULL: PUT sin TipoDocumentoId, con null
// responde 400 sin actualizar.
func TestDocumentoRequeridoPutSinTipoDocumentoId(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "TipoDocumentoId") },
		"null":    func(c map[string]interface{}) { c["TipoDocumentoId"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumentoRequerido(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionDocumentoRequerido, cuerpo)
		})
	}
}

// La columna descripcion es NOT NULL: POST sin Descripcion, con null o vacío
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestDocumentoRequeridoPostSinDescripcion(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "Descripcion") },
		"null":     func(c map[string]interface{}) { c["Descripcion"] = nil },
		"vacio":    func(c map[string]interface{}) { c["Descripcion"] = "" },
		"espacios": func(c map[string]interface{}) { c["Descripcion"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumentoRequerido(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionDocumentoRequerido, cuerpo)
		})
	}
}

// La columna descripcion es NOT NULL: PUT sin Descripcion, con null o vacío
// responde 400 sin actualizar.
func TestDocumentoRequeridoPutSinDescripcion(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido":  func(c map[string]interface{}) { delete(c, "Descripcion") },
		"null":     func(c map[string]interface{}) { c["Descripcion"] = nil },
		"vacio":    func(c map[string]interface{}) { c["Descripcion"] = "" },
		"espacios": func(c map[string]interface{}) { c["Descripcion"] = "   " },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumentoRequerido(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionDocumentoRequerido, cuerpo)
		})
	}
}

// La columna obligatorio es NOT NULL: POST sin Obligatorio, con null
// responde 400 sin insertar (el valor cero de Go no reemplaza al campo ausente).
func TestDocumentoRequeridoPostSinObligatorio(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "Obligatorio") },
		"null":    func(c map[string]interface{}) { c["Obligatorio"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumentoRequerido(t)
			modificar(cuerpo)
			helpers.ProbarPostRechazado(t, rutaValidacionDocumentoRequerido, cuerpo)
		})
	}
}

// La columna obligatorio es NOT NULL: PUT sin Obligatorio, con null
// responde 400 sin actualizar.
func TestDocumentoRequeridoPutSinObligatorio(t *testing.T) {
	for nombre, modificar := range map[string]func(map[string]interface{}){
		"omitido": func(c map[string]interface{}) { delete(c, "Obligatorio") },
		"null":    func(c map[string]interface{}) { c["Obligatorio"] = nil },
	} {
		t.Run(nombre, func(t *testing.T) {
			cuerpo := cuerpoValidacionDocumentoRequerido(t)
			modificar(cuerpo)
			helpers.ProbarPutRechazado(t, rutaValidacionDocumentoRequerido, cuerpo)
		})
	}
}

// Los campos obligatorios numéricos o booleanos enviados explícitamente con 0 o false
// son válidos: la validación solo rechaza el campo ausente o null.
func TestDocumentoRequeridoPostObligatoriosConCeroOFalse(t *testing.T) {
	cuerpo := cuerpoValidacionDocumentoRequerido(t)
	cuerpo["TipoDocumentoId"] = 0
	cuerpo["Obligatorio"] = false
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPost, rutaValidacionDocumentoRequerido+"/", helpers.JSON(t, cuerpo)), http.StatusCreated)
}
