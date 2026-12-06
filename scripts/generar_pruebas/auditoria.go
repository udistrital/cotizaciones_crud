package main

import (
	"path/filepath"
	"text/template"
)

// Pruebas de los campos de auditoría en PUT (grupos 1 y 2 del plan de correcciones):
//
//   - usuario_creacion_id no cambia por PUT cuando ya tiene valor (D2), y el PUT
//     puede asignarlo cuando el almacenado es null (D1).
//   - Un PUT sin activo ni usuario_modificacion_id conserva los valores almacenados (D3).

// plantillaAuditoriaControlador son las pruebas unitarias del controlador, sin base de datos.
var plantillaAuditoriaControlador = template.Must(template.New("auditoriaControlador").Parse(`
// Pruebas de auditoría del PUT de {{.Nombre}}Controller ({{.Ruta}}), sin base de datos.

// TestPut{{.Nombre}}UsuarioCreacionIdInmutable: con usuario_creacion_id ya asignado, el PUT
// responde 200, no incluye la columna en el UPDATE y devuelve el valor almacenado.
func TestPut{{.Nombre}}UsuarioCreacionIdInmutable(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
	cuerpo := cuerpoValidacion{{.Nombre}}(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	r := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, ruta{{.Nombre}}+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	helpers.VerificarValorLeido(t, "UsuarioCreacionId", float64(5), r.Dato(t)["UsuarioCreacionId"])
}

// TestPut{{.Nombre}}UsuarioCreacionIdAsignaNull: con usuario_creacion_id null, el PUT
// asigna el valor enviado.
func TestPut{{.Nombre}}UsuarioCreacionIdAsignaNull(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
	cuerpo := cuerpoValidacion{{.Nombre}}(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, ruta{{.Nombre}}+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 999)
}

// TestPut{{.Nombre}}AuditoriaConservada: un PUT sin activo ni usuario_modificacion_id
// conserva los valores almacenados y no escribe ceros.
func TestPut{{.Nombre}}AuditoriaConservada(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"activo": true, "usuario_modificacion_id": 7})
	cuerpo := cuerpoValidacion{{.Nombre}}(t)
	cuerpo["Id"] = 1
	delete(cuerpo, "Activo")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, ruta{{.Nombre}}+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "activo", true)
	helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", 7)
}
`))

// plantillaAuditoriaIntegracion son las pruebas de integración contra cotizaciones_db.
var plantillaAuditoriaIntegracion = template.Must(template.New("auditoriaIntegracion").Parse(`
// Pruebas de integración de la auditoría de {{.Nombre}} en el PUT, contra la base de datos.

// Test{{.Nombre}}UsuarioCreacionIdInmutable: un PUT con otro usuario_creacion_id no cambia el
// valor almacenado.
func Test{{.Nombre}}UsuarioCreacionIdInmutable(t *testing.T) {
	creado := helpers.Crear{{.Nombre}}(t)
	antes := helpers.Fila(t, tabla{{.Nombre}}, creado.Id)
	if antes["usuario_creacion_id"] == nil {
		t.Fatal("El registro de prueba debe tener usuario_creacion_id asignado")
	}
	cuerpo := helpers.ProbarGetOne(t, ruta{{.Nombre}}, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	cuerpo["UsuarioCreacionId"] = helpers.IdInexistente
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, ruta{{.Nombre}}+"/"+fmt.Sprint(creado.Id), helpers.JSON(t, cuerpo)), http.StatusOK)
	despues := helpers.Fila(t, tabla{{.Nombre}}, creado.Id)
	helpers.VerificarIgual(t, "usuario_creacion_id no cambia tras el PUT",
		fmt.Sprint(despues["usuario_creacion_id"]), fmt.Sprint(antes["usuario_creacion_id"]))
}

// Test{{.Nombre}}AuditoriaConservadaIntegracion: un PUT sin activo ni usuario_modificacion_id
// conserva los valores almacenados.
func Test{{.Nombre}}AuditoriaConservadaIntegracion(t *testing.T) {
	creado := helpers.Crear{{.Nombre}}(t)
	antes := helpers.Fila(t, tabla{{.Nombre}}, creado.Id)
	cuerpo := helpers.ProbarGetOne(t, ruta{{.Nombre}}, creado.Id)
	delete(cuerpo, "FechaCreacion")
	delete(cuerpo, "FechaModificacion")
	delete(cuerpo, "Activo")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, ruta{{.Nombre}}+"/"+fmt.Sprint(creado.Id), helpers.JSON(t, cuerpo)), http.StatusOK)
	despues := helpers.Fila(t, tabla{{.Nombre}}, creado.Id)
	helpers.VerificarIgual(t, "activo se conserva tras el PUT", fmt.Sprint(despues["activo"]), fmt.Sprint(antes["activo"]))
	helpers.VerificarIgual(t, "usuario_modificacion_id se conserva tras el PUT",
		fmt.Sprint(despues["usuario_modificacion_id"]), fmt.Sprint(antes["usuario_modificacion_id"]))
}
`))

// generarAuditoria escribe las pruebas de auditoría de cada entidad en la capa de
// controlador unitario y en la de integración.
func generarAuditoria(lista []*Entidad) error {
	for _, e := range lista {
		if err := escribir(filepath.Join(dirUnitControladores, e.Archivo+"_auditoria_test.go"), plantillaAuditoriaControlador, e); err != nil {
			return err
		}
		if err := escribir(filepath.Join(dirPruebas, e.Archivo+"_auditoria_test.go"), plantillaAuditoriaIntegracion, e); err != nil {
			return err
		}
	}
	return nil
}
