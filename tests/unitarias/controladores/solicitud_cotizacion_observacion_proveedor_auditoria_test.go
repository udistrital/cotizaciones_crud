// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"net/http"
	"testing"

	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas de auditoría del PUT de SolicitudCotizacionObservacionProveedorController (/v1/solicitud_cotizacion_observacion_proveedor), sin base de datos.

// TestPutSolicitudCotizacionObservacionProveedorUsuarioCreacionIdInmutable: con usuario_creacion_id ya asignado, el PUT
// responde 200, no incluye la columna en el UPDATE y devuelve el valor almacenado.
func TestPutSolicitudCotizacionObservacionProveedorUsuarioCreacionIdInmutable(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
	cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	r := helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	helpers.VerificarValorLeido(t, "UsuarioCreacionId", float64(5), r.Dato(t)["UsuarioCreacionId"])
}

// TestPutSolicitudCotizacionObservacionProveedorUsuarioCreacionIdAsignaNull: con usuario_creacion_id null, el PUT
// asigna el valor enviado.
func TestPutSolicitudCotizacionObservacionProveedorUsuarioCreacionIdAsignaNull(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
	cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
	cuerpo["Id"] = 1
	cuerpo["UsuarioCreacionId"] = 999
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 999)
}

// TestPutSolicitudCotizacionObservacionProveedorAuditoriaConservada: un PUT sin activo ni usuario_modificacion_id
// conserva los valores almacenados y no escribe ceros.
func TestPutSolicitudCotizacionObservacionProveedorAuditoriaConservada(t *testing.T) {
	helpers.DefinirFila(map[string]interface{}{"activo": true, "usuario_modificacion_id": 7})
	cuerpo := cuerpoValidacionSolicitudCotizacionObservacionProveedor(t)
	cuerpo["Id"] = 1
	delete(cuerpo, "Activo")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.VerificarExito(t, helpers.Peticion(http.MethodPut, rutaSolicitudCotizacionObservacionProveedor+"/1", helpers.JSON(t, cuerpo)), http.StatusOK)
	helpers.VerificarColumnaEnviada(t, "activo", true)
	helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", 7)
}

func TestPutSolicitudCotizacionObservacionProveedorRelacionesInmutables(t *testing.T) {
	fila := func() {
		helpers.DefinirFila(map[string]interface{}{
			"rel_solicitud_cotizacion_proveedor_id": int64(1),
			"hist_mst_solicitud_cotizacion_id":      int64(1),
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
