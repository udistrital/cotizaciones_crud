// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas del controlador NotificacionController (/v1/notificacion).

const (
	rutaNotificacion  = "/v1/notificacion"
	tablaNotificacion = "notificacion"
)

// cuerpoPostNotificacion retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostNotificacion(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoNotificacion(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestNotificacionPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaNotificacion, tablaNotificacion, cuerpoPostNotificacion(t))
	id2 := helpers.CrearPorPost(t, rutaNotificacion, tablaNotificacion, cuerpoPostNotificacion(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaNotificacion, id)

	helpers.ProbarPostInvalido(t, rutaNotificacion)
	t.Log("TestNotificacionPost Finalizado Correctamente (OK)")
}

func TestNotificacionGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearNotificacion(t)
	helpers.ProbarGetOne(t, rutaNotificacion, creado.Id)

	helpers.ProbarGetOneInexistente(t, rutaNotificacion)
	t.Log("TestNotificacionGetOne Finalizado Correctamente (OK)")
}

func TestNotificacionGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearNotificacion(t)
	helpers.ProbarGetAll(t, rutaNotificacion, tablaNotificacion, creado.Id)
	t.Log("TestNotificacionGetAll Finalizado Correctamente (OK)")
}

func TestNotificacionPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearNotificacion(t)
	helpers.ProbarPut(t, rutaNotificacion, tablaNotificacion, creado.Id, "ProveedorNotificadoId", 2, "proveedor_notificado_id")
	t.Log("TestNotificacionPut Finalizado Correctamente (OK)")
}

func TestNotificacionDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearNotificacion(t)
	helpers.ProbarDelete(t, rutaNotificacion, tablaNotificacion, creado.Id)
	t.Log("TestNotificacionDelete Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestNotificacionUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostNotificacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaNotificacion, tablaNotificacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaNotificacion, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaNotificacion, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestNotificacionUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestNotificacionUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostNotificacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaNotificacion, tablaNotificacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaNotificacion, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaNotificacion, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestNotificacionUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestNotificacionUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostNotificacion(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaNotificacion, tablaNotificacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaNotificacion, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaNotificacion, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestNotificacionUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestNotificacionUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostNotificacion(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaNotificacion, tablaNotificacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaNotificacion, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaNotificacion, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestNotificacionUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
