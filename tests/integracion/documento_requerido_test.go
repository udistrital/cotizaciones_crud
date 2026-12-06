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

// Pruebas del controlador DocumentoRequeridoController (/v1/documento_requerido).

const (
	rutaDocumentoRequerido  = "/v1/documento_requerido"
	tablaDocumentoRequerido = "documento_requerido"
)

// cuerpoPostDocumentoRequerido retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostDocumentoRequerido(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoDocumentoRequerido(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestDocumentoRequeridoPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaDocumentoRequerido, tablaDocumentoRequerido, cuerpoPostDocumentoRequerido(t))
	id2 := helpers.CrearPorPost(t, rutaDocumentoRequerido, tablaDocumentoRequerido, cuerpoPostDocumentoRequerido(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaDocumentoRequerido, id)

	// La llave foránea SolicitudCotizacionId es obligatoria
	sinSolicitudCotizacionId := cuerpoPostDocumentoRequerido(t)
	sinSolicitudCotizacionId["SolicitudCotizacionId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaDocumentoRequerido+"/", helpers.JSON(t, sinSolicitudCotizacionId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaDocumentoRequerido)
	t.Log("TestDocumentoRequeridoPost Finalizado Correctamente (OK)")
}

func TestDocumentoRequeridoGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumentoRequerido(t)
	dato := helpers.ProbarGetOne(t, rutaDocumentoRequerido, creado.Id)

	// La llave foránea SolicitudCotizacionId viene expandida
	if relacionado, err := models.GetMstSolicitudCotizacionById(creado.SolicitudCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstSolicitudCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "SolicitudCotizacionId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaDocumentoRequerido)
	t.Log("TestDocumentoRequeridoGetOne Finalizado Correctamente (OK)")
}

func TestDocumentoRequeridoGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumentoRequerido(t)
	dato := helpers.ProbarGetAll(t, rutaDocumentoRequerido, tablaDocumentoRequerido, creado.Id)

	// La llave foránea SolicitudCotizacionId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetMstSolicitudCotizacionById(creado.SolicitudCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstSolicitudCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "SolicitudCotizacionId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaDocumentoRequerido, fmt.Sprintf("query=SolicitudCotizacionId.Id:%d", creado.SolicitudCotizacionId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por SolicitudCotizacionId.Id y se obtuvo", l)
	}
	t.Log("TestDocumentoRequeridoGetAll Finalizado Correctamente (OK)")
}

func TestDocumentoRequeridoPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumentoRequerido(t)
	helpers.ProbarPut(t, rutaDocumentoRequerido, tablaDocumentoRequerido, creado.Id, "Descripcion", "Prueba-2", "descripcion")
	t.Log("TestDocumentoRequeridoPut Finalizado Correctamente (OK)")
}

func TestDocumentoRequeridoDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumentoRequerido(t)
	helpers.ProbarDelete(t, rutaDocumentoRequerido, tablaDocumentoRequerido, creado.Id)
	t.Log("TestDocumentoRequeridoDelete Finalizado Correctamente (OK)")
}

// La llave foránea SolicitudCotizacionId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestDocumentoRequeridoSolicitudCotizacionIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaDocumentoRequerido, tablaDocumentoRequerido, cuerpoPostDocumentoRequerido(t), "SolicitudCotizacionId")
	creado := helpers.CrearDocumentoRequerido(t)
	helpers.ProbarPutFKInexistente(t, rutaDocumentoRequerido, tablaDocumentoRequerido, creado.Id, "SolicitudCotizacionId")
	t.Log("TestDocumentoRequeridoSolicitudCotizacionIdInexistente Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDocumentoRequeridoUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumentoRequerido(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaDocumentoRequerido, tablaDocumentoRequerido, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumentoRequerido, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumentoRequerido, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestDocumentoRequeridoUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDocumentoRequeridoUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumentoRequerido(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDocumentoRequerido, tablaDocumentoRequerido, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumentoRequerido, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumentoRequerido, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDocumentoRequeridoUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDocumentoRequeridoUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumentoRequerido(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaDocumentoRequerido, tablaDocumentoRequerido, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumentoRequerido, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumentoRequerido, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestDocumentoRequeridoUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDocumentoRequeridoUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumentoRequerido(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDocumentoRequerido, tablaDocumentoRequerido, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumentoRequerido, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumentoRequerido, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDocumentoRequeridoUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
