// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package integracion

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas del controlador DocumentoController (/v1/documento).

const (
	rutaDocumento  = "/v1/documento"
	tablaDocumento = "documento"
)

// cuerpoPostDocumento retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostDocumento(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoDocumento(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestDocumentoPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpoPostDocumento(t))
	id2 := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpoPostDocumento(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaDocumento, id)

	helpers.ProbarPostInvalido(t, rutaDocumento)
	t.Log("TestDocumentoPost Finalizado Correctamente (OK)")
}

func TestDocumentoGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	helpers.ProbarGetOne(t, rutaDocumento, creado.Id)

	helpers.ProbarGetOneInexistente(t, rutaDocumento)
	t.Log("TestDocumentoGetOne Finalizado Correctamente (OK)")
}

func TestDocumentoGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	helpers.ProbarGetAll(t, rutaDocumento, tablaDocumento, creado.Id)
	t.Log("TestDocumentoGetAll Finalizado Correctamente (OK)")
}

func TestDocumentoPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	helpers.ProbarPut(t, rutaDocumento, tablaDocumento, creado.Id, "Enlace", "Prueba-2", "enlace")
	t.Log("TestDocumentoPut Finalizado Correctamente (OK)")
}

func TestDocumentoDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearDocumento(t)
	helpers.ProbarDelete(t, rutaDocumento, tablaDocumento, creado.Id)
	t.Log("TestDocumentoDelete Finalizado Correctamente (OK)")
}

// El campo Nombre es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDocumentoNombreOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumento(t)
	delete(cuerpo, "Nombre")
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumento, id); dato["Nombre"] != nil {
		t.Error("Se esperaba Nombre nulo al omitirlo y se obtuvo", dato["Nombre"])
	}
	if valor := helpers.Fila(t, tablaDocumento, id)["nombre"]; valor != nil {
		t.Error("Se esperaba nombre NULL en la base de datos al omitir Nombre y se obtuvo", valor)
	}
	t.Log("TestDocumentoNombreOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDocumentoNombreOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumento(t)
	cuerpo["Nombre"] = nil
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumento, id); dato["Nombre"] != nil {
		t.Error("Se esperaba Nombre nulo al enviar null y se obtuvo", dato["Nombre"])
	}
	if valor := helpers.Fila(t, tablaDocumento, id)["nombre"]; valor != nil {
		t.Error("Se esperaba nombre NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDocumentoNombreOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDocumentoUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumento(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumento, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumento, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestDocumentoUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDocumentoUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumento(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumento, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumento, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDocumentoUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestDocumentoUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumento(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumento, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumento, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestDocumentoUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestDocumentoUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostDocumento(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaDocumento, tablaDocumento, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaDocumento, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaDocumento, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestDocumentoUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
