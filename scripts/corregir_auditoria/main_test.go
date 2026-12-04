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

// dirFixtures contiene el código antes (sin corregir) y después (corregido a mano,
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

// TestCorregirReproduceMstSolicitudCotizacion: aplicado al código original, el script
// produce el mismo código que se corrigió a mano (D1, D2 y D3).
func TestCorregirReproduceMstSolicitudCotizacion(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	var r recolector
	if err := corregirRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if len(r.avisos) != 0 {
		t.Errorf("No se esperaban advertencias y se obtuvieron: %v", r.avisos)
	}
	for _, ruta := range []string{"models/mst_solicitud_cotizacion.go", "controllers/mst_solicitud_cotizacion.go"} {
		esperado := leerArchivo(t, filepath.Join(dirFixtures, "despues", ruta))
		obtenido := leerArchivo(t, filepath.Join(raiz, ruta))
		if !bytes.Equal(obtenido, esperado) {
			t.Errorf("%s no coincide con el código corregido.\n--- obtenido ---\n%s", ruta, obtenido)
		}
	}
}

// TestCorregirEsIdempotente: una segunda ejecución no modifica ningún archivo.
func TestCorregirEsIdempotente(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	var primera recolector
	if err := corregirRaiz(raiz, primera.advertir); err != nil {
		t.Fatal("La primera ejecución falló:", err)
	}
	antes := leerArchivo(t, filepath.Join(raiz, "models/mst_solicitud_cotizacion.go"))
	antesCtl := leerArchivo(t, filepath.Join(raiz, "controllers/mst_solicitud_cotizacion.go"))
	var segunda recolector
	if err := corregirRaiz(raiz, segunda.advertir); err != nil {
		t.Fatal("La segunda ejecución falló:", err)
	}
	if !bytes.Equal(antes, leerArchivo(t, filepath.Join(raiz, "models/mst_solicitud_cotizacion.go"))) {
		t.Error("La segunda ejecución modificó el modelo")
	}
	if !bytes.Equal(antesCtl, leerArchivo(t, filepath.Join(raiz, "controllers/mst_solicitud_cotizacion.go"))) {
		t.Error("La segunda ejecución modificó el controlador")
	}
	if len(segunda.avisos) != 0 {
		t.Errorf("La segunda ejecución no debía advertir: %v", segunda.avisos)
	}
}

// TestCorregirAdviertePutNoReconocido: un Put sin la lectura del registro almacenado se
// omite con advertencia y no se modifica.
func TestCorregirAdviertePutNoReconocido(t *testing.T) {
	raiz := t.TempDir()
	copiarArbol(t, filepath.Join(dirFixtures, "antes"), raiz)
	ctl := filepath.Join(raiz, "controllers/mst_solicitud_cotizacion.go")
	original := leerArchivo(t, ctl)
	modificado := strings.Replace(string(original), "_, errActual := models.GetMstSolicitudCotizacionById(id)", "_, errActual := models.Otra(id)", 1)
	if modificado == string(original) {
		t.Fatal("El fixture no contiene la lectura esperada")
	}
	if err := os.WriteFile(ctl, []byte(modificado), 0o644); err != nil {
		t.Fatal(err)
	}
	var r recolector
	if err := corregirRaiz(raiz, r.advertir); err != nil {
		t.Fatal("El script falló:", err)
	}
	if len(r.avisos) == 0 {
		t.Error("Debía advertir sobre el Put no reconocido")
	}
	if strings.Contains(string(leerArchivo(t, ctl)), "almacenado") {
		t.Error("El Put no reconocido no debía modificarse")
	}
}
