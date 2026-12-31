package integracion

import (
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

func TestHistMstSolicitudCotizacionFechaLimiteObservaciones(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	creado := helpers.CrearHistMstSolicitudCotizacion(t)
	ruta := rutaHistMstSolicitudCotizacion + "/" + strconv.Itoa(creado.Id)

	esperada := time.Date(2026, time.December, 15, 18, 30, 0, 0, time.UTC)
	fechaJSON := esperada.Format(time.RFC3339Nano)

	// Asignar y persistir una fecha con zona horaria mediante PUT.
	cuerpo := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	cuerpo["FechaLimiteObservaciones"] = fechaJSON

	helpers.VerificarExito(t,
		helpers.Peticion(http.MethodPut, ruta, helpers.JSON(t, cuerpo)),
		http.StatusOK,
	)

	verificarFecha := func(etiqueta string) {
		t.Helper()
		fila := helpers.Fila(t, tablaHistMstSolicitudCotizacion, creado.Id)
		valor, ok := fila["fecha_limite_observaciones"].(string)
		if !ok {
			t.Fatalf("%s: se esperaba fecha almacenada como texto y se obtuvo %#v", etiqueta, fila["fecha_limite_observaciones"])
		}
		obtenida, err := time.Parse(time.RFC3339Nano, valor)
		if err != nil {
			t.Fatalf("%s: no se pudo interpretar la fecha almacenada %q: %v", etiqueta, valor, err)
		}
		if !obtenida.Equal(esperada) {
			t.Errorf("%s: se esperaba %s y se obtuvo %s", etiqueta, esperada, obtenida)
		}
	}

	verificarFecha("Persistencia de fecha límite")

	// GET debe devolver el mismo instante.
	dato := helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, creado.Id)
	valorGET, ok := dato["FechaLimiteObservaciones"].(string)
	if !ok {
		t.Fatalf("GET: se esperaba FechaLimiteObservaciones como texto y se obtuvo %#v", dato["FechaLimiteObservaciones"])
	}
	obtenidaGET, err := time.Parse(time.RFC3339Nano, valorGET)
	if err != nil {
		t.Fatalf("GET: fecha inválida %q: %v", valorGET, err)
	}
	if !obtenidaGET.Equal(esperada) {
		t.Errorf("GET: se esperaba %s y se obtuvo %s", esperada, obtenidaGET)
	}

	// Omitir el campo en PUT debe conservar el valor almacenado.
	cuerpo = helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	delete(cuerpo, "FechaLimiteObservaciones")

	helpers.VerificarExito(t,
		helpers.Peticion(http.MethodPut, ruta, helpers.JSON(t, cuerpo)),
		http.StatusOK,
	)
	verificarFecha("Conservación al omitir el campo en PUT")

	// Enviar null debe limpiar el valor almacenado.
	cuerpo = helpers.ProbarGetOne(t, rutaHistMstSolicitudCotizacion, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	cuerpo["FechaLimiteObservaciones"] = nil

	helpers.VerificarExito(t,
		helpers.Peticion(http.MethodPut, ruta, helpers.JSON(t, cuerpo)),
		http.StatusOK,
	)

	fila := helpers.Fila(t, tablaHistMstSolicitudCotizacion, creado.Id)
	if fila["fecha_limite_observaciones"] != nil {
		t.Errorf("Se esperaba NULL después del PUT y se obtuvo %#v", fila["fecha_limite_observaciones"])
	}
}
