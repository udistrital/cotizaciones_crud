// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas del controlador DocumentoCotizacionController (/v1/documento_cotizacion).

const (
	rutaDocumentoCotizacion  = "/v1/documento_cotizacion"
	tablaDocumentoCotizacion = "documento_cotizacion"
)

// cuerpoPostDocumentoCotizacion retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostDocumentoCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoDocumentoCotizacion(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestDocumentoCotizacionPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpoPostDocumentoCotizacion(t))
	id2 := helpers.CrearPorPost(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpoPostDocumentoCotizacion(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaDocumentoCotizacion, id)

	// La llave foránea DocumentoRequeridoId es obligatoria
	sinDocumentoRequeridoId := cuerpoPostDocumentoCotizacion(t)
	sinDocumentoRequeridoId["DocumentoRequeridoId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaDocumentoCotizacion+"/", helpers.JSON(t, sinDocumentoRequeridoId)), http.StatusBadRequest)

	// La llave foránea CotizacionId es obligatoria
	sinCotizacionId := cuerpoPostDocumentoCotizacion(t)
	sinCotizacionId["CotizacionId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaDocumentoCotizacion+"/", helpers.JSON(t, sinCotizacionId)), http.StatusBadRequest)

	// La llave foránea DocumentoId es obligatoria
	sinDocumentoId := cuerpoPostDocumentoCotizacion(t)
	sinDocumentoId["DocumentoId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaDocumentoCotizacion+"/", helpers.JSON(t, sinDocumentoId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaDocumentoCotizacion)
	t.Log("TestDocumentoCotizacionPost Finalizado Correctamente (OK)")
}

func TestDocumentoCotizacionGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumentoCotizacion(t)
	dato := helpers.ProbarGetOne(t, rutaDocumentoCotizacion, creado.Id)

	// La llave foránea DocumentoRequeridoId viene expandida
	if relacionado, err := models.GetDocumentoRequeridoById(creado.DocumentoRequeridoId.Id); err != nil {
		t.Fatal("No se pudo consultar DocumentoRequerido:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "DocumentoRequeridoId", relacionado)
	}

	// La llave foránea CotizacionId viene expandida
	if relacionado, err := models.GetMstCotizacionById(creado.CotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "CotizacionId", relacionado)
	}

	// La llave foránea DocumentoId viene expandida
	if relacionado, err := models.GetDocumentoById(creado.DocumentoId.Id); err != nil {
		t.Fatal("No se pudo consultar Documento:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "DocumentoId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaDocumentoCotizacion)
	t.Log("TestDocumentoCotizacionGetOne Finalizado Correctamente (OK)")
}

func TestDocumentoCotizacionGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumentoCotizacion(t)
	dato := helpers.ProbarGetAll(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, creado.Id)

	// La llave foránea DocumentoRequeridoId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetDocumentoRequeridoById(creado.DocumentoRequeridoId.Id); err != nil {
		t.Fatal("No se pudo consultar DocumentoRequerido:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "DocumentoRequeridoId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaDocumentoCotizacion, fmt.Sprintf("query=DocumentoRequeridoId.Id:%d", creado.DocumentoRequeridoId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por DocumentoRequeridoId.Id y se obtuvo", l)
	}

	// La llave foránea CotizacionId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetMstCotizacionById(creado.CotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "CotizacionId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaDocumentoCotizacion, fmt.Sprintf("query=CotizacionId.Id:%d", creado.CotizacionId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por CotizacionId.Id y se obtuvo", l)
	}

	// La llave foránea DocumentoId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetDocumentoById(creado.DocumentoId.Id); err != nil {
		t.Fatal("No se pudo consultar Documento:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "DocumentoId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaDocumentoCotizacion, fmt.Sprintf("query=DocumentoId.Id:%d", creado.DocumentoId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por DocumentoId.Id y se obtuvo", l)
	}
	t.Log("TestDocumentoCotizacionGetAll Finalizado Correctamente (OK)")
}

func TestDocumentoCotizacionPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumentoCotizacion(t)
	helpers.ProbarPut(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, creado.Id, "UsuarioModificacionId", 2, "usuario_modificacion_id")
	t.Log("TestDocumentoCotizacionPut Finalizado Correctamente (OK)")
}

func TestDocumentoCotizacionDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumentoCotizacion(t)
	helpers.ProbarDelete(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, creado.Id)
	t.Log("TestDocumentoCotizacionDelete Finalizado Correctamente (OK)")
}

// La llave foránea DocumentoRequeridoId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestDocumentoCotizacionDocumentoRequeridoIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpoPostDocumentoCotizacion(t), "DocumentoRequeridoId")
	creado := helpers.CrearDocumentoCotizacion(t)
	helpers.ProbarPutFKInexistente(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, creado.Id, "DocumentoRequeridoId")
	t.Log("TestDocumentoCotizacionDocumentoRequeridoIdInexistente Finalizado Correctamente (OK)")
}

// La llave foránea CotizacionId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestDocumentoCotizacionCotizacionIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpoPostDocumentoCotizacion(t), "CotizacionId")
	creado := helpers.CrearDocumentoCotizacion(t)
	helpers.ProbarPutFKInexistente(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, creado.Id, "CotizacionId")
	t.Log("TestDocumentoCotizacionCotizacionIdInexistente Finalizado Correctamente (OK)")
}

// La llave foránea DocumentoId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestDocumentoCotizacionDocumentoIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpoPostDocumentoCotizacion(t), "DocumentoId")
	creado := helpers.CrearDocumentoCotizacion(t)
	helpers.ProbarPutFKInexistente(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, creado.Id, "DocumentoId")
	t.Log("TestDocumentoCotizacionDocumentoIdInexistente Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDocumentoCotizacionUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumentoCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumentoCotizacion, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumentoCotizacion, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestDocumentoCotizacionUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDocumentoCotizacionUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumentoCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumentoCotizacion, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumentoCotizacion, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDocumentoCotizacionUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDocumentoCotizacionUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumentoCotizacion(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumentoCotizacion, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumentoCotizacion, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestDocumentoCotizacionUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDocumentoCotizacionUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumentoCotizacion(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDocumentoCotizacion, tablaDocumentoCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumentoCotizacion, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumentoCotizacion, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDocumentoCotizacionUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
