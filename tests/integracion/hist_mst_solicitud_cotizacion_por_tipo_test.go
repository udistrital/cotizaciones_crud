// Pruebas de integración del listado por tipo de bien o servicio de HistMstSolicitudCotizacion
// contra la base de datos. Escritas a mano: el generador scripts/generar_pruebas no produce
// este archivo. Los tipos 9001 (bien) y 9002 (servicio) son valores de prueba y no
// corresponden a catálogos reales.

package integracion

import (
	"testing"
	"time"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

const (
	tipoPruebaBien     = 9001
	tipoPruebaServicio = 9002
	limitePruebaTodos  = int64(100000)
)

// crearMaestroPorTipo crea un maestro histórico con la versión vigente indicada y lo borra al terminar.
func crearMaestroPorTipo(t *testing.T, vigente bool) *models.HistMstSolicitudCotizacion {
	t.Helper()
	v := helpers.NuevoHistMstSolicitudCotizacion(t)
	v.RegistroActual = vigente
	v.Activo = true
	v.FechaCreacion = time.Now()
	v.FechaModificacion = time.Now()
	if _, err := models.AddHistMstSolicitudCotizacion(v); err != nil {
		t.Fatal("No se pudo crear HistMstSolicitudCotizacion de prueba:", err)
	}
	helpers.EliminarAlFinal(t, "hist_mst_solicitud_cotizacion", v.Id)
	return v
}

// crearDetallePorTipo crea un detalle con el tipo, la versión vigente y la actividad indicados.
func crearDetallePorTipo(t *testing.T, tipo int, vigente, activo bool) *models.HistDetSolicitudCotizacion {
	t.Helper()
	v := helpers.NuevoHistDetSolicitudCotizacion(t)
	v.TipoBienServicioId = tipo
	v.RegistroActual = vigente
	v.Activo = activo
	v.FechaCreacion = time.Now()
	v.FechaModificacion = time.Now()
	if _, err := models.AddHistDetSolicitudCotizacion(v); err != nil {
		t.Fatal("No se pudo crear HistDetSolicitudCotizacion de prueba:", err)
	}
	helpers.EliminarAlFinal(t, "hist_det_solicitud_cotizacion", v.Id)
	return v
}

// relacionarPorTipo asocia el detalle con el maestro mediante una relación de la actividad indicada.
func relacionarPorTipo(t *testing.T, maestro *models.HistMstSolicitudCotizacion, detalle *models.HistDetSolicitudCotizacion, activo bool) {
	t.Helper()
	v := &models.RelHistMstDetSolicitudCotizacion{
		MaestroId:         &models.HistMstSolicitudCotizacion{Id: maestro.Id},
		DetalleId:         &models.HistDetSolicitudCotizacion{Id: detalle.Id},
		Activo:            activo,
		FechaCreacion:     time.Now(),
		FechaModificacion: time.Now(),
		UsuarioCreacionId: helpers.Ptr(1),
	}
	if _, err := models.AddRelHistMstDetSolicitudCotizacion(v); err != nil {
		t.Fatal("No se pudo crear RelHistMstDetSolicitudCotizacion de prueba:", err)
	}
	helpers.EliminarAlFinal(t, "rel_hist_mst_det_solicitud_cotizacion", v.Id)
}

// idsDelListado consulta el listado por tipo y devuelve los Ids de los maestros encontrados
// y cuántas veces aparece cada uno.
func idsDelListado(t *testing.T, tipo string, bien, servicio []int64) map[int]int {
	t.Helper()
	lista, _, err := models.GetAllHistMstSolicitudCotizacionPorTipo(tipo, bien, servicio, 0, limitePruebaTodos)
	if err != nil {
		t.Fatal("Se esperaba el listado", tipo, "sin error y se obtuvo:", err)
	}
	apariciones := map[int]int{}
	for _, v := range lista {
		apariciones[v.(models.HistMstSolicitudCotizacion).Id]++
	}
	return apariciones
}

// Un detalle de una versión anterior del maestro no cuenta para la clase. Solo cuentan los
// detalles vigentes: el maestro es BIEN aunque tenga un detalle de servicio no vigente.
func TestHistMstSolicitudCotizacionPorTipoIgnoraDetalleNoVigenteIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	maestro := crearMaestroPorTipo(t, true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaServicio, false, true), true)

	if idsDelListado(t, "BIEN", []int64{tipoPruebaBien}, nil)[maestro.Id] != 1 {
		t.Error("El maestro con un solo detalle vigente de bien debía aparecer en BIEN")
	}
	if idsDelListado(t, "SERVICIO", nil, []int64{tipoPruebaServicio})[maestro.Id] != 0 {
		t.Error("El detalle de servicio no vigente no debía contar para SERVICIO")
	}
}

