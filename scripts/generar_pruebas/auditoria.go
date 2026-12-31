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

{{if eq .Archivo "solicitud_cotizacion_observacion_proveedor"}}
func TestPutSolicitudCotizacionObservacionProveedorRelacionesInmutables(t *testing.T) {
        fila := func() {
                helpers.DefinirFila(map[string]interface{}{
                        "rel_solicitud_cotizacion_proveedor_id": int64(1),
                        "hist_mst_solicitud_cotizacion_id": int64(1),
                })
        }

        t.Run("cambio de proveedor rechazado", func(t *testing.T) {
                fila()
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["Id"] = 1
                cuerpo["RelSolicitudCotizacionProveedorId"] = map[string]interface{}{"Id": 2}
                helpers.VerificarError(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusBadRequest)
        })

        t.Run("cambio de version rechazado", func(t *testing.T) {
                fila()
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["Id"] = 1
                cuerpo["HistMstSolicitudCotizacionId"] = map[string]interface{}{"Id": 11}
                helpers.VerificarError(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusBadRequest)
        })

        for _, campo := range []string{"RelSolicitudCotizacionProveedorId", "HistMstSolicitudCotizacionId"} {
                t.Run(campo+" null rechazado", func(t *testing.T) {
                        fila()
                        cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                        cuerpo["Id"] = 1
                        cuerpo[campo] = nil
                        helpers.VerificarError(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusBadRequest)
                })
        }

        t.Run("mismos identificadores permitidos", func(t *testing.T) {
                fila()
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["Id"] = 1
                helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
                helpers.VerificarColumnaEnviada(t, "rel_solicitud_cotizacion_proveedor_id", 1)
                helpers.VerificarColumnaNoEnviada(t, "hist_mst_solicitud_cotizacion_id")
        })

        t.Run("relaciones omitidas se conservan", func(t *testing.T) {
                fila()
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["Id"] = 1
                delete(cuerpo, "RelSolicitudCotizacionProveedorId")
                delete(cuerpo, "HistMstSolicitudCotizacionId")
                helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
                helpers.VerificarColumnaEnviada(t, "rel_solicitud_cotizacion_proveedor_id", 1)
                helpers.VerificarColumnaNoEnviada(t, "hist_mst_solicitud_cotizacion_id")
        })

        filaVersionNula := func() {
                helpers.DefinirFila(map[string]interface{}{
                        "rel_solicitud_cotizacion_proveedor_id": int64(1),
                        "hist_mst_solicitud_cotizacion_id":      nil,
                })
        }

        t.Run("version historica null y campo omitido permitido", func(t *testing.T) {
                filaVersionNula()
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["Id"] = 1
                delete(cuerpo, "HistMstSolicitudCotizacionId")
                helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
                helpers.VerificarColumnaNoEnviada(t, "hist_mst_solicitud_cotizacion_id")
        })

        t.Run("version historica null y null explicito permitido", func(t *testing.T) {
                filaVersionNula()
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["Id"] = 1
                cuerpo["HistMstSolicitudCotizacionId"] = nil
                helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
                helpers.VerificarColumnaNoEnviada(t, "hist_mst_solicitud_cotizacion_id")
        })

        t.Run("version historica null no permite asignar version", func(t *testing.T) {
                filaVersionNula()
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["Id"] = 1
                cuerpo["HistMstSolicitudCotizacionId"] = map[string]interface{}{"Id": 2}
                helpers.VerificarError(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusBadRequest)
        })
}

func TestPostSolicitudCotizacionObservacionProveedorRelacionVersionRequerida(t *testing.T) {
        t.Run("relacion omitida", func(t *testing.T) {
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                delete(cuerpo, "HistMstSolicitudCotizacionId")
                helpers.ProbarPostRechazado(t, rutaSolicitudCotizacionObservacionProveedor, cuerpo)
        })

        t.Run("relacion null", func(t *testing.T) {
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["HistMstSolicitudCotizacionId"] = nil
                helpers.ProbarPostRechazado(t, rutaSolicitudCotizacionObservacionProveedor, cuerpo)
        })

        t.Run("relacion vacia", func(t *testing.T) {
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["HistMstSolicitudCotizacionId"] = map[string]interface{}{}
                helpers.ProbarPostRechazado(t, rutaSolicitudCotizacionObservacionProveedor, cuerpo)
        })

        t.Run("Id cero", func(t *testing.T) {
                cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
                cuerpo["HistMstSolicitudCotizacionId"] = map[string]interface{}{"Id": 0}
                helpers.ProbarPostRechazado(t, rutaSolicitudCotizacionObservacionProveedor, cuerpo)
        })
}
{{end}}
`))

// plantillaAuditoriaIntegracion son las pruebas de integración contra cotizaciones_db.
var plantillaAuditoriaIntegracion = template.Must(template.New("auditoriaIntegracion").Parse(`
// Pruebas de integración de la auditoría de {{.Nombre}} en el PUT, contra la base de datos.

// Test{{.Nombre}}UsuarioCreacionIdInmutable: un PUT con otro usuario_creacion_id no cambia el
// valor almacenado.
func Test{{.Nombre}}UsuarioCreacionIdInmutable(t *testing.T) {
        helpers.RequerirBaseDatos(t)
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
        helpers.RequerirBaseDatos(t)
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
