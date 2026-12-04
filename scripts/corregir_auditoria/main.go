// Command corregir_auditoria aplica al código de bee los cambios de auditoría del PUT:
//
//   - usuario_creacion_id sale de las columnas por defecto de Update<Modelo>ById. Solo se
//     asigna cuando el registro almacenado tiene null y el modelo trae un valor (D1). Con
//     valor almacenado no cambia (D2).
//   - El PUT del controlador toma como base el registro almacenado, de modo que los campos
//     que el cuerpo omite (activo, usuario_modificacion_id) conservan su valor (D3), y
//     usuario_creacion_id con valor no se cambia.
//
// Uso (desde la raíz del proyecto):
//
//	go run ./scripts/corregir_auditoria [raiz]
//
// El script solo reconoce el patrón que genera bee con las ediciones del proyecto. Un
// archivo que no lo tenga se omite con advertencia y se corrige a mano. Ejecutarlo sobre
// código ya corregido no cambia nada.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	marcaModelo      = "if v.UsuarioCreacionId == nil && m.UsuarioCreacionId != nil {"
	marcaControlador = "almacenado, errActual :="
	comentarioModelo = "\t\t\t// usuario_creacion_id solo se asigna cuando el almacenado es null (D1); con valor no cambia (D2)\n"
)

var (
	// reBloqueColumnas es el bloque por defecto de columnas de Update<Modelo>ById.
	reBloqueColumnas = regexp.MustCompile("(?m)^\t\tif len\\(columnas\\) == 0 \\{\n\t\t\tcolumnas = \\[\\]string\\{([^}]*)\\}\n\t\t\\}\n")
	reQuitaUCI1      = regexp.MustCompile(`,\s*"UsuarioCreacionId"`)
	reQuitaUCI2      = regexp.MustCompile(`"UsuarioCreacionId",\s*`)
	// reLecturaAlmacenado es la lectura del registro que bee genera en Put.
	reLecturaAlmacenado = regexp.MustCompile(`(?m)^\t\t_, errActual := models\.Get\w+ById\(id\)$`)
	rePut               = regexp.MustCompile(`(?m)^func \(c \*\w+Controller\) Put\(\) \{`)
)

// corregirModelo aplica D1 y D2 al bloque de columnas por defecto. Devuelve el código
// transformado y si el archivo tenía el bloque que se reconoce.
func corregirModelo(src string) (string, bool) {
	if strings.Contains(src, marcaModelo) {
		return src, true
	}
	bloque := reBloqueColumnas.FindStringSubmatchIndex(src)
	if bloque == nil || !strings.Contains(src[bloque[2]:bloque[3]], "UsuarioCreacionId") {
		return src, false
	}
	lista := src[bloque[2]:bloque[3]]
	lista = reQuitaUCI1.ReplaceAllString(lista, "")
	lista = reQuitaUCI2.ReplaceAllString(lista, "")
	nuevo := "\t\tif len(columnas) == 0 {\n\t\t\tcolumnas = []string{" + lista + "}\n" +
		comentarioModelo +
		"\t\t\tif v.UsuarioCreacionId == nil && m.UsuarioCreacionId != nil {\n" +
		"\t\t\t\tcolumnas = append(columnas, \"UsuarioCreacionId\")\n" +
		"\t\t\t}\n" +
		"\t\t}\n"
	return src[:bloque[0]] + nuevo + src[bloque[1]:], true
}

// corregirControlador aplica C2 al Put: toma el registro almacenado como base, fusiona el
// cuerpo sobre él y conserva usuario_creacion_id cuando ya tenía valor.
func corregirControlador(src string) (string, bool) {
	if strings.Contains(src, marcaControlador) {
		return src, true
	}
	if !rePut.MatchString(src) {
		return src, true
	}
	lectura := reLecturaAlmacenado.FindStringIndex(src)
	if lectura == nil {
		return src, false
	}
	// Bloque de error de la lectura: termina en la llave que cierra el if de errActual.
	inicioIf := strings.Index(src[lectura[1]:], "\t\tif errActual != nil {")
	if inicioIf < 0 {
		return src, false
	}
	inicioIf += lectura[1]
	cierre := strings.Index(src[inicioIf:], "\n\t\t}\n")
	if cierre < 0 {
		return src, false
	}
	fin := inicioIf + cierre + len("\n\t\t}\n")
	linea := src[lectura[0]:lectura[1]]
	nuevaLinea := strings.Replace(linea, "_, errActual :=", "almacenado, errActual :=", 1)
	insercion := "\t\t// Los campos que el cuerpo omite conservan su valor almacenado (D3); usuario_creacion_id\n" +
		"\t\t// con valor no cambia por PUT (D2)\n" +
		"\t\tv = *almacenado\n" +
		"\t\t// json escribe sobre los punteros existentes: se limpia usuario_creacion_id para no\n" +
		"\t\t// modificar el valor almacenado\n" +
		"\t\tv.UsuarioCreacionId = nil\n" +
		"\t\tif err := json.Unmarshal(c.Ctx.Input.RequestBody, &v); err != nil {\n" +
		"\t\t\tbeeLogger.Log.Error(err.Error())\n" +
		"\t\t\tc.Data[\"message\"] = \"Error service Put: The request contains an incorrect data type or an invalid parameter\"\n" +
		"\t\t\tc.Abort(\"400\")\n" +
		"\t\t}\n" +
		"\t\tif almacenado.UsuarioCreacionId != nil {\n" +
		"\t\t\tv.UsuarioCreacionId = almacenado.UsuarioCreacionId\n" +
		"\t\t}\n"
	return src[:lectura[0]] + nuevaLinea + src[lectura[1]:fin] + insercion + src[fin:], true
}

// corregirRaiz aplica el script a los modelos y controladores de raiz. Las advertencias
// se entregan a advertir y no detienen la ejecución.
func corregirRaiz(raiz string, advertir func(string, ...interface{})) error {
	modelos, err := filepath.Glob(filepath.Join(raiz, "models", "*.go"))
	if err != nil {
		return err
	}
	for _, ruta := range modelos {
		if strings.HasSuffix(ruta, "_test.go") || !strings.Contains(mustRead(ruta), "func Update") {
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

func mustRead(ruta string) string {
	b, _ := os.ReadFile(ruta)
	return string(b)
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
		fmt.Fprintln(os.Stderr, "corregir_auditoria:", err)
		os.Exit(1)
	}
	fmt.Println("Auditoría del PUT corregida")
}
