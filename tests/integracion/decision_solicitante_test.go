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

// Pruebas del controlador DecisionSolicitanteController (/v1/decision_solicitante).

const (
	rutaDecisionSolicitante  = "/v1/decision_solicitante"
	tablaDecisionSolicitante = "decision_solicitante"
)

// cuerpoPostDecisionSolicitante retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostDecisionSolicitante(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoDecisionSolicitante(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestDecisionSolicitantePost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaDecisionSolicitante, tablaDecisionSolicitante, cuerpoPostDecisionSolicitante(t))
	id2 := helpers.CrearPorPost(t, rutaDecisionSolicitante, tablaDecisionSolicitante, cuerpoPostDecisionSolicitante(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaDecisionSolicitante, id)

	// La llave foránea RelSolicitudCotizacionProveedorId es obligatoria
	sinRelSolicitudCotizacionProveedorId := cuerpoPostDecisionSolicitante(t)
	sinRelSolicitudCotizacionProveedorId["RelSolicitudCotizacionProveedorId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaDecisionSolicitante+"/", helpers.JSON(t, sinRelSolicitudCotizacionProveedorId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaDecisionSolicitante)
	t.Log("TestDecisionSolicitantePost Finalizado Correctamente (OK)")
}

func TestDecisionSolicitanteGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDecisionSolicitante(t)
	dato := helpers.ProbarGetOne(t, rutaDecisionSolicitante, creado.Id)

	// La llave foránea RelSolicitudCotizacionProveedorId viene expandida
	if relacionado, err := models.GetRelSolicitudCotizacionProveedorById(creado.RelSolicitudCotizacionProveedorId.Id); err != nil {
		t.Fatal("No se pudo consultar RelSolicitudCotizacionProveedor:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "RelSolicitudCotizacionProveedorId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaDecisionSolicitante)
	t.Log("TestDecisionSolicitanteGetOne Finalizado Correctamente (OK)")
}

func TestDecisionSolicitanteGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDecisionSolicitante(t)
	dato := helpers.ProbarGetAll(t, rutaDecisionSolicitante, tablaDecisionSolicitante, creado.Id)

	// La llave foránea RelSolicitudCotizacionProveedorId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetRelSolicitudCotizacionProveedorById(creado.RelSolicitudCotizacionProveedorId.Id); err != nil {
		t.Fatal("No se pudo consultar RelSolicitudCotizacionProveedor:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "RelSolicitudCotizacionProveedorId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaDecisionSolicitante, fmt.Sprintf("query=RelSolicitudCotizacionProveedorId.Id:%d", creado.RelSolicitudCotizacionProveedorId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por RelSolicitudCotizacionProveedorId.Id y se obtuvo", l)
	}
	t.Log("TestDecisionSolicitanteGetAll Finalizado Correctamente (OK)")
}

func TestDecisionSolicitantePut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDecisionSolicitante(t)
	helpers.ProbarPut(t, rutaDecisionSolicitante, tablaDecisionSolicitante, creado.Id, "MensajeAProveedor", "Prueba-2", "mensaje_a_proveedor")
	t.Log("TestDecisionSolicitantePut Finalizado Correctamente (OK)")
}

func TestDecisionSolicitanteDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDecisionSolicitante(t)
	helpers.ProbarDelete(t, rutaDecisionSolicitante, tablaDecisionSolicitante, creado.Id)
	t.Log("TestDecisionSolicitanteDelete Finalizado Correctamente (OK)")
}

// La llave foránea RelSolicitudCotizacionProveedorId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestDecisionSolicitanteRelSolicitudCotizacionProveedorIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaDecisionSolicitante, tablaDecisionSolicitante, cuerpoPostDecisionSolicitante(t), "RelSolicitudCotizacionProveedorId")
	creado := helpers.CrearDecisionSolicitante(t)
	helpers.ProbarPutFKInexistente(t, rutaDecisionSolicitante, tablaDecisionSolicitante, creado.Id, "RelSolicitudCotizacionProveedorId")
	t.Log("TestDecisionSolicitanteRelSolicitudCotizacionProveedorIdInexistente Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDecisionSolicitanteUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDecisionSolicitante(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaDecisionSolicitante, tablaDecisionSolicitante, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDecisionSolicitante, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDecisionSolicitante, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestDecisionSolicitanteUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDecisionSolicitanteUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDecisionSolicitante(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDecisionSolicitante, tablaDecisionSolicitante, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDecisionSolicitante, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDecisionSolicitante, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDecisionSolicitanteUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDecisionSolicitanteUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDecisionSolicitante(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaDecisionSolicitante, tablaDecisionSolicitante, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDecisionSolicitante, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaDecisionSolicitante, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestDecisionSolicitanteUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDecisionSolicitanteUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDecisionSolicitante(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDecisionSolicitante, tablaDecisionSolicitante, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDecisionSolicitante, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaDecisionSolicitante, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDecisionSolicitanteUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
