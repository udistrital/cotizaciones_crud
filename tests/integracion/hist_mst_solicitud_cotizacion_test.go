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

// Pruebas del controlador HistMstSolicitudCotizacionController (/v1/hist_mst_solicitud_cotizacion).

const (
	rutaHistMstSolicitudCotizacion  = "/v1/hist_mst_solicitud_cotizacion"
	tablaHistMstSolicitudCotizacion = "hist_mst_solicitud_cotizacion"
)

// cuerpoPostHistMstSolicitudCotizacion retorna un cuerpo válido para POST con valores que el
// servicio debe ignorar: Activo=false y fechas enviadas por el cliente y un Id (lo asigna la base de datos).
func cuerpoPostHistMstSolicitudCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	cuerpo := helpers.AMapa(t, helpers.NuevoHistMstSolicitudCotizacion(t))
	cuerpo["Activo"] = false
	cuerpo["FechaCreacion"] = helpers.FechaCliente
	cuerpo["FechaModificacion"] = helpers.FechaCliente
	cuerpo["Id"] = helpers.IdInexistente
	return cuerpo
}

func TestHistMstSolicitudCotizacionPost(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// El Id lo asigna la base de datos (autoincremental) y se ignora el enviado
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpoPostHistMstSolicitudCotizacion(t))
	id2 := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpoPostHistMstSolicitudCotizacion(t))
	if id <= 0 || id == helpers.IdInexistente || id2 <= id {
		t.Errorf("Se esperaban Id autoincrementales asignados por la base de datos y se obtuvo %d y %d", id, id2)
	}

	// Activo=true y fechas asignadas por el servicio
	helpers.VerificarCamposAdministrados(t, tablaHistMstSolicitudCotizacion, id)

	// La llave foránea MstSolicitudCotizacionId es obligatoria
	sinMstSolicitudCotizacionId := cuerpoPostHistMstSolicitudCotizacion(t)
	sinMstSolicitudCotizacionId["MstSolicitudCotizacionId"] = nil
	helpers.VerificarError(t, helpers.Peticion(http.MethodPost, rutaHistMstSolicitudCotizacion+"/", helpers.JSON(t, sinMstSolicitudCotizacionId)), http.StatusBadRequest)

	helpers.ProbarPostInvalido(t, rutaHistMstSolicitudCotizacion)
	t.Log("TestHistMstSolicitudCotizacionPost Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionGetOne(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstSolicitudCotizacion(t)
	dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, creado.Id)

	// La llave foránea MstSolicitudCotizacionId viene expandida
	if relacionado, err := models.GetMstSolicitudCotizacionById(creado.MstSolicitudCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstSolicitudCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "MstSolicitudCotizacionId", relacionado)
	}

	helpers.ProbarGetOneInexistente(t, rutaHistMstSolicitudCotizacion)
	t.Log("TestHistMstSolicitudCotizacionGetOne Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionGetAll(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstSolicitudCotizacion(t)
	dato := helpers.ProbarGetAll(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, creado.Id)

	// La llave foránea MstSolicitudCotizacionId viene expandida y se puede filtrar por ella
	if relacionado, err := models.GetMstSolicitudCotizacionById(creado.MstSolicitudCotizacionId.Id); err != nil {
		t.Fatal("No se pudo consultar MstSolicitudCotizacion:", err)
	} else {
		helpers.VerificarFKExpandida(t, dato, "MstSolicitudCotizacionId", relacionado)
	}
	if l := helpers.ConsultarGetAll(t, rutaHistMstSolicitudCotizacion, fmt.Sprintf("query=MstSolicitudCotizacionId.Id:%d", creado.MstSolicitudCotizacionId.Id)); !helpers.ContieneId(l, creado.Id) {
		t.Error("Se esperaba el registro al filtrar por MstSolicitudCotizacionId.Id y se obtuvo", l)
	}
	t.Log("TestHistMstSolicitudCotizacionGetAll Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionPut(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstSolicitudCotizacion(t)
	helpers.ProbarPut(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, creado.Id, "EstadoId", 2, "estado_id")
	t.Log("TestHistMstSolicitudCotizacionPut Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionDelete(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	creado := helpers.CrearHistMstSolicitudCotizacion(t)
	helpers.ProbarDelete(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, creado.Id)
	t.Log("TestHistMstSolicitudCotizacionDelete Finalizado Correctamente (OK)")
}

// Columnas date: GET devuelve cada una solo con el día guardado y enviar por PUT lo que
// devuelve GET no corre el día.
func TestHistMstSolicitudCotizacionFechas(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpoPostHistMstSolicitudCotizacion(t))
	dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id)
	fila := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)
	helpers.VerificarFechaJSON(t, dato, "FechaApertura", fila, "fecha_apertura")
	helpers.VerificarFechaJSON(t, dato, "FechaCierre", fila, "fecha_cierre")
	helpers.ProbarFechasEstables(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, id, "fecha_apertura", "fecha_cierre")
	t.Log("TestHistMstSolicitudCotizacionFechas Finalizado Correctamente (OK)")
}

