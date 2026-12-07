// Pruebas unitarias del controlador del listado por tipo de bien o servicio
// (/v1/hist_mst_solicitud_cotizacion/por-tipo), sin base de datos. Escritas a mano: el
// generador scripts/generar_pruebas no produce este archivo.

package controladores

import (
	"database/sql/driver"
	"math"
	"net/http"
	"testing"

	"github.com/lib/pq"
	"github.com/udistrital/cotizaciones_crud/controllers"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

const rutaPorTipoHistMstSolicitudCotizacion = "/v1/hist_mst_solicitud_cotizacion/por-tipo"

// configurarTiposPrueba fija las listas de bien y servicio de la prueba y restaura la
// lectura original al terminar.
func configurarTiposPrueba(t *testing.T, bien, servicio string) {
	t.Helper()
	original := controllers.LeerTiposBienServicio
	controllers.LeerTiposBienServicio = func() (string, string, error) { return bien, servicio, nil }
	t.Cleanup(func() { controllers.LeerTiposBienServicio = original })
}

// Un tipo válido responde 200 con el sobre estándar, la página y el Total del filtro.
func TestHistMstSolicitudCotizacionPorTipoRespuestaExito(t *testing.T) {
	configurarTiposPrueba(t, "1", "2")
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 7})
	r := helpers.VerificarExito(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo=BIEN", ""), http.StatusOK)
	helpers.VerificarIgual(t, "Total", r.TotalLista(t), 1)
	if n := len(r.Lista(t)); n != 1 {
		t.Fatal("Se esperaba una solicitud en la página y se obtuvieron:", n)
	}
}

// Un tipo vacío, desconocido o con espacios responde 400 sin consultar la base.
func TestHistMstSolicitudCotizacionPorTipoTipoInvalido(t *testing.T) {
	configurarTiposPrueba(t, "1", "2")
	for _, tipo := range []string{"", "OTRO", "BIEN2", "%20BIEN"} {
		t.Run("tipo="+tipo, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas(map[string]interface{}{"id": 1})
			helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo="+tipo, ""), http.StatusBadRequest)
			helpers.VerificarSinConsulta(t)
		})
	}
}

// El tipo se acepta en minúsculas y se normaliza a mayúsculas antes de consultar.
func TestHistMstSolicitudCotizacionPorTipoMinusculasNormalizadas(t *testing.T) {
	configurarTiposPrueba(t, "1", "2")
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarExito(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo=bien", ""), http.StatusOK)
	args := helpers.UltimaSentencia().Args
	if len(args) == 0 {
		t.Fatal("La sentencia no recibió la lista de bienes")
	}
	helpers.VerificarIgual(t, "Lista de bienes enviada", args[0], "{1}")
}

// limit y offset no enteros o negativos responden 400 sin consultar la base.
func TestHistMstSolicitudCotizacionPorTipoPaginacionInvalida(t *testing.T) {
	configurarTiposPrueba(t, "1", "2")
	for _, parametros := range []string{"limit=abc", "limit=-1", "limit=1.5", "offset=-1", "offset=abc"} {
		t.Run(parametros, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas(map[string]interface{}{"id": 1})
			helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo=BIEN&"+parametros, ""), http.StatusBadRequest)
			helpers.VerificarSinConsulta(t)
		})
	}
}

// Sin limit ni offset la página usa limit 10 y offset 0.
func TestHistMstSolicitudCotizacionPorTipoPaginacionPorDefecto(t *testing.T) {
	configurarTiposPrueba(t, "1", "2")
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarExito(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo=BIEN", ""), http.StatusOK)
	args := helpers.UltimaSentencia().Args
	if len(args) < 2 {
		t.Fatal("La sentencia debe enlazar LIMIT y OFFSET")
	}
	helpers.VerificarIgual(t, "Limit por defecto", args[len(args)-2], int64(10))
	helpers.VerificarIgual(t, "Offset por defecto", args[len(args)-1], int64(0))
}

// limit=0 significa sin límite: la sentencia recibe el máximo entero como límite, no 0.
func TestHistMstSolicitudCotizacionPorTipoLimitCeroSinLimite(t *testing.T) {
	configurarTiposPrueba(t, "1", "2")
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarExito(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo=BIEN&limit=0", ""), http.StatusOK)
	args := helpers.UltimaSentencia().Args
	if len(args) < 2 {
		t.Fatal("La sentencia debe enlazar LIMIT y OFFSET")
	}
	helpers.VerificarIgual(t, "Limit sin límite", args[len(args)-2], int64(math.MaxInt64))
}

// Una lista de configuración que no se puede leer responde 500 sin consultar la base.
func TestHistMstSolicitudCotizacionPorTipoConfiguracionNoLegible(t *testing.T) {
	original := controllers.LeerTiposBienServicio
	controllers.LeerTiposBienServicio = func() (string, string, error) { return "", "", driver.ErrBadConn }
	t.Cleanup(func() { controllers.LeerTiposBienServicio = original })
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo=BIEN", ""), http.StatusInternalServerError)
	helpers.VerificarSinConsulta(t)
}

// Un ID mal escrito en la configuración responde 500 sin consultar la base.
func TestHistMstSolicitudCotizacionPorTipoConfiguracionInvalida(t *testing.T) {
	configurarTiposPrueba(t, "1,a", "2")
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo=BIEN", ""), http.StatusInternalServerError)
	helpers.VerificarSinConsulta(t)
}

// Un fallo de conexión a la base responde 500 con el mensaje genérico de base no disponible.
func TestHistMstSolicitudCotizacionPorTipoBaseNoDisponible(t *testing.T) {
	configurarTiposPrueba(t, "1", "2")
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.SimularError("SELECT", &pq.Error{Code: "08006", Message: "connection failure"})
	r := helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPorTipoHistMstSolicitudCotizacion+"?tipo=BIEN", ""), http.StatusInternalServerError)
	if r.Message == "" {
		t.Error("Se esperaba un mensaje genérico de error y el campo Message está vacío")
	}
}
