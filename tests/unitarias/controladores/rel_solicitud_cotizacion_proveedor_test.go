// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de RelSolicitudCotizacionProveedorController (/v1/rel_solicitud_cotizacion_proveedor), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaRelSolicitudCotizacionProveedor = "/v1/rel_solicitud_cotizacion_proveedor"

// ejemploRelSolicitudCotizacionProveedor retorna la entidad con todos sus campos de ejemplo.
func ejemploRelSolicitudCotizacionProveedor() *models.RelSolicitudCotizacionProveedor {
	return &models.RelSolicitudCotizacionProveedor{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
		ProveedorId:              1,
		NotificacionId:           &models.Notificacion{Id: 1},
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    helpers.Ptr(1),
	}
}

func cuerpoRelSolicitudCotizacionProveedor(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploRelSolicitudCotizacionProveedor())
}

// TestPostRelSolicitudCotizacionProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostRelSolicitudCotizacionProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRelSolicitudCotizacionProveedor(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaRelSolicitudCotizacionProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostRelSolicitudCotizacionProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostRelSolicitudCotizacionProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelSolicitudCotizacionProveedor(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaRelSolicitudCotizacionProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostRelSolicitudCotizacionProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostRelSolicitudCotizacionProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelSolicitudCotizacionProveedor()
	helpers.ProbarPostOpcionales(t, rutaRelSolicitudCotizacionProveedor, cuerpoRelSolicitudCotizacionProveedor(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetRelSolicitudCotizacionProveedorOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetRelSolicitudCotizacionProveedorOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaRelSolicitudCotizacionProveedor, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetRelSolicitudCotizacionProveedorOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetRelSolicitudCotizacionProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelSolicitudCotizacionProveedor()
	helpers.ProbarGetOpcionales(t, rutaRelSolicitudCotizacionProveedor, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutRelSolicitudCotizacionProveedorOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutRelSolicitudCotizacionProveedorOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoRelSolicitudCotizacionProveedor(t)
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaRelSolicitudCotizacionProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutRelSolicitudCotizacionProveedorOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutRelSolicitudCotizacionProveedorOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoRelSolicitudCotizacionProveedor(t)
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaRelSolicitudCotizacionProveedor, cuerpo, []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutRelSolicitudCotizacionProveedorOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutRelSolicitudCotizacionProveedorOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploRelSolicitudCotizacionProveedor()
	helpers.ProbarPutOpcionales(t, rutaRelSolicitudCotizacionProveedor, cuerpoRelSolicitudCotizacionProveedor(t), []helpers.CampoOpcional{
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