// Un detalle inactivo no cuenta para la clase, aunque su versión sea vigente.
func TestHistMstSolicitudCotizacionPorTipoIgnoraDetalleInactivoIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	maestro := crearMaestroPorTipo(t, true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaServicio, true, false), true)

	if idsDelListado(t, "SERVICIO", nil, []int64{tipoPruebaServicio})[maestro.Id] != 0 {
		t.Error("El detalle de servicio inactivo no debía contar para SERVICIO")
	}
	if idsDelListado(t, "BIEN", []int64{tipoPruebaBien}, nil)[maestro.Id] != 1 {
		t.Error("El maestro con un solo detalle activo de bien debía aparecer en BIEN")
	}
}

// Una relación inactiva no cuenta: el detalle asociado por esa relación se ignora.
func TestHistMstSolicitudCotizacionPorTipoIgnoraRelacionInactivaIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	maestro := crearMaestroPorTipo(t, true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaServicio, true, true), false)

	if idsDelListado(t, "SERVICIO", nil, []int64{tipoPruebaServicio})[maestro.Id] != 0 {
		t.Error("El detalle ligado por relación inactiva no debía contar para SERVICIO")
	}
	if idsDelListado(t, "BIEN", []int64{tipoPruebaBien}, nil)[maestro.Id] != 1 {
		t.Error("El maestro con un solo detalle de bien activo y relacionado debía aparecer en BIEN")
	}
}

// Un maestro que no es la versión vigente no aparece en ninguna clase.
func TestHistMstSolicitudCotizacionPorTipoIgnoraMaestroNoVigenteIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	maestro := crearMaestroPorTipo(t, false)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)

	if idsDelListado(t, "BIEN", []int64{tipoPruebaBien}, nil)[maestro.Id] != 0 {
		t.Error("Un maestro no vigente no debía aparecer en BIEN")
	}
}

// Un maestro vigente pero inactivo no aparece en ninguna clase, aunque sus detalles cumplan.
func TestHistMstSolicitudCotizacionPorTipoIgnoraMaestroInactivoIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	maestro := helpers.NuevoHistMstSolicitudCotizacion(t)
	maestro.RegistroActual = true
	maestro.Activo = false
	maestro.FechaCreacion = time.Now()
	maestro.FechaModificacion = time.Now()
	if _, err := models.AddHistMstSolicitudCotizacion(maestro); err != nil {
		t.Fatal("No se pudo crear HistMstSolicitudCotizacion inactivo de prueba:", err)
	}
	helpers.EliminarAlFinal(t, "hist_mst_solicitud_cotizacion", maestro.Id)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaServicio, true, true), true)

	for _, tipo := range []string{"BIEN", "SERVICIO", "MIXTO"} {
		if idsDelListado(t, tipo, []int64{tipoPruebaBien}, []int64{tipoPruebaServicio})[maestro.Id] != 0 {
			t.Errorf("Un maestro inactivo no debía aparecer en %s", tipo)
		}
	}
}

// Una solicitud sin detalles no aparece en ninguna clase.
func TestHistMstSolicitudCotizacionPorTipoExcluyeSinDetallesIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	maestro := crearMaestroPorTipo(t, true)

	for _, tipo := range []string{"BIEN", "SERVICIO", "MIXTO"} {
		if idsDelListado(t, tipo, []int64{tipoPruebaBien}, []int64{tipoPruebaServicio})[maestro.Id] != 0 {
			t.Errorf("Una solicitud sin detalles no debía aparecer en %s", tipo)
		}
	}
}

// Una solicitud con varios detalles del mismo tipo aparece una sola vez en el listado.
func TestHistMstSolicitudCotizacionPorTipoAparecerUnaVezIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	maestro := crearMaestroPorTipo(t, true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)
	relacionarPorTipo(t, maestro, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)

	if n := idsDelListado(t, "BIEN", []int64{tipoPruebaBien}, nil)[maestro.Id]; n != 1 {
		t.Errorf("La solicitud debía aparecer una vez en BIEN y apareció %d veces", n)
	}
}

// MIXTO exige dos tipos distintos. Dos detalles del mismo tipo no bastan.
func TestHistMstSolicitudCotizacionPorTipoMixtoRequiereDosTiposIntegracion(t *testing.T) {
	helpers.RequerirBaseDatos(t)
	mixta := crearMaestroPorTipo(t, true)
	relacionarPorTipo(t, mixta, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)
	relacionarPorTipo(t, mixta, crearDetallePorTipo(t, tipoPruebaServicio, true, true), true)

	repetida := crearMaestroPorTipo(t, true)
	relacionarPorTipo(t, repetida, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)
	relacionarPorTipo(t, repetida, crearDetallePorTipo(t, tipoPruebaBien, true, true), true)

	apariciones := idsDelListado(t, "MIXTO", nil, nil)
	if apariciones[mixta.Id] != 1 {
		t.Error("Una solicitud con dos tipos distintos debía aparecer en MIXTO una vez")
	}
	if apariciones[repetida.Id] != 0 {
		t.Error("Una solicitud con un solo tipo repetido no debía aparecer en MIXTO")
	}
}
