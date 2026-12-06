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

// Pruebas del controlador ValidacionOrdenadorController (/v1/validacion_ordenador).

const (
	rutaValidacionOrdenador  = "/v1/validacion_ordenador"
	tablaValidacionOrdenador = "validacion_ordenador"
)

// cuerpoPostValidacionOrdenador retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostValidacionOrdenador(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoValidacionOrdenador(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestValidacionOrdenadorPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaValidacionOrdenador, tablaValidacionOrdenador, cuerpoPostValidacionOrdenador(t))
	id2 := helpers.CrearPorPost(t, rutaValidacionOrdenador, tablaValidacionOrdenador, cuerpoPostValidacionOrdenador(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaValidacionOrdenador, id)

	// La llave foránea MstSolicitudCotizacionId es obligatoria
	sinMstSolicitudCotizacionId := cuerpoPostValidacionOrdenador(t)
	sinMstSolicitudCotizacionId["MstSolicitudCotizacionId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaValidacionOrdenador+"/", helpers.JSON(t, sinMstSolicitudCotizacionId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaValidacionOrdenador)
	t.Log("TestValidacionOrdenadorPost Finalizado Correctamente (OK)")
}

func TestValidacionOrdenadorGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearValidacionOrdenador(t)
	dato := helpers.ProbarGetOne(t, rutaValidacionOrdenador, creado.Id)

	// La llave foránea MstSolicitudCotizacionId viene expandida
	if relacionado, err := models.GetMstSolicitudCotizacionById(creado.MstSolicitudCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstSolicitudCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "MstSolicitudCotizacionId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaValidacionOrdenador)
	t.Log("TestValidacionOrdenadorGetOne Finalizado Correctamente (OK)")
}

func TestValidacionOrdenadorGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearValidacionOrdenador(t)
	dato := helpers.ProbarGetAll(t, rutaValidacionOrdenador, tablaValidacionOrdenador, creado.Id)

	// La llave foránea MstSolicitudCotizacionId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetMstSolicitudCotizacionById(creado.MstSolicitudCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstSolicitudCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "MstSolicitudCotizacionId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaValidacionOrdenador, fmt.Sprintf("query=MstSolicitudCotizacionId.Id:%d", creado.MstSolicitudCotizacionId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por MstSolicitudCotizacionId.Id y se obtuvo", l)
	}
	t.Log("TestValidacionOrdenadorGetAll Finalizado Correctamente (OK)")
}

func TestValidacionOrdenadorPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearValidacionOrdenador(t)
	helpers.ProbarPut(t, rutaValidacionOrdenador, tablaValidacionOrdenador, creado.Id, "Observaciones", "Prueba-2", "observaciones")
	t.Log("TestValidacionOrdenadorPut Finalizado Correctamente (OK)")
}

func TestValidacionOrdenadorDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearValidacionOrdenador(t)
	helpers.ProbarDelete(t, rutaValidacionOrdenador, tablaValidacionOrdenador, creado.Id)
	t.Log("TestValidacionOrdenadorDelete Finalizado Correctamente (OK)")
}

// La llave foránea MstSolicitudCotizacionId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestValidacionOrdenadorMstSolicitudCotizacionIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaValidacionOrdenador, tablaValidacionOrdenador, cuerpoPostValidacionOrdenador(t), "MstSolicitudCotizacionId")
	creado := helpers.CrearValidacionOrdenador(t)
	helpers.ProbarPutFKInexistente(t, rutaValidacionOrdenador, tablaValidacionOrdenador, creado.Id, "MstSolicitudCotizacionId")
	t.Log("TestValidacionOrdenadorMstSolicitudCotizacionIdInexistente Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestValidacionOrdenadorUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostValidacionOrdenador(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaValidacionOrdenador, tablaValidacionOrdenador, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaValidacionOrdenador, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaValidacionOrdenador, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestValidacionOrdenadorUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestValidacionOrdenadorUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostValidacionOrdenador(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaValidacionOrdenador, tablaValidacionOrdenador, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaValidacionOrdenador, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaValidacionOrdenador, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestValidacionOrdenadorUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestValidacionOrdenadorUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostValidacionOrdenador(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaValidacionOrdenador, tablaValidacionOrdenador, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaValidacionOrdenador, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaValidacionOrdenador, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestValidacionOrdenadorUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestValidacionOrdenadorUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostValidacionOrdenador(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaValidacionOrdenador, tablaValidacionOrdenador, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaValidacionOrdenador, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaValidacionOrdenador, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestValidacionOrdenadorUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
