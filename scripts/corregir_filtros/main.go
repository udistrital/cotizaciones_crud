// Command corregir_filtros aplica al código de bee los filtros validados de GetAll (grupo 4
// del plan de correcciones del CRUD de cotizaciones):
//
//   - Un campo de filtro que no existe en el modelo responde 400 en JSON, sin consultar la base.
//   - En Id__in, y en __contains e __icontains, los valores separados por | son varios valores
//     (IN, o OR entre condiciones). \| es un | literal.
//   - Un valor sin | produce la misma condición que antes.
//
// El script crea models/filtros.go con construirCondicion. En cada modelo reemplaza el bucle de
// filtros de GetAll por esa función, y en cada controlador agrega ErrFiltroInvalido al error 400
// y documenta la sintaxis de | en @Param query.
//
// Uso (desde la raíz del proyecto):
//
//	go run ./scripts/corregir_filtros [raiz]
//
// Un GetAll que no tiene el bucle que genera bee se omite con advertencia y se corrige a mano.
// Ejecutarlo sobre código ya corregido no cambia nada.
package main

import (
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// contenidoFiltros es models/filtros.go. Se mantiene en filtros.go.txt para que el código de
// construirCondicion sea un archivo Go normal y pueda compilarse en las pruebas del paquete.
//
//go:embed filtros.go.txt
var contenidoFiltros string

const (
	// bucleFiltros es el bucle que bee y las ediciones previas dejan en cada GetAll.
	bucleFiltros = "\t// query k=v\n" +
		"\tfor k, v := range query {\n" +
		"\t\t// rewrite dot-notation to Object__Attribute\n" +
		"\t\tk = strings.Replace(k, \".\", \"__\", -1)\n" +
		"\t\tif strings.Contains(k, \"isnull\") {\n" +
		"\t\t\tqs = qs.Filter(k, (v == \"true\" || v == \"1\"))\n" +
		"\t\t} else {\n" +
		"\t\t\tqs = qs.Filter(k, v)\n" +
		"\t\t}\n" +
		"\t}\n"
	// bucleCorregido reemplaza el bucle de filtros.
	bucleCorregido = "\t// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los\n" +
		"\t// valores con | se separan en construirCondicion\n" +
		"\tcond, err := construirCondicion(reflect.TypeOf(%s{}), query)\n" +
		"\tif err != nil {\n" +
		"\t\treturn nil, 0, err\n" +
		"\t}\n" +
		"\tqs = qs.SetCond(cond)\n"
	// marcaCondicion identifica un modelo que ya usa construirCondicion.
	marcaCondicion = "construirCondicion(reflect.TypeOf("

	// condicionError es el bloque de error que genera bee en GetAll.
	condicionErrorOriginal  = "\t\tif errors.Is(err, models.ErrSortInvalido) {\n\t\t\tc.Data[\"message\"] = \"Error service GetAll: The request contains an invalid sortby or order parameter\""
	condicionErrorCorregida = "\t\tif errors.Is(err, models.ErrSortInvalido) || errors.Is(err, models.ErrFiltroInvalido) {\n\t\t\tc.Data[\"message\"] = \"Error service GetAll: The request contains an invalid sortby, order or query parameter\""
	paramQueryOriginal      = "// @Param\tquery\tquery\tstring\tfalse\t\"Filter. e.g. col1:v1,col2:v2 ...\""
	paramQueryCorregido     = "// @Param\tquery\tquery\tstring\tfalse\t\"Filter. e.g. col1:v1,col2:v2 ... Varios valores con |, e.g. Id__in:1|2 o campo__icontains:a|b. Un | literal se escribe \\|\""
)

var (
	// reGetAll captura el nombre del modelo de la función GetAll<Modelo>.
	reGetAll = regexp.MustCompile(`func GetAll(\w+)\(`)
	// reGetAllControlador detecta el método GetAll de un controlador.
	reGetAllControlador = regexp.MustCompile(`GetAll\(\) \{`)
	// reImportStrings detecta el import de strings en un archivo de modelo.
	reImportStrings = regexp.MustCompile("(?m)^\t\"strings\"\n")
)

// corregirModelo reemplaza el bucle de filtros de GetAll por construirCondicion. Devuelve el
// código transformado y si el archivo tiene la forma que se reconoce.
func corregirModelo(src string) (string, bool) {
	if !strings.Contains(src, "func GetAll") {
		return src, true
	}
	if strings.Contains(src, marcaCondicion) {
		return src, true
	}
	coincide := reGetAll.FindStringSubmatch(src)
	if coincide == nil || strings.Count(src, bucleFiltros) != 1 {
		return src, false
	}
	nuevo := strings.Replace(src, bucleFiltros, fmt.Sprintf(bucleCorregido, coincide[1]), 1)
	// El bucle usaba strings.Replace y strings.Contains. Si ya no quedan usos, se quita el import.
	if !strings.Contains(strings.Replace(nuevo, "\"strings\"", "", 1), "strings.") {
		nuevo = reImportStrings.ReplaceAllString(nuevo, "")
	}
	return nuevo, true
}

// corregirControlador agrega ErrFiltroInvalido al error 400 de GetAll y documenta la sintaxis de
// | en @Param query. Devuelve el código transformado y si el archivo tiene la forma reconocida.
func corregirControlador(src string) (string, bool) {
	if !reGetAllControlador.MatchString(src) {
		return src, true
	}
	if strings.Contains(src, "models.ErrFiltroInvalido") {
		return src, true
	}
	if strings.Count(src, condicionErrorOriginal) != 1 || strings.Count(src, paramQueryOriginal) != 1 {
		return src, false
	}
	src = strings.Replace(src, condicionErrorOriginal, condicionErrorCorregida, 1)
	return strings.Replace(src, paramQueryOriginal, paramQueryCorregido, 1), true
}

// corregirRaiz aplica el script a los modelos y controladores de raiz, y crea models/filtros.go
// si no existe. Las advertencias se entregan a advertir y no detienen la ejecución.
func corregirRaiz(raiz string, advertir func(string, ...interface{})) error {
	modelos, err := filepath.Glob(filepath.Join(raiz, "models", "*.go"))
	if err != nil {
		return err
	}
	for _, ruta := range modelos {
		if strings.HasSuffix(ruta, "_test.go") || filepath.Base(ruta) == "filtros.go" {
			continue
		}
		if err := transformar(ruta, corregirModelo, advertir); err != nil {
			return err
		}
	}
	controladores, err := filepath.Glob(filepath.Join(raiz, "controllers", "*.go"))
	if err != nil {
		return err
	}
	for _, ruta := range controladores {
		if strings.HasSuffix(ruta, "_test.go") {
			continue
		}
		if err := transformar(ruta, corregirControlador, advertir); err != nil {
			return err
		}
	}
	destino := filepath.Join(raiz, "models", "filtros.go")
	if _, err := os.Stat(destino); os.IsNotExist(err) {
		return os.WriteFile(destino, []byte(contenidoFiltros), 0o644)
	}
	return nil
}

// transformar aplica la transformación a un archivo y lo escribe solo si cambia.
func transformar(ruta string, f func(string) (string, bool), advertir func(string, ...interface{})) error {
	original, err := os.ReadFile(ruta)
	if err != nil {
		return err
	}
	nuevo, reconocido := f(string(original))
	if !reconocido {
		advertir("%s: patrón no reconocido; se omite y se corrige a mano", ruta)
		return nil
	}
	if nuevo == string(original) {
		return nil
	}
	return os.WriteFile(ruta, []byte(nuevo), 0o644)
}

func main() {
	raiz := "."
	if len(os.Args) > 1 {
		raiz = os.Args[1]
	}
	advertir := func(formato string, args ...interface{}) {
		fmt.Fprintf(os.Stderr, "ADVERTENCIA: "+formato+"\n", args...)
	}
	if err := corregirRaiz(raiz, advertir); err != nil {
		fmt.Fprintln(os.Stderr, "corregir_filtros:", err)
		os.Exit(1)
	}
	fmt.Println("Filtros de GetAll corregidos")
}
