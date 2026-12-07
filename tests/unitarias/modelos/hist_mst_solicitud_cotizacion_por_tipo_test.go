// Pruebas unitarias de la capa de modelo del listado por tipo de bien o servicio de
// HistMstSolicitudCotizacion, sin base de datos. Escritas a mano: el generador
// scripts/generar_pruebas no produce este archivo.

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// La clase de un valor distinto de BIEN, SERVICIO o MIXTO se rechaza sin consultar la base.
func TestHistMstSolicitudCotizacionPorTipoTipoInvalido(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	err := helpers.LlamarSinPanico(t, func() error {
		_, _, err := models.GetAllHistMstSolicitudCotizacionPorTipo("OTRO", []int64{1}, []int64{2}, 0, 10)
		return err
	})
	if err != models.ErrTipoInvalido {
		t.Fatal("Se esperaba ErrTipoInvalido y se obtuvo:", err)
	}
	helpers.VerificarSinConsulta(t)
}

// BIEN usa bool_and sobre la lista de tipos de bien: todos los detalles deben pertenecer a ella.
func TestHistMstSolicitudCotizacionPorTipoBienUsaBoolAndConListaDeBienes(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllHistMstSolicitudCotizacionPorTipo("BIEN", []int64{1}, []int64{2}, 0, 10); err != nil {
		t.Fatal("Se esperaba BIEN sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "bool_and(d.tipo_bien_servicio_id = ANY(")
	helpers.VerificarSQLAusente(t, "bool_or(")
	args := helpers.UltimaSentencia().Args
	if len(args) == 0 {
		t.Fatal("La sentencia no recibió la lista de bienes como argumento")
	}
	helpers.VerificarIgual(t, "Primer argumento (lista de bienes)", args[0], "{1}")
}

// SERVICIO usa bool_and sobre la lista de tipos de servicio, no sobre la de bienes.
func TestHistMstSolicitudCotizacionPorTipoServicioUsaBoolAndConListaDeServicios(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllHistMstSolicitudCotizacionPorTipo("SERVICIO", []int64{1}, []int64{2}, 0, 10); err != nil {
		t.Fatal("Se esperaba SERVICIO sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "bool_and(d.tipo_bien_servicio_id = ANY(")
	args := helpers.UltimaSentencia().Args
	if len(args) == 0 {
		t.Fatal("La sentencia no recibió la lista de servicios como argumento")
	}
	helpers.VerificarIgual(t, "Primer argumento (lista de servicios)", args[0], "{2}")
}

// MIXTO cuenta los tipos distintos de la solicitud y no usa las listas de configuración.
func TestHistMstSolicitudCotizacionPorTipoMixtoCuentaTiposDistintos(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllHistMstSolicitudCotizacionPorTipo("MIXTO", []int64{1}, []int64{2}, 0, 10); err != nil {
		t.Fatal("Se esperaba MIXTO sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "HAVING COUNT(DISTINCT d.tipo_bien_servicio_id) >= 2")
	helpers.VerificarSQLAusente(t, "ANY(")
}

// Las tres clases filtran por versión vigente del maestro y por actividad de la relación
// y del detalle. Los detalles no vigentes o inactivos no cuentan para la clase.
func TestHistMstSolicitudCotizacionPorTipoFiltraVersionYActividadEnTodasLasClases(t *testing.T) {
	for _, tipo := range []string{"BIEN", "SERVICIO", "MIXTO"} {
		helpers.LimpiarSentencia()
		helpers.DefinirFilas(map[string]interface{}{"id": 1})
		if _, _, err := models.GetAllHistMstSolicitudCotizacionPorTipo(tipo, []int64{1}, []int64{2}, 0, 10); err != nil {
			t.Fatal("Se esperaba", tipo, "sin error y se obtuvo:", err)
		}
		for _, fragmento := range []string{"m.registro_actual = true", "r.activo = true", "d.registro_actual = true", "d.activo = true"} {
			helpers.VerificarSQL(t, fragmento)
		}
	}
}

// Una solicitud aparece una sola vez aunque tenga varios detalles del mismo tipo.
func TestHistMstSolicitudCotizacionPorTipoAgrupaPorMaestro(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllHistMstSolicitudCotizacionPorTipo("BIEN", []int64{1}, []int64{2}, 0, 10); err != nil {
		t.Fatal("Se esperaba BIEN sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "GROUP BY m.id")
}

// El listado sale ordenado por Id descendente y pagina con LIMIT y OFFSET enlazados.
func TestHistMstSolicitudCotizacionPorTipoOrdenaYPagina(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllHistMstSolicitudCotizacionPorTipo("BIEN", []int64{1}, []int64{2}, 20, 5); err != nil {
		t.Fatal("Se esperaba BIEN sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "ORDER BY m.id DESC")
	helpers.VerificarSQL(t, "LIMIT $")
	args := helpers.UltimaSentencia().Args
	if len(args) < 2 {
		t.Fatal("La sentencia debe enlazar LIMIT y OFFSET como argumentos")
	}
	helpers.VerificarIgual(t, "Limit enlazado", args[len(args)-2], int64(5))
	helpers.VerificarIgual(t, "Offset enlazado", args[len(args)-1], int64(20))
}

// Total cuenta las solicitudes del filtro, no las filas de la página.
func TestHistMstSolicitudCotizacionPorTipoTotalCuentaElFiltro(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(
		map[string]interface{}{"id": 3},
		map[string]interface{}{"id": 2},
		map[string]interface{}{"id": 1},
	)
	var total int64
	err := helpers.LlamarSinPanico(t, func() error {
		var err error
		_, total, err = models.GetAllHistMstSolicitudCotizacionPorTipo("BIEN", []int64{1}, []int64{2}, 0, 10)
		return err
	})
	if err != nil {
		t.Fatal("Se esperaba BIEN sin error y se obtuvo:", err)
	}
	helpers.VerificarIgual(t, "Total", total, int64(3))
}

// ParsearIdsTipo convierte la lista separada por comas en IDs positivos y tolera espacios.
func TestParsearIdsTipoListaValida(t *testing.T) {
	ids, err := models.ParsearIdsTipo(" 1, 2 ,3 ")
	if err != nil {
		t.Fatal("Se esperaba una lista válida sin error y se obtuvo:", err)
	}
	if len(ids) != 3 {
		t.Fatal("Se esperaban 3 IDs y se obtuvieron:", len(ids))
	}
	helpers.VerificarIgual(t, "Primer ID", ids[0], int64(1))
	helpers.VerificarIgual(t, "Tercer ID", ids[2], int64(3))
}

// Un valor vacío es una lista sin IDs; no es un error.
func TestParsearIdsTipoVacioEsListaVacia(t *testing.T) {
	ids, err := models.ParsearIdsTipo("")
	if err != nil {
		t.Fatal("Se esperaba un valor vacío sin error y se obtuvo:", err)
	}
	helpers.VerificarIgual(t, "Cantidad de IDs", len(ids), 0)
}

// Un elemento que no es entero positivo es un error de configuración.
func TestParsearIdsTipoNoValidoEsError(t *testing.T) {
	for _, valor := range []string{"1,a", "0", "-1", "1.5"} {
		if _, err := models.ParsearIdsTipo(valor); err == nil {
			t.Errorf("Se esperaba error para %q y no hubo", valor)
		}
	}
}
