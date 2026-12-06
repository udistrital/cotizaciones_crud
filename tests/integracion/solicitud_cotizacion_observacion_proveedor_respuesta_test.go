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

// Pruebas del controlador SolicitudCotizacionObservacionProveedorRespuestaController (/v1/solicitud_cotizacion_observacion_proveedor_respuesta).

const (
	rutaSolicitudCotizacionObservacionProveedorRespuesta  = "/v1/solicitud_cotizacion_observacion_proveedor_respuesta"
	tablaSolicitudCotizacionObservacionProveedorRespuesta = "solicitud_cotizacion_observacion_proveedor_respuesta"
)

// cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoSolicitudCotizacionObservacionProveedorRespuesta(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestSolicitudCotizacionObservacionProveedorRespuestaPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t))
	id2 := helpers.CrearPorPost(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaSolicitudCotizacionObservacionProveedorRespuesta, id)

	// La llave foránea ObservacionId es obligatoria
	sinObservacionId := cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t)
	sinObservacionId["ObservacionId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaSolicitudCotizacionObservacionProveedorRespuesta+"/", helpers.JSON(t, sinObservacionId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaSolicitudCotizacionObservacionProveedorRespuesta)
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaPost Finalizado Correctamente (OK)")
}

func TestSolicitudCotizacionObservacionProveedorRespuestaGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearSolicitudCotizacionObservacionProveedorRespuesta(t)
	dato := helpers.ProbarGetOne(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, creado.Id)

	// La llave foránea ObservacionId viene expandida
	if relacionado, err := models.GetSolicitudCotizacionObservacionProveedorById(creado.ObservacionId.Id); err != nil {
		t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "ObservacionId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaSolicitudCotizacionObservacionProveedorRespuesta)
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaGetOne Finalizado Correctamente (OK)")
}

func TestSolicitudCotizacionObservacionProveedorRespuestaGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearSolicitudCotizacionObservacionProveedorRespuesta(t)
	dato := helpers.ProbarGetAll(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, creado.Id)

	// La llave foránea ObservacionId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetSolicitudCotizacionObservacionProveedorById(creado.ObservacionId.Id); err != nil {
		t.Fatal("No se pudo consultar SolicitudCotizacionObservacionProveedor:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "ObservacionId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, fmt.Sprintf("query=ObservacionId.Id:%d", creado.ObservacionId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por ObservacionId.Id y se obtuvo", l)
	}
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaGetAll Finalizado Correctamente (OK)")
}

func TestSolicitudCotizacionObservacionProveedorRespuestaPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearSolicitudCotizacionObservacionProveedorRespuesta(t)
	helpers.ProbarPut(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, creado.Id, "Texto", "Prueba-2", "texto")
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaPut Finalizado Correctamente (OK)")
}

func TestSolicitudCotizacionObservacionProveedorRespuestaDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearSolicitudCotizacionObservacionProveedorRespuesta(t)
	helpers.ProbarDelete(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, creado.Id)
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaDelete Finalizado Correctamente (OK)")
}

// La llave foránea ObservacionId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestSolicitudCotizacionObservacionProveedorRespuestaObservacionIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t), "ObservacionId")
	creado := helpers.CrearSolicitudCotizacionObservacionProveedorRespuesta(t)
	helpers.ProbarPutFKInexistente(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, creado.Id, "ObservacionId")
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaObservacionIdInexistente Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaSolicitudCotizacionObservacionProveedorRespuesta, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaSolicitudCotizacionObservacionProveedorRespuesta, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaSolicitudCotizacionObservacionProveedorRespuesta, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostSolicitudCotizacionObservacionProveedorRespuesta(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, tablaSolicitudCotizacionObservacionProveedorRespuesta, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaSolicitudCotizacionObservacionProveedorRespuesta, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaSolicitudCotizacionObservacionProveedorRespuesta, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestSolicitudCotizacionObservacionProveedorRespuestaUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
