package main

import (
	"path/filepath"
	"strings"
	"text/template"
)

// Pruebas de los filtros de GetAll (grupo 4 del plan de correcciones): un campo inexistente
// responde 400 sin consultar la base (D4); Id__in y __icontains aceptan varios valores
// separados por | (C5 y C6); \| es un | literal (D5); y un valor sin | produce la misma
// condición que antes.

// filtroDatos amplía Entidad con el nombre del primer campo de texto. Las pruebas de OR y de
// escape usan ese campo. Si la entidad no tiene campo de texto, Texto queda vacío y esas
// pruebas no se generan.
type filtroDatos struct {
	*Entidad
	Texto         string
	TextoOpcional string
}

// campoTextoFiltro devuelve el primer campo de texto que coincide con la
// nulabilidad solicitada, excluyendo llaves foráneas, UUID y campos de servicio.
func campoTextoFiltro(e *Entidad, opcional bool) string {
	for _, c := range e.Campos {
		if strings.TrimPrefix(c.Tipo, "*") == "string" &&
			c.Puntero == opcional &&
			c.Relacion == "" && !c.UUID && !camposServicio[c.Nombre] {
			return c.Nombre
		}
	}
	return ""
}

// plantillaFiltrosModelo emite las pruebas de la capa de modelo, sin base de datos.
var plantillaFiltrosModelo = template.Must(template.New("filtrosModelo").Parse(`
// Pruebas de la capa de modelo de los filtros de GetAll{{.Nombre}}, sin base de datos.

// Un campo que no existe en el modelo se rechaza con ErrFiltroInvalido sin consultar la base.
func Test{{.Nombre}}GetAllFiltroInexistente(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	err := helpers.LlamarSinPanico(t, func() error {
		_, _, err := models.GetAll{{.Nombre}}(map[string]string{"CampoInexistente": "1"}, nil, nil, nil, 0, 10)
		return err
	})
	helpers.VerificarErrorFiltroInvalido(t, err)
	helpers.VerificarSinConsulta(t)
}

// Un valor sin | produce la condición de igualdad de siempre.
func Test{{.Nombre}}GetAllFiltroSinPipe(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAll{{.Nombre}}(map[string]string{"Id": "1"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba un filtro sin | sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "WHERE T0.\"id\" = $1")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 1)
}

// Id__in con dos valores separados por | produce IN con dos argumentos.
func Test{{.Nombre}}GetAllFiltroIn(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAll{{.Nombre}}(map[string]string{"Id__in": "1|2"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba Id__in con dos valores sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, "IN (")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 2)
}
{{- if .Texto}}

// __icontains con | en el valor produce un OR entre dos condiciones LIKE.
func Test{{.Nombre}}GetAllFiltroOr(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAll{{.Nombre}}(map[string]string{"{{.Texto}}__icontains": "verif|hola"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba __icontains con | sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, " OR ")
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 2)
}

// \| dentro de un valor es un | literal: no separa valores.
func Test{{.Nombre}}GetAllFiltroEscape(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAll{{.Nombre}}(map[string]string{"{{.Texto}}__icontains": "a\\|b"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba __icontains con \\| sin error y se obtuvo:", err)
	}
	helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 1)
	helpers.VerificarIgual(t, "Valor con | literal", helpers.UltimaSentencia().Args[0], "%a|b%")
}

// Varias claves se combinan con AND.
func Test{{.Nombre}}GetAllFiltroAnd(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	if _, _, err := models.GetAll{{.Nombre}}(map[string]string{"Id": "1", "{{.Texto}}__icontains": "x"}, nil, nil, nil, 0, 10); err != nil {
		t.Fatal("Se esperaba un filtro compuesto sin error y se obtuvo:", err)
	}
	helpers.VerificarSQL(t, " AND ")
}

{{- end}}

{{- if .TextoOpcional}}

// Pruebas adicionales para campos de texto opcionales.
func Test{{.Nombre}}GetAllFiltroOrOpcional(t *testing.T) {
        helpers.LimpiarSentencia()
        helpers.DefinirFilas(map[string]interface{}{"id": 1})
        if _, _, err := models.GetAll{{.Nombre}}(map[string]string{"{{.TextoOpcional}}__icontains": "verif|hola"}, nil, nil, nil, 0, 10); err != nil {
                t.Fatal("Se esperaba __icontains opcional con | sin error y se obtuvo:", err)
        }
        helpers.VerificarSQL(t, " OR ")
        helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 2)
}

func Test{{.Nombre}}GetAllFiltroEscapeOpcional(t *testing.T) {
        helpers.LimpiarSentencia()
        helpers.DefinirFilas(map[string]interface{}{"id": 1})
        if _, _, err := models.GetAll{{.Nombre}}(map[string]string{"{{.TextoOpcional}}__icontains": "a\\|b"}, nil, nil, nil, 0, 10); err != nil {
                t.Fatal("Se esperaba __icontains opcional con \\| sin error y se obtuvo:", err)
        }
        helpers.VerificarIgual(t, "Argumentos de la sentencia", len(helpers.UltimaSentencia().Args), 1)
        helpers.VerificarIgual(t, "Valor con | literal", helpers.UltimaSentencia().Args[0], "%a|b%")
}

func Test{{.Nombre}}GetAllFiltroAndOpcional(t *testing.T) {
        helpers.LimpiarSentencia()
        helpers.DefinirFilas(map[string]interface{}{"id": 1})
        if _, _, err := models.GetAll{{.Nombre}}(map[string]string{"Id": "1", "{{.TextoOpcional}}__icontains": "x"}, nil, nil, nil, 0, 10); err != nil {
                t.Fatal("Se esperaba filtro compuesto opcional sin error y se obtuvo:", err)
        }
        helpers.VerificarSQL(t, " AND ")
}

{{- end}}
`))

