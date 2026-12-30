// Pruebas de la capa de modelo del listado de versiones de solicitud
// (models.ListadoVersionesSolicitud), sin base de datos: todos los valores de
// la petición viajan como argumentos enlazados y la sentencia usa una lista
// cerrada de modos, visibilidades y orden (tarea 2.5 del plan de la issue 107).

package modelos

import (
	"database/sql/driver"
	"strings"
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Estados de prueba para el listado: sin relación con los de la base.
const (
	estadoModListadoPrueba    = 9101
	estadoRevListadoPrueba    = 9102
	estadoActualListadoPrueba = 9103
)

// paramsListadoComplejos retorna parámetros válidos del modo prioritaria con
// todos los filtros opcionales activos, para inspeccionar la sentencia.
func paramsListadoComplejos() models.ListadoVersionesParams {
	busqueda := "texto literal"
	return models.ListadoVersionesParams{
		Modo:                models.ModoPrioritaria,
		Visibilidad:         models.VisibilidadSolicitante,
		TerceroId:           1,
		EstadoModificandoId: estadoModListadoPrueba,
		EstadoRevisionId:    estadoRevListadoPrueba,
		Vigencia:            helpers.Ptr(int16(2031)),
		UnidadEjecutoraId:   helpers.Ptr(77101),
		TipoBienServicioId:  helpers.Ptr(77202),
		Busqueda:            &busqueda,
		Pagina:              0,
		Tamanio:             10,
	}
}

// Todos los valores de la petición viajan como argumentos enlazados y en el
// orden textual de los marcadores: la sentencia no contiene los literales de
// los filtros ni el texto de búsqueda.
func TestListadoVersionesParametrosEnlazados(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas()
	if _, _, err := models.ListadoVersionesSolicitud(paramsListadoComplejos()); err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	s := helpers.UltimaSentencia()
	if !strings.HasPrefix(s.SQL, "SELECT ") {
		t.Errorf("La sentencia debe empezar por SELECT y empezó: %s", s.SQL)
	}
	for _, literal := range []string{"2031", "77101", "77202", "texto literal"} {
		if strings.Contains(s.SQL, literal) {
			t.Errorf("La sentencia contiene el literal %q en lugar de un parámetro: %s", literal, s.SQL)
		}
	}
	if marcas := strings.Count(s.SQL, "$"); marcas != len(s.Args) {
		t.Errorf("Se esperaba un número de marcas igual a los %d argumentos y la sentencia tiene %d: %s", len(s.Args), marcas, s.SQL)
	}
	// Orden textual: candidatas (prioridad y estados), alcance (vigencia y
	// solicitante), filtros sobre la versión elegida; después la detección de
	// conflictos; otra vez el conjunto final; por último límite y desplazamiento.
	esperados := []driver.Value{
		int64(estadoModListadoPrueba), int64(estadoRevListadoPrueba),
		int64(estadoModListadoPrueba), int64(estadoRevListadoPrueba),
		int64(2031), int64(1),
		int64(77101), int64(77202), "texto literal",
		int64(estadoModListadoPrueba), int64(estadoRevListadoPrueba),
		int64(2031), int64(1),
		int64(estadoModListadoPrueba), int64(estadoRevListadoPrueba),
		int64(estadoModListadoPrueba), int64(estadoRevListadoPrueba),
		int64(2031), int64(1),
		int64(77101), int64(77202), "texto literal",
		int64(10), int64(0),
	}
	helpers.VerificarIgual(t, "argumentos de la sentencia", s.Args, esperados)
}

// En modo estados los Ids recibidos se enlazan como parámetros del IN y la
// paginación viaja como límite y desplazamiento al final.
func TestListadoVersionesEstadosComoParametros(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas()
	params := models.ListadoVersionesParams{
		Modo:        models.ModoEstados,
		Visibilidad: models.VisibilidadSolicitante,
		TerceroId:   1,
		Estados:     []int{estadoModListadoPrueba, estadoActualListadoPrueba},
		Vigencia:    helpers.Ptr(int16(2031)),
		Pagina:      2,
		Tamanio:     10,
	}
	if _, _, err := models.ListadoVersionesSolicitud(params); err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	s := helpers.UltimaSentencia()
	if !strings.Contains(s.SQL, "estado_id IN ($1, $2)") {
		t.Errorf("Se esperaba un IN parametrizado ($1, $2) y se obtuvo: %s", s.SQL)
	}
	if marcas := strings.Count(s.SQL, "$"); marcas != len(s.Args) {
		t.Errorf("Se esperaba un número de marcas igual a los %d argumentos y la sentencia tiene %d: %s", len(s.Args), marcas, s.SQL)
	}
	// Estados y alcance dos veces (Total y página) y al final límite y
	// desplazamiento: pagina 2 con tamanio 10 es desplazamiento 20.
	esperados := []driver.Value{
		int64(estadoModListadoPrueba), int64(estadoActualListadoPrueba),
		int64(2031), int64(1),
		int64(estadoModListadoPrueba), int64(estadoActualListadoPrueba),
		int64(2031), int64(1),
		int64(10), int64(20),
	}
	helpers.VerificarIgual(t, "argumentos de la sentencia", s.Args, esperados)
}

// El texto de búsqueda es un literal: una cadena con sintaxis de filtro no
// aparece en la sentencia y viaja como argumento.
func TestListadoVersionesBusquedaLiteral(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas()
	params := paramsListadoComplejos()
	inyectado := "x' OR '1'='1 --"
	params.Busqueda = &inyectado
	if _, _, err := models.ListadoVersionesSolicitud(params); err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	s := helpers.UltimaSentencia()
	if strings.Contains(s.SQL, inyectado) {
		t.Errorf("La sentencia contiene el texto de búsqueda en lugar de un parámetro: %s", s.SQL)
	}
	encontrado := false
	for _, arg := range s.Args {
		if arg == inyectado {
			encontrado = true
		}
	}
	if !encontrado {
		t.Errorf("Se esperaba el texto de búsqueda entre los argumentos y se obtuvo: %v", s.Args)
	}
}

// Los modos, las visibilidades y la lista de estados son listas cerradas: un
// valor desconocido o una lista vacía producen error sin consultar la base.
func TestListadoVersionesListasCerradas(t *testing.T) {
	casos := []struct {
		nombre string
		params models.ListadoVersionesParams
	}{
		{
			nombre: "modo desconocido",
			params: models.ListadoVersionesParams{
				Modo:                "ordenar por id",
				Visibilidad:         models.VisibilidadSolicitante,
				TerceroId:           1,
				EstadoModificandoId: estadoModListadoPrueba,
				EstadoRevisionId:    estadoRevListadoPrueba,
				Tamanio:             10,
			},
		},
		{
			nombre: "visibilidad desconocida",
			params: models.ListadoVersionesParams{
				Modo:                models.ModoPrioritaria,
				Visibilidad:         "publica",
				TerceroId:           1,
				EstadoModificandoId: estadoModListadoPrueba,
				EstadoRevisionId:    estadoRevListadoPrueba,
				Tamanio:             10,
			},
		},
		{
			nombre: "modo estados sin estados",
			params: models.ListadoVersionesParams{
				Modo:        models.ModoEstados,
				Visibilidad: models.VisibilidadSolicitante,
				TerceroId:   1,
				Tamanio:     10,
			},
		},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas()
			if _, _, err := models.ListadoVersionesSolicitud(caso.params); err == nil {
				t.Error("Se esperaba un error por lista cerrada y la consulta se ejecutó")
			}
			helpers.VerificarSinConsulta(t)
		})
	}
}
