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

// Pruebas del controlador RelMstSolicitudCotizacionDocumentoController (/v1/rel_mst_solicitud_cotizacion_documento).

const (
	rutaRelMstSolicitudCotizacionDocumento  = "/v1/rel_mst_solicitud_cotizacion_documento"
	tablaRelMstSolicitudCotizacionDocumento = "rel_mst_solicitud_cotizacion_documento"
)

// cuerpoPostRelMstSolicitudCotizacionDocumento retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostRelMstSolicitudCotizacionDocumento(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoRelMstSolicitudCotizacionDocumento(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestRelMstSolicitudCotizacionDocumentoPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, cuerpoPostRelMstSolicitudCotizacionDocumento(t))
	id2 := helpers.CrearPorPost(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, cuerpoPostRelMstSolicitudCotizacionDocumento(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaRelMstSolicitudCotizacionDocumento, id)

	// La llave foránea MstSolicitudCotizacionId es obligatoria
	sinMstSolicitudCotizacionId := cuerpoPostRelMstSolicitudCotizacionDocumento(t)
	sinMstSolicitudCotizacionId["MstSolicitudCotizacionId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaRelMstSolicitudCotizacionDocumento+"/", helpers.JSON(t, sinMstSolicitudCotizacionId)), http.StatusBadRequest)

	// La llave foránea DocumentoId es obligatoria
	sinDocumentoId := cuerpoPostRelMstSolicitudCotizacionDocumento(t)
	sinDocumentoId["DocumentoId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaRelMstSolicitudCotizacionDocumento+"/", helpers.JSON(t, sinDocumentoId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaRelMstSolicitudCotizacionDocumento)
	t.Log("TestRelMstSolicitudCotizacionDocumentoPost Finalizado Correctamente (OK)")
}

func TestRelMstSolicitudCotizacionDocumentoGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearRelMstSolicitudCotizacionDocumento(t)
	dato := helpers.ProbarGetOne(t, rutaRelMstSolicitudCotizacionDocumento, creado.Id)

	// La llave foránea MstSolicitudCotizacionId viene expandida
	if relacionado, err := models.GetMstSolicitudCotizacionById(creado.MstSolicitudCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstSolicitudCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "MstSolicitudCotizacionId", relacionado)
	}

	// La llave foránea DocumentoId viene expandida
	if relacionado, err := models.GetDocumentoById(creado.DocumentoId.Id); err != nil {
		t.Fatal("No se pudo consultar Documento:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "DocumentoId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaRelMstSolicitudCotizacionDocumento)
	t.Log("TestRelMstSolicitudCotizacionDocumentoGetOne Finalizado Correctamente (OK)")
}

func TestRelMstSolicitudCotizacionDocumentoGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearRelMstSolicitudCotizacionDocumento(t)
	dato := helpers.ProbarGetAll(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, creado.Id)

	// La llave foránea MstSolicitudCotizacionId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetMstSolicitudCotizacionById(creado.MstSolicitudCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstSolicitudCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "MstSolicitudCotizacionId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaRelMstSolicitudCotizacionDocumento, fmt.Sprintf("query=MstSolicitudCotizacionId.Id:%d", creado.MstSolicitudCotizacionId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por MstSolicitudCotizacionId.Id y se obtuvo", l)
	}

	// La llave foránea DocumentoId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetDocumentoById(creado.DocumentoId.Id); err != nil {
		t.Fatal("No se pudo consultar Documento:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "DocumentoId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaRelMstSolicitudCotizacionDocumento, fmt.Sprintf("query=DocumentoId.Id:%d", creado.DocumentoId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por DocumentoId.Id y se obtuvo", l)
	}
	t.Log("TestRelMstSolicitudCotizacionDocumentoGetAll Finalizado Correctamente (OK)")
}

func TestRelMstSolicitudCotizacionDocumentoPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearRelMstSolicitudCotizacionDocumento(t)
	helpers.ProbarPut(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, creado.Id, "UsuarioModificacionId", 2, "usuario_modificacion_id")
	t.Log("TestRelMstSolicitudCotizacionDocumentoPut Finalizado Correctamente (OK)")
}

func TestRelMstSolicitudCotizacionDocumentoDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearRelMstSolicitudCotizacionDocumento(t)
	helpers.ProbarDelete(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, creado.Id)
	t.Log("TestRelMstSolicitudCotizacionDocumentoDelete Finalizado Correctamente (OK)")
}

// La llave foránea MstSolicitudCotizacionId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestRelMstSolicitudCotizacionDocumentoMstSolicitudCotizacionIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, cuerpoPostRelMstSolicitudCotizacionDocumento(t), "MstSolicitudCotizacionId")
	creado := helpers.CrearRelMstSolicitudCotizacionDocumento(t)
	helpers.ProbarPutFKInexistente(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, creado.Id, "MstSolicitudCotizacionId")
	t.Log("TestRelMstSolicitudCotizacionDocumentoMstSolicitudCotizacionIdInexistente Finalizado Correctamente (OK)")
}

// La llave foránea DocumentoId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestRelMstSolicitudCotizacionDocumentoDocumentoIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, cuerpoPostRelMstSolicitudCotizacionDocumento(t), "DocumentoId")
	creado := helpers.CrearRelMstSolicitudCotizacionDocumento(t)
	helpers.ProbarPutFKInexistente(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, creado.Id, "DocumentoId")
	t.Log("TestRelMstSolicitudCotizacionDocumentoDocumentoIdInexistente Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestRelMstSolicitudCotizacionDocumentoUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostRelMstSolicitudCotizacionDocumento(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaRelMstSolicitudCotizacionDocumento, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaRelMstSolicitudCotizacionDocumento, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestRelMstSolicitudCotizacionDocumentoUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestRelMstSolicitudCotizacionDocumentoUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostRelMstSolicitudCotizacionDocumento(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaRelMstSolicitudCotizacionDocumento, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaRelMstSolicitudCotizacionDocumento, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestRelMstSolicitudCotizacionDocumentoUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestRelMstSolicitudCotizacionDocumentoUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostRelMstSolicitudCotizacionDocumento(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaRelMstSolicitudCotizacionDocumento, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaRelMstSolicitudCotizacionDocumento, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestRelMstSolicitudCotizacionDocumentoUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestRelMstSolicitudCotizacionDocumentoUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostRelMstSolicitudCotizacionDocumento(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaRelMstSolicitudCotizacionDocumento, tablaRelMstSolicitudCotizacionDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaRelMstSolicitudCotizacionDocumento, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaRelMstSolicitudCotizacionDocumento, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestRelMstSolicitudCotizacionDocumentoUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