// plantillaFiltrosControlador emite las pruebas de la capa de controlador, sin base de datos.
var plantillaFiltrosControlador = template.Must(template.New("filtrosControlador").Parse(`
// Pruebas de los filtros del GetAll de {{.Nombre}}Controller ({{.Ruta}}), sin base de datos.

const rutaFiltro{{.Nombre}} = "{{.Ruta}}"

// Un campo de filtro inexistente responde 400 en JSON sin consultar la base.
func Test{{.Nombre}}GetAllFiltroInexistente400(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaFiltro{{.Nombre}}+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
	helpers.VerificarSinConsulta(t)
}

// La documentación Swagger del query indica la sintaxis de | y de \|.
func Test{{.Nombre}}SwaggerFiltros(t *testing.T) {
	fuente, err := os.ReadFile("../../../controllers/{{.Archivo}}.go")
	if err != nil {
		t.Fatal("No se pudo leer el controlador:", err)
	}
	if !strings.Contains(string(fuente), "|") || !strings.Contains(string(fuente), "\\|") {
		t.Error("La documentación de @Param query debe indicar la sintaxis de | y de \\|")
	}
}
`))

// plantillaFiltrosIntegracion emite las pruebas de integración contra la base de datos.
var plantillaFiltrosIntegracion = template.Must(template.New("filtrosIntegracion").Parse(`
// Pruebas de integración de los filtros del GetAll de {{.Nombre}} contra la base de datos.

// Un campo de filtro inexistente responde 400 con la base real.
func Test{{.Nombre}}GetAllFiltroInexistente400Integracion(t *testing.T) {
        helpers.RequerirBaseDatos(t)
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, ruta{{.Nombre}}+"?query=CampoInexistente:1", ""), http.StatusBadRequest)
}

// Id__in con el Id creado y uno inexistente devuelve el registro creado.
func Test{{.Nombre}}GetAllFiltroInIntegracion(t *testing.T) {
        helpers.RequerirBaseDatos(t)
	creado := helpers.Crear{{.Nombre}}(t)
	lista := helpers.ConsultarGetAll(t, ruta{{.Nombre}}, fmt.Sprintf("query=Id__in:%d|%d", creado.Id, helpers.IdInexistente))
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("Id__in con dos valores debía incluir el registro creado")
	}
}
{{- if .Texto}}

// __icontains con | devuelve el registro creado si contiene cualquiera de los textos.
func Test{{.Nombre}}GetAllFiltroIcontainsOrIntegracion(t *testing.T) {
        helpers.RequerirBaseDatos(t)
	creado := helpers.Crear{{.Nombre}}(t)
	lista := helpers.ConsultarGetAll(t, ruta{{.Nombre}}, "query={{.Texto}}__icontains:zzzzzz|pru")
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("__icontains con | debía incluir el registro creado")
	}
}
{{- end}}

{{- if .TextoOpcional}}
func Test{{.Nombre}}GetAllFiltroIcontainsOrOpcionalIntegracion(t *testing.T) {
        helpers.RequerirBaseDatos(t)
        creado := helpers.Crear{{.Nombre}}(t)
        lista := helpers.ConsultarGetAll(t, ruta{{.Nombre}}, "query={{.TextoOpcional}}__icontains:zzzzzz|pru")
        if !helpers.ContieneId(lista, creado.Id) {
                t.Error("__icontains opcional con | debía incluir el registro creado")
        }
}
{{- end}}
`))

// generarFiltros escribe las pruebas de filtros de cada entidad en las tres capas.
func generarFiltros(lista []*Entidad) error {
	for _, e := range lista {
		datos := filtroDatos{Entidad: e, Texto: campoTextoFiltro(e, false), TextoOpcional: campoTextoFiltro(e, true)}
		if err := escribir(filepath.Join(dirUnitModelos, e.Archivo+"_filtros_test.go"), plantillaFiltrosModelo, datos); err != nil {
			return err
		}
		if err := escribir(filepath.Join(dirUnitControladores, e.Archivo+"_filtros_test.go"), plantillaFiltrosControlador, datos, `"os"`, `"strings"`); err != nil {
			return err
		}
		if err := escribir(filepath.Join(dirPruebas, e.Archivo+"_filtros_test.go"), plantillaFiltrosIntegracion, datos); err != nil {
			return err
		}
	}
	return nil
}
