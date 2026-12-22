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

// Pruebas del controlador HistMstCotizacionEstadoHistController (/v1/hist_mst_cotizacion_estado_hist).

const (
	rutaHistMstCotizacionEstadoHist  = "/v1/hist_mst_cotizacion_estado_hist"
	tablaHistMstCotizacionEstadoHist = "hist_mst_cotizacion_estado_hist"
)

// cuerpoPostHistMstCotizacionEstadoHist retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostHistMstCotizacionEstadoHist(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoHistMstCotizacionEstadoHist(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestHistMstCotizacionEstadoHistPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, cuerpoPostHistMstCotizacionEstadoHist(t))
	id2 := helpers.CrearPorPost(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, cuerpoPostHistMstCotizacionEstadoHist(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaHistMstCotizacionEstadoHist, id)

	// La llave foránea HistMstCotizacionId es obligatoria
	sinHistMstCotizacionId := cuerpoPostHistMstCotizacionEstadoHist(t)
	sinHistMstCotizacionId["HistMstCotizacionId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaHistMstCotizacionEstadoHist+"/", helpers.JSON(t, sinHistMstCotizacionId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaHistMstCotizacionEstadoHist)
	t.Log("TestHistMstCotizacionEstadoHistPost Finalizado Correctamente (OK)")
}

func TestHistMstCotizacionEstadoHistGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstCotizacionEstadoHist(t)
	dato := helpers.ProbarGetOne(t, rutaHistMstCotizacionEstadoHist, creado.Id)

	// La llave foránea HistMstCotizacionId viene expandida
	if relacionado, err := models.GetHistMstCotizacionById(creado.HistMstCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar HistMstCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "HistMstCotizacionId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaHistMstCotizacionEstadoHist)
	t.Log("TestHistMstCotizacionEstadoHistGetOne Finalizado Correctamente (OK)")
}

func TestHistMstCotizacionEstadoHistGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstCotizacionEstadoHist(t)
	dato := helpers.ProbarGetAll(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, creado.Id)

	// La llave foránea HistMstCotizacionId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetHistMstCotizacionById(creado.HistMstCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar HistMstCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "HistMstCotizacionId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaHistMstCotizacionEstadoHist, fmt.Sprintf("query=HistMstCotizacionId.Id:%d", creado.HistMstCotizacionId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por HistMstCotizacionId.Id y se obtuvo", l)
	}
	t.Log("TestHistMstCotizacionEstadoHistGetAll Finalizado Correctamente (OK)")
}

func TestHistMstCotizacionEstadoHistPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstCotizacionEstadoHist(t)
	helpers.ProbarPut(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, creado.Id, "Justificacion", "Prueba-2", "justificacion")
	t.Log("TestHistMstCotizacionEstadoHistPut Finalizado Correctamente (OK)")
}

func TestHistMstCotizacionEstadoHistDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstCotizacionEstadoHist(t)
	helpers.ProbarDelete(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, creado.Id)
	t.Log("TestHistMstCotizacionEstadoHistDelete Finalizado Correctamente (OK)")
}

// La llave foránea HistMstCotizacionId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestHistMstCotizacionEstadoHistHistMstCotizacionIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, cuerpoPostHistMstCotizacionEstadoHist(t), "HistMstCotizacionId")
	creado := helpers.CrearHistMstCotizacionEstadoHist(t)
	helpers.ProbarPutFKInexistente(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, creado.Id, "HistMstCotizacionId")
	t.Log("TestHistMstCotizacionEstadoHistHistMstCotizacionIdInexistente Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstCotizacionEstadoHistUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstCotizacionEstadoHist(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstCotizacionEstadoHist, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstCotizacionEstadoHist, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestHistMstCotizacionEstadoHistUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstCotizacionEstadoHistUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstCotizacionEstadoHist(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstCotizacionEstadoHist, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstCotizacionEstadoHist, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstCotizacionEstadoHistUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstCotizacionEstadoHistUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstCotizacionEstadoHist(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstCotizacionEstadoHist, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstCotizacionEstadoHist, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestHistMstCotizacionEstadoHistUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstCotizacionEstadoHistUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstCotizacionEstadoHist(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstCotizacionEstadoHist, tablaHistMstCotizacionEstadoHist, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstCotizacionEstadoHist, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstCotizacionEstadoHist, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstCotizacionEstadoHistUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
