// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de la capa de modelo de los filtros de GetAllSolicitudCotizacionActividadEconomica, sin base de datos.

// Un campo que no existe en el modelo se rechaza con ErrFiltroInvalido sin consultar la base.
func TestSolicitudCotizacionActividadEconomicaGetAllFiltroInexistente(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	err := helpers.LlamarSinPanico(t, func() error {
		_, _, err := models.GetAllSolicitudCotizacionActividadEconomica(map[string]string{"CampoInexistente": "1"}, nil, nil, nil, 0, 10)
		return err
	})
	helpers.VerificarErrorFiltroInvalido(t, err)
	helpers.VerificarSinConsulta(t)
}

// Un valor sin | produce la condición de igualdad de siempre.
func TestSolicitudCotizacionActividadEconomicaGetAllFiltroSinPipe(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllSolicitudCotizacionActividadEconomica(map[string]string{"Id": "1"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba un filtro sin | sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "WHERE T0.\"id\" = $1")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 1)
}

// Id__in con dos valores separados por | produce IN con dos argumentos.
func TestSolicitudCotizacionActividadEconomicaGetAllFiltroIn(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllSolicitudCotizacionActividadEconomica(map[string]string{"Id__in": "1|2"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba Id__in con dos valores sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "IN (")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 2)
}
