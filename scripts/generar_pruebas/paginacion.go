package main

import (
	"path/filepath"
	"text/template"
)

// Pruebas de paginación de GetAll (grupo 3 del plan de correcciones): limit y offset no
// válidos responden 400 sin consultar la base; sin parámetros se usan 10 y 0; limit=0
// significa sin límite.

// plantillaPaginacionControlador son las pruebas unitarias del controlador, sin base de datos.
var plantillaPaginacionControlador = template.Must(template.New("paginacionControlador").Parse(`
// Pruebas de paginación del GetAll de {{.Nombre}}Controller ({{.Ruta}}), sin base de datos.

const rutaPaginacion{{.Nombre}} = "{{.Ruta}}"

// GetAll con limit u offset no válidos responde 400 sin consultar la base.
func Test{{.Nombre}}GetAllPaginacionInvalida(t *testing.T) {
	for _, parametros := range []string{"limit=-1", "limit=abc", "limit=1.5", "offset=-1", "offset=abc"} {
		t.Run(parametros, func(t *testing.T) {
			helpers.LimpiarSentencia()
			helpers.DefinirFilas(map[string]interface{}{"id": 1})
			helpers.VerificarError(t, helpers.Peticion(http.MethodGet, rutaPaginacion{{.Nombre}}+"?"+parametros, ""), http.StatusBadRequest)
			helpers.VerificarSinConsulta(t)
		})
	}
}

// GetAll sin limit ni offset usa limit 10 y offset 0.
func Test{{.Nombre}}GetAllPaginacionPorDefecto(t *testing.T) {
	helpers.ConsultarOrdenado(t, rutaPaginacion{{.Nombre}}, "", "LIMIT 10")
}

// GetAll con limit=0 no lleva LIMIT: significa sin límite.
func Test{{.Nombre}}GetAllPaginacionSinLimite(t *testing.T) {
	helpers.LimpiarSentencia()
	helpers.DefinirFilas(map[string]interface{}{"id": 1})
	helpers.ConsultarPagina(t, rutaPaginacion{{.Nombre}}, "limit=0")
	helpers.VerificarSQLAusente(t, "LIMIT")
}
`))

// plantillaPaginacionIntegracion son las pruebas de integración contra la base de datos.
var plantillaPaginacionIntegracion = template.Must(template.New("paginacionIntegracion").Parse(`
// Pruebas de paginación del GetAll de {{.Nombre}} contra la base de datos.

// GetAll con limit=0 devuelve el registro creado: no hay límite de filas.
func Test{{.Nombre}}GetAllLimitCero(t *testing.T) {
		helpers.RequerirBaseDatos(t)
	creado := helpers.Crear{{.Nombre}}(t)
	lista := helpers.ConsultarGetAll(t, ruta{{.Nombre}}, "limit=0")
	if !helpers.ContieneId(lista, creado.Id) {
		t.Error("Con limit=0 debía aparecer el registro creado")
	}
}

// GetAll con limit negativo responde 400.
func Test{{.Nombre}}GetAllLimitNegativo(t *testing.T) {
	helpers.VerificarError(t, helpers.Peticion(http.MethodGet, ruta{{.Nombre}}+"?limit=-1", ""), http.StatusBadRequest)
}
`))

// generarPaginacion escribe las pruebas de paginación de cada entidad en las capas
// unitaria de controlador e integración.
func generarPaginacion(lista []*Entidad) error {
	for _, e := range lista {
		if err := escribir(filepath.Join(dirUnitControladores, e.Archivo+"_paginacion_test.go"), plantillaPaginacionControlador, e); err != nil {
			return err
		}
		if err := escribir(filepath.Join(dirPruebas, e.Archivo+"_paginacion_test.go"), plantillaPaginacionIntegracion, e); err != nil {
			return err
		}
	}
	return nil
}
