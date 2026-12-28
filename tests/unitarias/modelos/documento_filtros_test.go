// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de la capa de modelo de los filtros de GetAllDocumento, sin base de datos.

// Un campo que no existe en el modelo se rechaza con ErrFiltroInvalido sin consultar la base.
func TestDocumentoGetAllFiltroInexistente(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	err := helpers.LlamarSinPanico(t, func() error {
		_, _, err := models.GetAllDocumento(map[string]string{"CampoInexistente": "1"}, nil, nil, nil, 0, 10)
		return err
	})
	helpers.VerificarErrorFiltroInvalido(t, err)
	helpers.VerificarSinConsulta(t)
}

// Un valor sin | produce la condición de igualdad de siempre.
func TestDocumentoGetAllFiltroSinPipe(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllDocumento(map[string]string{"Id": "1"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba un filtro sin | sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "WHERE T0.\"id\" = $1")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 1)
}

// Id__in con dos valores separados por | produce IN con dos argumentos.
func TestDocumentoGetAllFiltroIn(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllDocumento(map[string]string{"Id__in": "1|2"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba Id__in con dos valores sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "IN (")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 2)
}

// __icontains con | en el valor produce un OR entre dos condiciones LIKE.
func TestDocumentoGetAllFiltroOr(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllDocumento(map[string]string{"Enlace__icontains": "verif|hola"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba __icontains con | sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, " OR ")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 2)
}

// \| dentro de un valor es un | literal: no separa valores.
func TestDocumentoGetAllFiltroEscape(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllDocumento(map[string]string{"Enlace__icontains": "a\\|b"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba __icontains con \\| sin error y se obtuvo:", err)
	}
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 1)
	helpers.VerificarIgual(t, "Valor con | literal", helpers.UltimaSentencia().Args[0], "%a|b%")
}

// Varias claves se combinan con AND.
func TestDocumentoGetAllFiltroAnd(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllDocumento(map[string]string{"Id": "1", "Enlace__icontains": "x"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba un filtro compuesto sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, " AND ")
}

// Pruebas adicionales para campos de texto opcionales.
func TestDocumentoGetAllFiltroOrOpcional(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllDocumento(map[string]string{"Nombre__icontains": "verif|hola"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba __icontains opcional con | sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, " OR ")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 2)
}

func TestDocumentoGetAllFiltroEscapeOpcional(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllDocumento(map[string]string{"Nombre__icontains": "a\\|b"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba __icontains opcional con \\| sin error y se obtuvo:", err)
	}
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 1)
	helpers.VerificarIgual(t, "Valor con | literal", helpers.UltimaSentencia().Args[0], "%a|b%")
}

func TestDocumentoGetAllFiltroAndOpcional(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAllDocumento(map[string]string{"Id": "1", "Nombre__icontains": "x"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba filtro compuesto opcional sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, " AND ")
}
