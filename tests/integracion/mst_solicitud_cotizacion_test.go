// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas del controlador MstSolicitudCotizacionController (/v1/mst_solicitud_cotizacion).

const (
	rutaMstSolicitudCotizacion  = "/v1/mst_solicitud_cotizacion"
	tablaMstSolicitudCotizacion = "mst_solicitud_cotizacion"
)

// cuerpoPostMstSolicitudCotizacion retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostMstSolicitudCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoMstSolicitudCotizacion(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestMstSolicitudCotizacionPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, cuerpoPostMstSolicitudCotizacion(t))
	id2 := helpers.CrearPorPost(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, cuerpoPostMstSolicitudCotizacion(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaMstSolicitudCotizacion, id)

	helpers.ProbarPostInvalido(t, rutaMstSolicitudCotizacion)
	t.Log("TestMstSolicitudCotizacionPost Finalizado Correctamente (OK)")
}

func TestMstSolicitudCotizacionGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearMstSolicitudCotizacion(t)
	helpers.ProbarGetOne(t, rutaMstSolicitudCotizacion, creado.Id)

	helpers.ProbarGetOneInexistente(t, rutaMstSolicitudCotizacion)
	t.Log("TestMstSolicitudCotizacionGetOne Finalizado Correctamente (OK)")
}

func TestMstSolicitudCotizacionGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearMstSolicitudCotizacion(t)
	helpers.ProbarGetAll(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, creado.Id)
	t.Log("TestMstSolicitudCotizacionGetAll Finalizado Correctamente (OK)")
}

func TestMstSolicitudCotizacionPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearMstSolicitudCotizacion(t)
	helpers.ProbarPut(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, creado.Id, "UsuarioModificacionId", 2, "usuario_modificacion_id")
	t.Log("TestMstSolicitudCotizacionPut Finalizado Correctamente (OK)")
}

func TestMstSolicitudCotizacionDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearMstSolicitudCotizacion(t)
	helpers.ProbarDelete(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, creado.Id)
	t.Log("TestMstSolicitudCotizacionDelete Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestMstSolicitudCotizacionUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostMstSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaMstSolicitudCotizacion, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaMstSolicitudCotizacion, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestMstSolicitudCotizacionUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestMstSolicitudCotizacionUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostMstSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaMstSolicitudCotizacion, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaMstSolicitudCotizacion, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestMstSolicitudCotizacionUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestMstSolicitudCotizacionUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostMstSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaMstSolicitudCotizacion, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaMstSolicitudCotizacion, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestMstSolicitudCotizacionUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestMstSolicitudCotizacionUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostMstSolicitudCotizacion(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaMstSolicitudCotizacion, tablaMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaMstSolicitudCotizacion, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaMstSolicitudCotizacion, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestMstSolicitudCotizacionUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