// La llave foránea MstSolicitudCotizacionId debe referenciar un registro existente: POST y PUT
// responden 400 y no crean ni modifican registros.
func TestHistMstSolicitudCotizacionMstSolicitudCotizacionIdInexistente(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	helpers.ProbarPostFKInexistente(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpoPostHistMstSolicitudCotizacion(t), "MstSolicitudCotizacionId")
	creado := helpers.CrearHistMstSolicitudCotizacion(t)
	helpers.ProbarPutFKInexistente(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, creado.Id, "MstSolicitudCotizacionId")
	t.Log("TestHistMstSolicitudCotizacionMstSolicitudCotizacionIdInexistente Finalizado Correctamente (OK)")
}

// El campo NumeroSolicitud es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionNumeroSolicitudOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "NumeroSolicitud")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["NumeroSolicitud"] != nil {
		t.Error("Se esperaba NumeroSolicitud nulo al omitirlo y se obtuvo", dato["NumeroSolicitud"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["numero_solicitud"]; valor != nil {
		t.Error("Se esperaba numero_solicitud NULL en la base de datos al omitir NumeroSolicitud y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionNumeroSolicitudOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionNumeroSolicitudOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["NumeroSolicitud"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["NumeroSolicitud"] != nil {
		t.Error("Se esperaba NumeroSolicitud nulo al enviar null y se obtuvo", dato["NumeroSolicitud"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["numero_solicitud"]; valor != nil {
		t.Error("Se esperaba numero_solicitud NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionNumeroSolicitudOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Vigencia es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionVigenciaOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "Vigencia")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Vigencia"] != nil {
		t.Error("Se esperaba Vigencia nulo al omitirlo y se obtuvo", dato["Vigencia"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["vigencia"]; valor != nil {
		t.Error("Se esperaba vigencia NULL en la base de datos al omitir Vigencia y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionVigenciaOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionVigenciaOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["Vigencia"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Vigencia"] != nil {
		t.Error("Se esperaba Vigencia nulo al enviar null y se obtuvo", dato["Vigencia"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["vigencia"]; valor != nil {
		t.Error("Se esperaba vigencia NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionVigenciaOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Consecutivo es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionConsecutivoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "Consecutivo")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Consecutivo"] != nil {
		t.Error("Se esperaba Consecutivo nulo al omitirlo y se obtuvo", dato["Consecutivo"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["consecutivo"]; valor != nil {
		t.Error("Se esperaba consecutivo NULL en la base de datos al omitir Consecutivo y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionConsecutivoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionConsecutivoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["Consecutivo"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Consecutivo"] != nil {
		t.Error("Se esperaba Consecutivo nulo al enviar null y se obtuvo", dato["Consecutivo"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["consecutivo"]; valor != nil {
		t.Error("Se esperaba consecutivo NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionConsecutivoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo FechaProcesamiento es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionFechaProcesamientoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "FechaProcesamiento")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["FechaProcesamiento"] != nil {
		t.Error("Se esperaba FechaProcesamiento nulo al omitirlo y se obtuvo", dato["FechaProcesamiento"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["fecha_procesamiento"]; valor != nil {
		t.Error("Se esperaba fecha_procesamiento NULL en la base de datos al omitir FechaProcesamiento y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionFechaProcesamientoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionFechaProcesamientoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["FechaProcesamiento"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["FechaProcesamiento"] != nil {
		t.Error("Se esperaba FechaProcesamiento nulo al enviar null y se obtuvo", dato["FechaProcesamiento"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["fecha_procesamiento"]; valor != nil {
		t.Error("Se esperaba fecha_procesamiento NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionFechaProcesamientoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UnidadEjecutoraId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionUnidadEjecutoraIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "UnidadEjecutoraId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["UnidadEjecutoraId"] != nil {
		t.Error("Se esperaba UnidadEjecutoraId nulo al omitirlo y se obtuvo", dato["UnidadEjecutoraId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["unidad_ejecutora_id"]; valor != nil {
		t.Error("Se esperaba unidad_ejecutora_id NULL en la base de datos al omitir UnidadEjecutoraId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionUnidadEjecutoraIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionUnidadEjecutoraIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["UnidadEjecutoraId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["UnidadEjecutoraId"] != nil {
		t.Error("Se esperaba UnidadEjecutoraId nulo al enviar null y se obtuvo", dato["UnidadEjecutoraId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["unidad_ejecutora_id"]; valor != nil {
		t.Error("Se esperaba unidad_ejecutora_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionUnidadEjecutoraIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo TipoBienServicioId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionTipoBienServicioIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "TipoBienServicioId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["TipoBienServicioId"] != nil {
		t.Error("Se esperaba TipoBienServicioId nulo al omitirlo y se obtuvo", dato["TipoBienServicioId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["tipo_bien_servicio_id"]; valor != nil {
		t.Error("Se esperaba tipo_bien_servicio_id NULL en la base de datos al omitir TipoBienServicioId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionTipoBienServicioIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionTipoBienServicioIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["TipoBienServicioId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["TipoBienServicioId"] != nil {
		t.Error("Se esperaba TipoBienServicioId nulo al enviar null y se obtuvo", dato["TipoBienServicioId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["tipo_bien_servicio_id"]; valor != nil {
		t.Error("Se esperaba tipo_bien_servicio_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionTipoBienServicioIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Titulo es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionTituloOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "Titulo")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Titulo"] != nil {
		t.Error("Se esperaba Titulo nulo al omitirlo y se obtuvo", dato["Titulo"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["titulo"]; valor != nil {
		t.Error("Se esperaba titulo NULL en la base de datos al omitir Titulo y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionTituloOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionTituloOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["Titulo"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Titulo"] != nil {
		t.Error("Se esperaba Titulo nulo al enviar null y se obtuvo", dato["Titulo"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["titulo"]; valor != nil {
		t.Error("Se esperaba titulo NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionTituloOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo FechaLimiteObservaciones es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionFechaLimiteObservacionesOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "FechaLimiteObservaciones")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["FechaLimiteObservaciones"] != nil {
		t.Error("Se esperaba FechaLimiteObservaciones nulo al omitirlo y se obtuvo", dato["FechaLimiteObservaciones"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["fecha_limite_observaciones"]; valor != nil {
		t.Error("Se esperaba fecha_limite_observaciones NULL en la base de datos al omitir FechaLimiteObservaciones y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionFechaLimiteObservacionesOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionFechaLimiteObservacionesOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["FechaLimiteObservaciones"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["FechaLimiteObservaciones"] != nil {
		t.Error("Se esperaba FechaLimiteObservaciones nulo al enviar null y se obtuvo", dato["FechaLimiteObservaciones"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["fecha_limite_observaciones"]; valor != nil {
		t.Error("Se esperaba fecha_limite_observaciones NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionFechaLimiteObservacionesOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Objetivo es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionObjetivoOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "Objetivo")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Objetivo"] != nil {
		t.Error("Se esperaba Objetivo nulo al omitirlo y se obtuvo", dato["Objetivo"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["objetivo"]; valor != nil {
		t.Error("Se esperaba objetivo NULL en la base de datos al omitir Objetivo y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionObjetivoOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionObjetivoOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["Objetivo"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Objetivo"] != nil {
		t.Error("Se esperaba Objetivo nulo al enviar null y se obtuvo", dato["Objetivo"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["objetivo"]; valor != nil {
		t.Error("Se esperaba objetivo NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionObjetivoOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Requisitos es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionRequisitosOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "Requisitos")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Requisitos"] != nil {
		t.Error("Se esperaba Requisitos nulo al omitirlo y se obtuvo", dato["Requisitos"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["requisitos"]; valor != nil {
		t.Error("Se esperaba requisitos NULL en la base de datos al omitir Requisitos y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionRequisitosOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionRequisitosOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["Requisitos"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Requisitos"] != nil {
		t.Error("Se esperaba Requisitos nulo al enviar null y se obtuvo", dato["Requisitos"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["requisitos"]; valor != nil {
		t.Error("Se esperaba requisitos NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionRequisitosOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo Observaciones es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionObservacionesOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "Observaciones")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Observaciones"] != nil {
		t.Error("Se esperaba Observaciones nulo al omitirlo y se obtuvo", dato["Observaciones"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["observaciones"]; valor != nil {
		t.Error("Se esperaba observaciones NULL en la base de datos al omitir Observaciones y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionObservacionesOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionObservacionesOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["Observaciones"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["Observaciones"] != nil {
		t.Error("Se esperaba Observaciones nulo al enviar null y se obtuvo", dato["Observaciones"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["observaciones"]; valor != nil {
		t.Error("Se esperaba observaciones NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionObservacionesOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo OrdenadorGastoId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionOrdenadorGastoIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "OrdenadorGastoId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["OrdenadorGastoId"] != nil {
		t.Error("Se esperaba OrdenadorGastoId nulo al omitirlo y se obtuvo", dato["OrdenadorGastoId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["ordenador_gasto_id"]; valor != nil {
		t.Error("Se esperaba ordenador_gasto_id NULL en la base de datos al omitir OrdenadorGastoId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionOrdenadorGastoIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionOrdenadorGastoIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["OrdenadorGastoId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["OrdenadorGastoId"] != nil {
		t.Error("Se esperaba OrdenadorGastoId nulo al enviar null y se obtuvo", dato["OrdenadorGastoId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["ordenador_gasto_id"]; valor != nil {
		t.Error("Se esperaba ordenador_gasto_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionOrdenadorGastoIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo DependenciaSolicitanteId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionDependenciaSolicitanteIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "DependenciaSolicitanteId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["DependenciaSolicitanteId"] != nil {
		t.Error("Se esperaba DependenciaSolicitanteId nulo al omitirlo y se obtuvo", dato["DependenciaSolicitanteId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["dependencia_solicitante_id"]; valor != nil {
		t.Error("Se esperaba dependencia_solicitante_id NULL en la base de datos al omitir DependenciaSolicitanteId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionDependenciaSolicitanteIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionDependenciaSolicitanteIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["DependenciaSolicitanteId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["DependenciaSolicitanteId"] != nil {
		t.Error("Se esperaba DependenciaSolicitanteId nulo al enviar null y se obtuvo", dato["DependenciaSolicitanteId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["dependencia_solicitante_id"]; valor != nil {
		t.Error("Se esperaba dependencia_solicitante_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionDependenciaSolicitanteIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo JustificacionSeleccion es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionJustificacionSeleccionOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "JustificacionSeleccion")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["JustificacionSeleccion"] != nil {
		t.Error("Se esperaba JustificacionSeleccion nulo al omitirlo y se obtuvo", dato["JustificacionSeleccion"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["justificacion_seleccion"]; valor != nil {
		t.Error("Se esperaba justificacion_seleccion NULL en la base de datos al omitir JustificacionSeleccion y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionJustificacionSeleccionOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionJustificacionSeleccionOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["JustificacionSeleccion"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["JustificacionSeleccion"] != nil {
		t.Error("Se esperaba JustificacionSeleccion nulo al enviar null y se obtuvo", dato["JustificacionSeleccion"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["justificacion_seleccion"]; valor != nil {
		t.Error("Se esperaba justificacion_seleccion NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionJustificacionSeleccionOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo MedioPagoId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionMedioPagoIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "MedioPagoId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["MedioPagoId"] != nil {
		t.Error("Se esperaba MedioPagoId nulo al omitirlo y se obtuvo", dato["MedioPagoId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["medio_pago_id"]; valor != nil {
		t.Error("Se esperaba medio_pago_id NULL en la base de datos al omitir MedioPagoId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionMedioPagoIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionMedioPagoIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["MedioPagoId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["MedioPagoId"] != nil {
		t.Error("Se esperaba MedioPagoId nulo al enviar null y se obtuvo", dato["MedioPagoId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["medio_pago_id"]; valor != nil {
		t.Error("Se esperaba medio_pago_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionMedioPagoIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo PlanAccion es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionPlanAccionOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "PlanAccion")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["PlanAccion"] != nil {
		t.Error("Se esperaba PlanAccion nulo al omitirlo y se obtuvo", dato["PlanAccion"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["plan_accion"]; valor != nil {
		t.Error("Se esperaba plan_accion NULL en la base de datos al omitir PlanAccion y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionPlanAccionOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionPlanAccionOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["PlanAccion"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["PlanAccion"] != nil {
		t.Error("Se esperaba PlanAccion nulo al enviar null y se obtuvo", dato["PlanAccion"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["plan_accion"]; valor != nil {
		t.Error("Se esperaba plan_accion NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionPlanAccionOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo ResponsableTerceroId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionResponsableTerceroIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "ResponsableTerceroId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["ResponsableTerceroId"] != nil {
		t.Error("Se esperaba ResponsableTerceroId nulo al omitirlo y se obtuvo", dato["ResponsableTerceroId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["responsable_tercero_id"]; valor != nil {
		t.Error("Se esperaba responsable_tercero_id NULL en la base de datos al omitir ResponsableTerceroId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionResponsableTerceroIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionResponsableTerceroIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["ResponsableTerceroId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["ResponsableTerceroId"] != nil {
		t.Error("Se esperaba ResponsableTerceroId nulo al enviar null y se obtuvo", dato["ResponsableTerceroId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["responsable_tercero_id"]; valor != nil {
		t.Error("Se esperaba responsable_tercero_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionResponsableTerceroIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo MetodoSeleccionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionMetodoSeleccionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "MetodoSeleccionId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["MetodoSeleccionId"] != nil {
		t.Error("Se esperaba MetodoSeleccionId nulo al omitirlo y se obtuvo", dato["MetodoSeleccionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["metodo_seleccion_id"]; valor != nil {
		t.Error("Se esperaba metodo_seleccion_id NULL en la base de datos al omitir MetodoSeleccionId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionMetodoSeleccionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionMetodoSeleccionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["MetodoSeleccionId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["MetodoSeleccionId"] != nil {
		t.Error("Se esperaba MetodoSeleccionId nulo al enviar null y se obtuvo", dato["MetodoSeleccionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["metodo_seleccion_id"]; valor != nil {
		t.Error("Se esperaba metodo_seleccion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionMetodoSeleccionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo NumeroNecesidad es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionNumeroNecesidadOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "NumeroNecesidad")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["NumeroNecesidad"] != nil {
		t.Error("Se esperaba NumeroNecesidad nulo al omitirlo y se obtuvo", dato["NumeroNecesidad"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["numero_necesidad"]; valor != nil {
		t.Error("Se esperaba numero_necesidad NULL en la base de datos al omitir NumeroNecesidad y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionNumeroNecesidadOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionNumeroNecesidadOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["NumeroNecesidad"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["NumeroNecesidad"] != nil {
		t.Error("Se esperaba NumeroNecesidad nulo al enviar null y se obtuvo", dato["NumeroNecesidad"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["numero_necesidad"]; valor != nil {
		t.Error("Se esperaba numero_necesidad NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionNumeroNecesidadOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo DependenciaDestinoId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionDependenciaDestinoIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "DependenciaDestinoId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["DependenciaDestinoId"] != nil {
		t.Error("Se esperaba DependenciaDestinoId nulo al omitirlo y se obtuvo", dato["DependenciaDestinoId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["dependencia_destino_id"]; valor != nil {
		t.Error("Se esperaba dependencia_destino_id NULL en la base de datos al omitir DependenciaDestinoId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionDependenciaDestinoIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionDependenciaDestinoIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["DependenciaDestinoId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["DependenciaDestinoId"] != nil {
		t.Error("Se esperaba DependenciaDestinoId nulo al enviar null y se obtuvo", dato["DependenciaDestinoId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["dependencia_destino_id"]; valor != nil {
		t.Error("Se esperaba dependencia_destino_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionDependenciaDestinoIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo TipoContratoId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionTipoContratoIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "TipoContratoId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["TipoContratoId"] != nil {
		t.Error("Se esperaba TipoContratoId nulo al omitirlo y se obtuvo", dato["TipoContratoId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["tipo_contrato_id"]; valor != nil {
		t.Error("Se esperaba tipo_contrato_id NULL en la base de datos al omitir TipoContratoId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionTipoContratoIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionTipoContratoIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["TipoContratoId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["TipoContratoId"] != nil {
		t.Error("Se esperaba TipoContratoId nulo al enviar null y se obtuvo", dato["TipoContratoId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["tipo_contrato_id"]; valor != nil {
		t.Error("Se esperaba tipo_contrato_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionTipoContratoIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo CriterioSeleccion es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionCriterioSeleccionOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "CriterioSeleccion")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["CriterioSeleccion"] != nil {
		t.Error("Se esperaba CriterioSeleccion nulo al omitirlo y se obtuvo", dato["CriterioSeleccion"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["criterio_seleccion"]; valor != nil {
		t.Error("Se esperaba criterio_seleccion NULL en la base de datos al omitir CriterioSeleccion y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionCriterioSeleccionOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionCriterioSeleccionOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["CriterioSeleccion"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["CriterioSeleccion"] != nil {
		t.Error("Se esperaba CriterioSeleccion nulo al enviar null y se obtuvo", dato["CriterioSeleccion"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["criterio_seleccion"]; valor != nil {
		t.Error("Se esperaba criterio_seleccion NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionCriterioSeleccionOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo PlazoEjecucion es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionPlazoEjecucionOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "PlazoEjecucion")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["PlazoEjecucion"] != nil {
		t.Error("Se esperaba PlazoEjecucion nulo al omitirlo y se obtuvo", dato["PlazoEjecucion"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["plazo_ejecucion"]; valor != nil {
		t.Error("Se esperaba plazo_ejecucion NULL en la base de datos al omitir PlazoEjecucion y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionPlazoEjecucionOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionPlazoEjecucionOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["PlazoEjecucion"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["PlazoEjecucion"] != nil {
		t.Error("Se esperaba PlazoEjecucion nulo al enviar null y se obtuvo", dato["PlazoEjecucion"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["plazo_ejecucion"]; valor != nil {
		t.Error("Se esperaba plazo_ejecucion NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionPlazoEjecucionOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioCreacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionUsuarioCreacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioCreacionId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al omitirlo y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al omitir UsuarioCreacionId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionUsuarioCreacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionUsuarioCreacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["UsuarioCreacionId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["UsuarioCreacionId"] != nil {
		t.Error("Se esperaba UsuarioCreacionId nulo al enviar null y se obtuvo", dato["UsuarioCreacionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["usuario_creacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_creacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionUsuarioCreacionIdOpcionalNulo Finalizado Correctamente (OK)")
}

// El campo UsuarioModificacionId es opcional: si se omite del payload, o se envía null, el
// servicio lo devuelve como null y la base de datos lo guarda como NULL.
func TestHistMstSolicitudCotizacionUsuarioModificacionIdOpcionalOmitido(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	delete(cuerpo, "UsuarioModificacionId")
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al omitirlo y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al omitir UsuarioModificacionId y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionUsuarioModificacionIdOpcionalOmitido Finalizado Correctamente (OK)")
}

func TestHistMstSolicitudCotizacionUsuarioModificacionIdOpcionalNulo(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	cuerpo := cuerpoPostHistMstSolicitudCotizacion(t)
	cuerpo["UsuarioModificacionId"] = nil
	id := helpers.CrearPorPost(t, rutaHistMstSolicitudCotizacion, tablaHistMstSolicitudCotizacion, cuerpo)
	if dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, id); dato["UsuarioModificacionId"] != nil {
		t.Error("Se esperaba UsuarioModificacionId nulo al enviar null y se obtuvo", dato["UsuarioModificacionId"])
	}
	if valor := helpers.Fila(t, tablaHistMstSolicitudCotizacion, id)["usuario_modificacion_id"]; valor != nil {
		t.Error("Se esperaba usuario_modificacion_id NULL en la base de datos al enviar null y se obtuvo", valor)
	}
	t.Log("TestHistMstSolicitudCotizacionUsuarioModificacionIdOpcionalNulo Finalizado Correctamente (OK)")
}
