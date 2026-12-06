package main

import (
	"bytes"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// dirFixtures contiene el código antes (sin filtros corregidos) y después (corregido a mano,
// usado como oráculo) de mst_solicitud_cotizacion.
const dirFixtures = "testdata"

// copiarArbol copia el árbol src dentro de dst.
func copiarArbol(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(ruta string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(src, ruta)
		b, err := os.ReadFile(ruta)
		if err != nil {
			return err
		}
		destino := filepath.Join(dst, rel)
		if err := os.MkdirAll(filepath.Dir(destino), 0o755); err != nil {
			return err
		}
		return os.WriteFile(destino, b, 0o644)
	})
	if err != nil {
		t.Fatal("No se pudo copiar el fixture:", err)
	}
}

// recolector guarda las advertencias que emite el script.
type recolector struct{ avisos []string }

func (r *recolector) advertir(formato string, args ...interface{}) {
	r.avisos = append(r.avisos, fmt.Sprintf(formato, args...))
}

func leerArchivo(t *testing.T, ruta string) []byte {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal("No se pudo leer:", err)
	}
	return b
}

// TestCorregirReproduceFiltros: aplicado al código original, el script produce el mismo
// código que se corrigió a mano y crea models/filtros.go.
func TestCorregirReproduceFiltros(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	var r recolector
	if err := corregirRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if len(r.avisos) != 0 {
		t.Errorf("No se esperaban advertencias y se obtuvieron: %v", r.avisos)
	}
	for _, ruta := range []string{"models/mst_solicitud_cotizacion.go", "controllers/mst_solicitud_cotizacion.go", "models/filtros.go"} {
		esperado := leerArchivo(t, filepath.Join(dirFixtures, "despues", ruta))
		obtenido := leerArchivo(t, filepath.Join(raiz, ruta))
		if !bytes.Equal(obtenido, esperado) {
			t.Errorf("%s no coincide con el código corregido.\n--- obtenido ---\n%s", ruta, obtenido)
		}
	}
}

// TestCorregirEsIdempotente: una segunda ejecución no modifica ningún archivo ni advierte.
func TestCorregirEsIdempotente(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	var primera recolector
	if err := corregirRaiz(raiz, primera.advertir); err != nil {
		t.Fatal("La primera ejecución falló:", err)
	}
	modelo := leerArchivo(t, filepath.Join(raiz, "models/mst_solicitud_cotizacion.go"))
	controlador := leerArchivo(t, filepath.Join(raiz, "controllers/mst_solicitud_cotizacion.go"))
	var segunda recolector
	if err := corregirRaiz(raiz, segunda.advertir); err != nil {
		t.Fatal("La segunda ejecución falló:", err)
	}
	if !bytes.Equal(modelo, leerArchivo(t, filepath.Join(raiz, "models/mst_solicitud_cotizacion.go"))) {
		t.Error("La segunda ejecución modificó el modelo")
	}
	if !bytes.Equal(controlador, leerArchivo(t, filepath.Join(raiz, "controllers/mst_solicitud_cotizacion.go"))) {
		t.Error("La segunda ejecución modificó el controlador")
	}
	if len(segunda.avisos) != 0 {
		t.Errorf("La segunda ejecución no debía advertir: %v", segunda.avisos)
	}
}

// TestCorregirNoSobrescribeFiltros: si models/filtros.go ya existe, no se reescribe.
func TestCorregirNoSobrescribeFiltros(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	destino := filepath.Join(raiz, "models/filtros.go")
	propio := []byte("package models\n\n// archivo propio\n")
	if err := os.WriteFile(destino, propio, 0o644); err != nil {
		t.Fatal(err)
	}
	var r recolector
	if err := corregirRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if !bytes.Equal(leerArchivo(t, destino), propio) {
		t.Error("El script sobrescribió models/filtros.go existente")
	}
}

// TestCorregirAdviertePatronNoReconocido: un GetAll cuyo bucle de filtros tiene otra forma se
// omite con advertencia y no se modifica.
func TestCorregirAdviertePatronNoReconocido(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	mdl := filepath.Join(raiz, "models/mst_solicitud_cotizacion.go")
	original := leerArchivo(t, mdl)
	modificado := strings.Replace(string(original), "\t// query k=v\n", "\t// query\n", 1)
	if modificado == string(original) {
		t.Fatal("El fixture no contiene el comentario esperado")
	}
	if err := os.WriteFile(mdl, []byte(modificado), 0o644); err != nil {
		t.Fatal(err)
	}
	var r recolector
	if err := corregirRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if len(r.avisos) == 0 {
		t.Error("Debía advertir sobre el GetAll no reconocido")
	}
	if !bytes.Equal(leerArchivo(t, mdl), []byte(modificado)) {
		t.Error("El GetAll no reconocido no debía modificarse")
	}
}
