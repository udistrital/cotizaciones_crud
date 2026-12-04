// Command corregir_paginacion aplica al GetAll de los controladores de bee la paginación
// validada (grupo 3 del plan de correcciones del CRUD de cotizaciones):
//
//   - limit y offset no válidos (no enteros, limit u offset negativos) responden 400 en JSON
//     sin consultar la base de datos.
//   - Sin limit ni offset se usan 10 y 0.
//   - limit=0 significa sin límite. La ORM trata 0 como valor por defecto, así que el
//     controlador lo traduce a -1.
//
// El script crea controllers/paginacion.go con parsearPaginacion, que comparten todos los
// controladores, y reemplaza en cada GetAll la lectura directa de limit y offset.
//
// Uso (desde la raíz del proyecto):
//
//	go run ./scripts/corregir_paginacion [raiz]
//
// Un GetAll que no tiene la forma que genera bee se omite con advertencia y se corrige a
// mano. Ejecutarlo sobre código ya corregido no cambia nada.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	marcaAplicado      = "parsearPaginacion(&c.Controller)"
	declaracionesBeego = "\tvar limit int64 = 10\n\tvar offset int64\n"
	bloqueBeego        = "\t// limit: 10 (default is 10)\n" +
		"\tif v, err := c.GetInt64(\"limit\"); err == nil {\n" +
		"\t\tlimit = v\n" +
		"\t}\n" +
		"\t// offset: 0 (default is 0)\n" +
		"\tif v, err := c.GetInt64(\"offset\"); err == nil {\n" +
		"\t\toffset = v\n" +
		"\t}\n"
	bloqueCorregido = "\t// limit y offset: valores no válidos responden 400; limit=0 significa sin límite\n" +
		"\tlimit, offset, errPaginacion := parsearPaginacion(&c.Controller)\n" +
		"\tif errPaginacion != nil {\n" +
		"\t\tc.Ctx.Output.SetStatus(400)\n" +
		"\t\tc.Data[\"json\"] = map[string]interface{}{\"Success\": false, \"Status\": \"400\", \"Message\": \"Error service GetAll: invalid limit or offset parameter. limit and offset must be integers; limit 0 means no limit\", \"Data\": nil}\n" +
		"\t\tc.ServeJSON()\n" +
		"\t\treturn\n" +
		"\t}\n"
	archivoPaginacion   = "paginacion.go"
	contenidoPaginacion = `package controllers

import (
	"errors"
	"strconv"

	beego "github.com/beego/beego/v2/server/web"
)

// ErrPaginacionInvalida indica que limit u offset de la consulta no son válidos.
var ErrPaginacionInvalida = errors.New("paginación inválida")

// parsearPaginacion lee limit y offset de la consulta. Sin valor usa 10 y 0. limit=0
// significa sin límite y se devuelve como -1, porque la ORM trata 0 como valor por
// defecto. Un valor que no es entero, un limit negativo o un offset negativo devuelven
// ErrPaginacionInvalida.
func parsearPaginacion(c *beego.Controller) (limit, offset int64, err error) {
	limit = 10
	if v := c.GetString("limit"); v != "" {
		n, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || n < 0 {
			return 0, 0, ErrPaginacionInvalida
		}
		if n == 0 {
			n = -1
		}
		limit = n
	}
	if v := c.GetString("offset"); v != "" {
		n, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || n < 0 {
			return 0, 0, ErrPaginacionInvalida
		}
		offset = n
	}
	return limit, offset, nil
}
`
)

// corregirControlador reemplaza la lectura directa de limit y offset por parsearPaginacion.
// Devuelve el código transformado y si el GetAll tiene la forma que se reconoce.
func corregirControlador(src string) (string, bool) {
	if strings.Contains(src, marcaAplicado) || !strings.Contains(src, "GetInt64(\"limit\")") {
		return src, true
	}
	if strings.Count(src, declaracionesBeego) != 1 || strings.Count(src, bloqueBeego) != 1 {
		return src, false
	}
	src = strings.Replace(src, declaracionesBeego, "", 1)
	return strings.Replace(src, bloqueBeego, bloqueCorregido, 1), true
}

// corregirRaiz aplica el script a los controladores de raiz y crea paginacion.go si no
// existe. Las advertencias se entregan a advertir y no detienen la ejecución.
func corregirRaiz(raiz string, advertir func(string, ...interface{})) error {
	controladores, err := filepath.Glob(filepath.Join(raiz, "controllers", "*.go"))
	if err != nil {
		return err
	}
	for _, ruta := range controladores {
		if strings.HasSuffix(ruta, "_test.go") || filepath.Base(ruta) == archivoPaginacion {
			continue
		}
		original, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		nuevo, reconocido := corregirControlador(string(original))
		if !reconocido {
			advertir("%s: GetAll con paginación no reconocida; se omite y se corrige a mano", ruta)
			continue
		}
		if nuevo != string(original) {
			if err := os.WriteFile(ruta, []byte(nuevo), 0o644); err != nil {
				return err
			}
		}
	}
	destino := filepath.Join(raiz, "controllers", archivoPaginacion)
	if _, err := os.Stat(destino); os.IsNotExist(err) {
		return os.WriteFile(destino, []byte(contenidoPaginacion), 0o644)
	}
	return nil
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
		fmt.Fprintln(os.Stderr, "corregir_paginacion:", err)
		os.Exit(1)
	}
	fmt.Println("Paginación de GetAll corregida")
}
