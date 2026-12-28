// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package modelos

import (
	"testing"
	"time"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias de models.AddHistMstSolicitudCotizacion para los campos escalares opcionales, sin base de datos.

// TestHistMstSolicitudCotizacionNumeroSolicitud verifica el valor de numero_solicitud en el INSERT para
// los tres casos del campo NumeroSolicitud.
func TestHistMstSolicitudCotizacionNumeroSolicitud(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_solicitud", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			NumeroSolicitud:          nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_solicitud", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.NumeroSolicitud)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_solicitud", esperado)
	})
}

// TestHistMstSolicitudCotizacionNumeroSolicitudGet verifica la lectura de numero_solicitud: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionNumeroSolicitudGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"numero_solicitud": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "NumeroSolicitud", nil, helpers.Desreferenciar(v.NumeroSolicitud))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"numero_solicitud": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "NumeroSolicitud", esperado, helpers.Desreferenciar(v.NumeroSolicitud))
	})
}

// TestHistMstSolicitudCotizacionNumeroSolicitudUpdate verifica el valor de numero_solicitud en el UPDATE
// para los tres casos del campo NumeroSolicitud.
func TestHistMstSolicitudCotizacionNumeroSolicitudUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_solicitud", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			NumeroSolicitud:          nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_solicitud", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.NumeroSolicitud)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_solicitud", esperado)
	})
}

// TestHistMstSolicitudCotizacionVigencia verifica el valor de vigencia en el INSERT para
// los tres casos del campo Vigencia.
func TestHistMstSolicitudCotizacionVigencia(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "vigencia", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Vigencia:                 nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "vigencia", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Vigencia)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "vigencia", esperado)
	})
}

// TestHistMstSolicitudCotizacionVigenciaGet verifica la lectura de vigencia: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionVigenciaGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"vigencia": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Vigencia", nil, helpers.Desreferenciar(v.Vigencia))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(int16(2026)))
		helpers.DefinirFila(map[string]interface{}{"vigencia": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Vigencia", esperado, helpers.Desreferenciar(v.Vigencia))
	})
}

// TestHistMstSolicitudCotizacionVigenciaUpdate verifica el valor de vigencia en el UPDATE
// para los tres casos del campo Vigencia.
func TestHistMstSolicitudCotizacionVigenciaUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "vigencia", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Vigencia:                 nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "vigencia", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Vigencia)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "vigencia", esperado)
	})
}

// TestHistMstSolicitudCotizacionConsecutivo verifica el valor de consecutivo en el INSERT para
// los tres casos del campo Consecutivo.
func TestHistMstSolicitudCotizacionConsecutivo(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consecutivo", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Consecutivo:              nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consecutivo", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Consecutivo)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consecutivo", esperado)
	})
}

// TestHistMstSolicitudCotizacionConsecutivoGet verifica la lectura de consecutivo: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionConsecutivoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"consecutivo": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Consecutivo", nil, helpers.Desreferenciar(v.Consecutivo))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"consecutivo": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Consecutivo", esperado, helpers.Desreferenciar(v.Consecutivo))
	})
}

// TestHistMstSolicitudCotizacionConsecutivoUpdate verifica el valor de consecutivo en el UPDATE
// para los tres casos del campo Consecutivo.
func TestHistMstSolicitudCotizacionConsecutivoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consecutivo", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Consecutivo:              nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consecutivo", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Consecutivo)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "consecutivo", esperado)
	})
}

// TestHistMstSolicitudCotizacionFechaProcesamiento verifica el valor de fecha_procesamiento en el INSERT para
// los tres casos del campo FechaProcesamiento.
func TestHistMstSolicitudCotizacionFechaProcesamiento(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_procesamiento", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			FechaProcesamiento:       nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_procesamiento", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.FechaProcesamiento)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_procesamiento", esperado)
	})
}

// TestHistMstSolicitudCotizacionFechaProcesamientoGet verifica la lectura de fecha_procesamiento: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionFechaProcesamientoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"fecha_procesamiento": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "FechaProcesamiento", nil, helpers.Desreferenciar(v.FechaProcesamiento))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)))
		helpers.DefinirFila(map[string]interface{}{"fecha_procesamiento": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "FechaProcesamiento", esperado, helpers.Desreferenciar(v.FechaProcesamiento))
	})
}

// TestHistMstSolicitudCotizacionFechaProcesamientoUpdate verifica el valor de fecha_procesamiento en el UPDATE
// para los tres casos del campo FechaProcesamiento.
func TestHistMstSolicitudCotizacionFechaProcesamientoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_procesamiento", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			FechaProcesamiento:       nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_procesamiento", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.FechaProcesamiento)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_procesamiento", esperado)
	})
}

// TestHistMstSolicitudCotizacionUnidadEjecutoraId verifica el valor de unidad_ejecutora_id en el INSERT para
// los tres casos del campo UnidadEjecutoraId.
func TestHistMstSolicitudCotizacionUnidadEjecutoraId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "unidad_ejecutora_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			UnidadEjecutoraId:        nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "unidad_ejecutora_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UnidadEjecutoraId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "unidad_ejecutora_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionUnidadEjecutoraIdGet verifica la lectura de unidad_ejecutora_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionUnidadEjecutoraIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"unidad_ejecutora_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UnidadEjecutoraId", nil, helpers.Desreferenciar(v.UnidadEjecutoraId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"unidad_ejecutora_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UnidadEjecutoraId", esperado, helpers.Desreferenciar(v.UnidadEjecutoraId))
	})
}

// TestHistMstSolicitudCotizacionUnidadEjecutoraIdUpdate verifica el valor de unidad_ejecutora_id en el UPDATE
// para los tres casos del campo UnidadEjecutoraId.
func TestHistMstSolicitudCotizacionUnidadEjecutoraIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "unidad_ejecutora_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			UnidadEjecutoraId:        nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "unidad_ejecutora_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UnidadEjecutoraId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "unidad_ejecutora_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionTipoBienServicioId verifica el valor de tipo_bien_servicio_id en el INSERT para
// los tres casos del campo TipoBienServicioId.
func TestHistMstSolicitudCotizacionTipoBienServicioId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_bien_servicio_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			TipoBienServicioId:       nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_bien_servicio_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.TipoBienServicioId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_bien_servicio_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionTipoBienServicioIdGet verifica la lectura de tipo_bien_servicio_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionTipoBienServicioIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"tipo_bien_servicio_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "TipoBienServicioId", nil, helpers.Desreferenciar(v.TipoBienServicioId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"tipo_bien_servicio_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "TipoBienServicioId", esperado, helpers.Desreferenciar(v.TipoBienServicioId))
	})
}

// TestHistMstSolicitudCotizacionTipoBienServicioIdUpdate verifica el valor de tipo_bien_servicio_id en el UPDATE
// para los tres casos del campo TipoBienServicioId.
func TestHistMstSolicitudCotizacionTipoBienServicioIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_bien_servicio_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			TipoBienServicioId:       nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_bien_servicio_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.TipoBienServicioId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_bien_servicio_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionTitulo verifica el valor de titulo en el INSERT para
// los tres casos del campo Titulo.
func TestHistMstSolicitudCotizacionTitulo(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "titulo", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Titulo:                   nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "titulo", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Titulo)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "titulo", esperado)
	})
}

// TestHistMstSolicitudCotizacionTituloGet verifica la lectura de titulo: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionTituloGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"titulo": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Titulo", nil, helpers.Desreferenciar(v.Titulo))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"titulo": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Titulo", esperado, helpers.Desreferenciar(v.Titulo))
	})
}

// TestHistMstSolicitudCotizacionTituloUpdate verifica el valor de titulo en el UPDATE
// para los tres casos del campo Titulo.
func TestHistMstSolicitudCotizacionTituloUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "titulo", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Titulo:                   nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "titulo", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Titulo)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "titulo", esperado)
	})
}

// TestHistMstSolicitudCotizacionFechaLimiteObservaciones verifica el valor de fecha_limite_observaciones en el INSERT para
// los tres casos del campo FechaLimiteObservaciones.
func TestHistMstSolicitudCotizacionFechaLimiteObservaciones(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_limite_observaciones", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			FechaLimiteObservaciones: nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_limite_observaciones", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.FechaLimiteObservaciones)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_limite_observaciones", esperado)
	})
}

// TestHistMstSolicitudCotizacionFechaLimiteObservacionesGet verifica la lectura de fecha_limite_observaciones: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionFechaLimiteObservacionesGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"fecha_limite_observaciones": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "FechaLimiteObservaciones", nil, helpers.Desreferenciar(v.FechaLimiteObservaciones))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)))
		helpers.DefinirFila(map[string]interface{}{"fecha_limite_observaciones": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "FechaLimiteObservaciones", esperado, helpers.Desreferenciar(v.FechaLimiteObservaciones))
	})
}

// TestHistMstSolicitudCotizacionFechaLimiteObservacionesUpdate verifica el valor de fecha_limite_observaciones en el UPDATE
// para los tres casos del campo FechaLimiteObservaciones.
func TestHistMstSolicitudCotizacionFechaLimiteObservacionesUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_limite_observaciones", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			FechaLimiteObservaciones: nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_limite_observaciones", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.FechaLimiteObservaciones)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "fecha_limite_observaciones", esperado)
	})
}

// TestHistMstSolicitudCotizacionObjetivo verifica el valor de objetivo en el INSERT para
// los tres casos del campo Objetivo.
func TestHistMstSolicitudCotizacionObjetivo(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "objetivo", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Objetivo:                 nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "objetivo", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Objetivo)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "objetivo", esperado)
	})
}

// TestHistMstSolicitudCotizacionObjetivoGet verifica la lectura de objetivo: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionObjetivoGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"objetivo": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Objetivo", nil, helpers.Desreferenciar(v.Objetivo))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"objetivo": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Objetivo", esperado, helpers.Desreferenciar(v.Objetivo))
	})
}

// TestHistMstSolicitudCotizacionObjetivoUpdate verifica el valor de objetivo en el UPDATE
// para los tres casos del campo Objetivo.
func TestHistMstSolicitudCotizacionObjetivoUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "objetivo", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Objetivo:                 nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "objetivo", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Objetivo)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "objetivo", esperado)
	})
}

// TestHistMstSolicitudCotizacionRequisitos verifica el valor de requisitos en el INSERT para
// los tres casos del campo Requisitos.
func TestHistMstSolicitudCotizacionRequisitos(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "requisitos", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Requisitos:               nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "requisitos", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Requisitos)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "requisitos", esperado)
	})
}

// TestHistMstSolicitudCotizacionRequisitosGet verifica la lectura de requisitos: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionRequisitosGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"requisitos": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Requisitos", nil, helpers.Desreferenciar(v.Requisitos))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"requisitos": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Requisitos", esperado, helpers.Desreferenciar(v.Requisitos))
	})
}

// TestHistMstSolicitudCotizacionRequisitosUpdate verifica el valor de requisitos en el UPDATE
// para los tres casos del campo Requisitos.
func TestHistMstSolicitudCotizacionRequisitosUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "requisitos", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Requisitos:               nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "requisitos", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Requisitos)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "requisitos", esperado)
	})
}

// TestHistMstSolicitudCotizacionObservaciones verifica el valor de observaciones en el INSERT para
// los tres casos del campo Observaciones.
func TestHistMstSolicitudCotizacionObservaciones(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observaciones", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Observaciones:            nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observaciones", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Observaciones)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observaciones", esperado)
	})
}

// TestHistMstSolicitudCotizacionObservacionesGet verifica la lectura de observaciones: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionObservacionesGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"observaciones": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Observaciones", nil, helpers.Desreferenciar(v.Observaciones))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"observaciones": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "Observaciones", esperado, helpers.Desreferenciar(v.Observaciones))
	})
}

// TestHistMstSolicitudCotizacionObservacionesUpdate verifica el valor de observaciones en el UPDATE
// para los tres casos del campo Observaciones.
func TestHistMstSolicitudCotizacionObservacionesUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observaciones", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			Observaciones:            nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observaciones", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.Observaciones)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "observaciones", esperado)
	})
}

// TestHistMstSolicitudCotizacionOrdenadorGastoId verifica el valor de ordenador_gasto_id en el INSERT para
// los tres casos del campo OrdenadorGastoId.
func TestHistMstSolicitudCotizacionOrdenadorGastoId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ordenador_gasto_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			OrdenadorGastoId:         nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ordenador_gasto_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.OrdenadorGastoId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ordenador_gasto_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionOrdenadorGastoIdGet verifica la lectura de ordenador_gasto_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionOrdenadorGastoIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"ordenador_gasto_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "OrdenadorGastoId", nil, helpers.Desreferenciar(v.OrdenadorGastoId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"ordenador_gasto_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "OrdenadorGastoId", esperado, helpers.Desreferenciar(v.OrdenadorGastoId))
	})
}

// TestHistMstSolicitudCotizacionOrdenadorGastoIdUpdate verifica el valor de ordenador_gasto_id en el UPDATE
// para los tres casos del campo OrdenadorGastoId.
func TestHistMstSolicitudCotizacionOrdenadorGastoIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ordenador_gasto_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			OrdenadorGastoId:         nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ordenador_gasto_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.OrdenadorGastoId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "ordenador_gasto_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionDependenciaSolicitanteId verifica el valor de dependencia_solicitante_id en el INSERT para
// los tres casos del campo DependenciaSolicitanteId.
func TestHistMstSolicitudCotizacionDependenciaSolicitanteId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_solicitante_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			DependenciaSolicitanteId: nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_solicitante_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.DependenciaSolicitanteId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_solicitante_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionDependenciaSolicitanteIdGet verifica la lectura de dependencia_solicitante_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionDependenciaSolicitanteIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"dependencia_solicitante_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "DependenciaSolicitanteId", nil, helpers.Desreferenciar(v.DependenciaSolicitanteId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"dependencia_solicitante_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "DependenciaSolicitanteId", esperado, helpers.Desreferenciar(v.DependenciaSolicitanteId))
	})
}

// TestHistMstSolicitudCotizacionDependenciaSolicitanteIdUpdate verifica el valor de dependencia_solicitante_id en el UPDATE
// para los tres casos del campo DependenciaSolicitanteId.
func TestHistMstSolicitudCotizacionDependenciaSolicitanteIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_solicitante_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			DependenciaSolicitanteId: nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_solicitante_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.DependenciaSolicitanteId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_solicitante_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionJustificacionSeleccion verifica el valor de justificacion_seleccion en el INSERT para
// los tres casos del campo JustificacionSeleccion.
func TestHistMstSolicitudCotizacionJustificacionSeleccion(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "justificacion_seleccion", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			JustificacionSeleccion:   nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "justificacion_seleccion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.JustificacionSeleccion)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "justificacion_seleccion", esperado)
	})
}

// TestHistMstSolicitudCotizacionJustificacionSeleccionGet verifica la lectura de justificacion_seleccion: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionJustificacionSeleccionGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"justificacion_seleccion": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "JustificacionSeleccion", nil, helpers.Desreferenciar(v.JustificacionSeleccion))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"justificacion_seleccion": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "JustificacionSeleccion", esperado, helpers.Desreferenciar(v.JustificacionSeleccion))
	})
}

// TestHistMstSolicitudCotizacionJustificacionSeleccionUpdate verifica el valor de justificacion_seleccion en el UPDATE
// para los tres casos del campo JustificacionSeleccion.
func TestHistMstSolicitudCotizacionJustificacionSeleccionUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "justificacion_seleccion", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			JustificacionSeleccion:   nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "justificacion_seleccion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.JustificacionSeleccion)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "justificacion_seleccion", esperado)
	})
}

// TestHistMstSolicitudCotizacionMedioPagoId verifica el valor de medio_pago_id en el INSERT para
// los tres casos del campo MedioPagoId.
func TestHistMstSolicitudCotizacionMedioPagoId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medio_pago_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			MedioPagoId:              nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medio_pago_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.MedioPagoId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medio_pago_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionMedioPagoIdGet verifica la lectura de medio_pago_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionMedioPagoIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"medio_pago_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "MedioPagoId", nil, helpers.Desreferenciar(v.MedioPagoId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"medio_pago_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "MedioPagoId", esperado, helpers.Desreferenciar(v.MedioPagoId))
	})
}

// TestHistMstSolicitudCotizacionMedioPagoIdUpdate verifica el valor de medio_pago_id en el UPDATE
// para los tres casos del campo MedioPagoId.
func TestHistMstSolicitudCotizacionMedioPagoIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medio_pago_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			MedioPagoId:              nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medio_pago_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.MedioPagoId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "medio_pago_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionPlanAccion verifica el valor de plan_accion en el INSERT para
// los tres casos del campo PlanAccion.
func TestHistMstSolicitudCotizacionPlanAccion(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plan_accion", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			PlanAccion:               nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plan_accion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.PlanAccion)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plan_accion", esperado)
	})
}

// TestHistMstSolicitudCotizacionPlanAccionGet verifica la lectura de plan_accion: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionPlanAccionGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"plan_accion": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "PlanAccion", nil, helpers.Desreferenciar(v.PlanAccion))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"plan_accion": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "PlanAccion", esperado, helpers.Desreferenciar(v.PlanAccion))
	})
}

// TestHistMstSolicitudCotizacionPlanAccionUpdate verifica el valor de plan_accion en el UPDATE
// para los tres casos del campo PlanAccion.
func TestHistMstSolicitudCotizacionPlanAccionUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plan_accion", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			PlanAccion:               nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plan_accion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.PlanAccion)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plan_accion", esperado)
	})
}

// TestHistMstSolicitudCotizacionResponsableTerceroId verifica el valor de responsable_tercero_id en el INSERT para
// los tres casos del campo ResponsableTerceroId.
func TestHistMstSolicitudCotizacionResponsableTerceroId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_tercero_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			ResponsableTerceroId:     nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_tercero_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.ResponsableTerceroId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_tercero_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionResponsableTerceroIdGet verifica la lectura de responsable_tercero_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionResponsableTerceroIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"responsable_tercero_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "ResponsableTerceroId", nil, helpers.Desreferenciar(v.ResponsableTerceroId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"responsable_tercero_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "ResponsableTerceroId", esperado, helpers.Desreferenciar(v.ResponsableTerceroId))
	})
}

// TestHistMstSolicitudCotizacionResponsableTerceroIdUpdate verifica el valor de responsable_tercero_id en el UPDATE
// para los tres casos del campo ResponsableTerceroId.
func TestHistMstSolicitudCotizacionResponsableTerceroIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_tercero_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			ResponsableTerceroId:     nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_tercero_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.ResponsableTerceroId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "responsable_tercero_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionMetodoSeleccionId verifica el valor de metodo_seleccion_id en el INSERT para
// los tres casos del campo MetodoSeleccionId.
func TestHistMstSolicitudCotizacionMetodoSeleccionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "metodo_seleccion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			MetodoSeleccionId:        nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "metodo_seleccion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.MetodoSeleccionId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "metodo_seleccion_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionMetodoSeleccionIdGet verifica la lectura de metodo_seleccion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionMetodoSeleccionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"metodo_seleccion_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "MetodoSeleccionId", nil, helpers.Desreferenciar(v.MetodoSeleccionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"metodo_seleccion_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "MetodoSeleccionId", esperado, helpers.Desreferenciar(v.MetodoSeleccionId))
	})
}

// TestHistMstSolicitudCotizacionMetodoSeleccionIdUpdate verifica el valor de metodo_seleccion_id en el UPDATE
// para los tres casos del campo MetodoSeleccionId.
func TestHistMstSolicitudCotizacionMetodoSeleccionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "metodo_seleccion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			MetodoSeleccionId:        nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "metodo_seleccion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.MetodoSeleccionId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "metodo_seleccion_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionNumeroNecesidad verifica el valor de numero_necesidad en el INSERT para
// los tres casos del campo NumeroNecesidad.
func TestHistMstSolicitudCotizacionNumeroNecesidad(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_necesidad", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			NumeroNecesidad:          nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_necesidad", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.NumeroNecesidad)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_necesidad", esperado)
	})
}

// TestHistMstSolicitudCotizacionNumeroNecesidadGet verifica la lectura de numero_necesidad: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionNumeroNecesidadGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"numero_necesidad": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "NumeroNecesidad", nil, helpers.Desreferenciar(v.NumeroNecesidad))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1.5))
		helpers.DefinirFila(map[string]interface{}{"numero_necesidad": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "NumeroNecesidad", esperado, helpers.Desreferenciar(v.NumeroNecesidad))
	})
}

// TestHistMstSolicitudCotizacionNumeroNecesidadUpdate verifica el valor de numero_necesidad en el UPDATE
// para los tres casos del campo NumeroNecesidad.
func TestHistMstSolicitudCotizacionNumeroNecesidadUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_necesidad", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			NumeroNecesidad:          nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_necesidad", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.NumeroNecesidad)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "numero_necesidad", esperado)
	})
}

// TestHistMstSolicitudCotizacionDependenciaDestinoId verifica el valor de dependencia_destino_id en el INSERT para
// los tres casos del campo DependenciaDestinoId.
func TestHistMstSolicitudCotizacionDependenciaDestinoId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_destino_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			DependenciaDestinoId:     nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_destino_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.DependenciaDestinoId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_destino_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionDependenciaDestinoIdGet verifica la lectura de dependencia_destino_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionDependenciaDestinoIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"dependencia_destino_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "DependenciaDestinoId", nil, helpers.Desreferenciar(v.DependenciaDestinoId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"dependencia_destino_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "DependenciaDestinoId", esperado, helpers.Desreferenciar(v.DependenciaDestinoId))
	})
}

// TestHistMstSolicitudCotizacionDependenciaDestinoIdUpdate verifica el valor de dependencia_destino_id en el UPDATE
// para los tres casos del campo DependenciaDestinoId.
func TestHistMstSolicitudCotizacionDependenciaDestinoIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_destino_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			DependenciaDestinoId:     nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_destino_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.DependenciaDestinoId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "dependencia_destino_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionTipoContratoId verifica el valor de tipo_contrato_id en el INSERT para
// los tres casos del campo TipoContratoId.
func TestHistMstSolicitudCotizacionTipoContratoId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_contrato_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			TipoContratoId:           nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_contrato_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.TipoContratoId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_contrato_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionTipoContratoIdGet verifica la lectura de tipo_contrato_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionTipoContratoIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"tipo_contrato_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "TipoContratoId", nil, helpers.Desreferenciar(v.TipoContratoId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"tipo_contrato_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "TipoContratoId", esperado, helpers.Desreferenciar(v.TipoContratoId))
	})
}

// TestHistMstSolicitudCotizacionTipoContratoIdUpdate verifica el valor de tipo_contrato_id en el UPDATE
// para los tres casos del campo TipoContratoId.
func TestHistMstSolicitudCotizacionTipoContratoIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_contrato_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			TipoContratoId:           nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_contrato_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.TipoContratoId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "tipo_contrato_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionCriterioSeleccion verifica el valor de criterio_seleccion en el INSERT para
// los tres casos del campo CriterioSeleccion.
func TestHistMstSolicitudCotizacionCriterioSeleccion(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "criterio_seleccion", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			CriterioSeleccion:        nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "criterio_seleccion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.CriterioSeleccion)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "criterio_seleccion", esperado)
	})
}

// TestHistMstSolicitudCotizacionCriterioSeleccionGet verifica la lectura de criterio_seleccion: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionCriterioSeleccionGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"criterio_seleccion": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "CriterioSeleccion", nil, helpers.Desreferenciar(v.CriterioSeleccion))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"criterio_seleccion": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "CriterioSeleccion", esperado, helpers.Desreferenciar(v.CriterioSeleccion))
	})
}

// TestHistMstSolicitudCotizacionCriterioSeleccionUpdate verifica el valor de criterio_seleccion en el UPDATE
// para los tres casos del campo CriterioSeleccion.
func TestHistMstSolicitudCotizacionCriterioSeleccionUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "criterio_seleccion", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			CriterioSeleccion:        nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "criterio_seleccion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.CriterioSeleccion)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "criterio_seleccion", esperado)
	})
}

// TestHistMstSolicitudCotizacionPlazoEjecucion verifica el valor de plazo_ejecucion en el INSERT para
// los tres casos del campo PlazoEjecucion.
func TestHistMstSolicitudCotizacionPlazoEjecucion(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plazo_ejecucion", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			PlazoEjecucion:           nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plazo_ejecucion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.PlazoEjecucion)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plazo_ejecucion", esperado)
	})
}

// TestHistMstSolicitudCotizacionPlazoEjecucionGet verifica la lectura de plazo_ejecucion: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionPlazoEjecucionGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"plazo_ejecucion": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "PlazoEjecucion", nil, helpers.Desreferenciar(v.PlazoEjecucion))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr("Prueba"))
		helpers.DefinirFila(map[string]interface{}{"plazo_ejecucion": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "PlazoEjecucion", esperado, helpers.Desreferenciar(v.PlazoEjecucion))
	})
}

// TestHistMstSolicitudCotizacionPlazoEjecucionUpdate verifica el valor de plazo_ejecucion en el UPDATE
// para los tres casos del campo PlazoEjecucion.
func TestHistMstSolicitudCotizacionPlazoEjecucionUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plazo_ejecucion", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
			PlazoEjecucion:           nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plazo_ejecucion", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.PlazoEjecucion)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "plazo_ejecucion", esperado)
	})
}

// TestHistMstSolicitudCotizacionUsuarioCreacionId verifica el valor de usuario_creacion_id en el INSERT para
// los tres casos del campo UsuarioCreacionId.
func TestHistMstSolicitudCotizacionUsuarioCreacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioCreacionId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionUsuarioCreacionIdGet verifica la lectura de usuario_creacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionUsuarioCreacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", nil, helpers.Desreferenciar(v.UsuarioCreacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioCreacionId", esperado, helpers.Desreferenciar(v.UsuarioCreacionId))
	})
}

// TestHistMstSolicitudCotizacionUsuarioCreacionIdUpdate verifica cuándo el UPDATE incluye usuario_creacion_id:
// solo si el almacenado es null y el modelo trae un valor (D1); nunca si el almacenado ya tiene valor (D2).
func TestHistMstSolicitudCotizacionUsuarioCreacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": nil})
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        helpers.Ptr(7),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_creacion_id", 7)
	})

	t.Run("almacenado", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_creacion_id": 5})
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioModificacionId:    helpers.Ptr(1),
			UsuarioCreacionId:        helpers.Ptr(9),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaNoEnviada(t, "usuario_creacion_id")
	})
}

// TestHistMstSolicitudCotizacionUsuarioModificacionId verifica el valor de usuario_modificacion_id en el INSERT para
// los tres casos del campo UsuarioModificacionId.
func TestHistMstSolicitudCotizacionUsuarioModificacionId(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    nil,
		}
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		m := &models.HistMstSolicitudCotizacion{
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if _, err := models.AddHistMstSolicitudCotizacion(m); err != nil {
			t.Fatal("No se pudo agregar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}

// TestHistMstSolicitudCotizacionUsuarioModificacionIdGet verifica la lectura de usuario_modificacion_id: NULL en la base
// de datos llega como nil y un valor llega igual.
func TestHistMstSolicitudCotizacionUsuarioModificacionIdGet(t *testing.T) {
	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": nil})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", nil, helpers.Desreferenciar(v.UsuarioModificacionId))
	})

	t.Run("valor", func(t *testing.T) {
		esperado := helpers.Desreferenciar(helpers.Ptr(1))
		helpers.DefinirFila(map[string]interface{}{"usuario_modificacion_id": esperado})
		v, err := models.GetHistMstSolicitudCotizacionById(1)
		if err != nil {
			t.Fatal("No se pudo consultar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarValorLeido(t, "UsuarioModificacionId", esperado, helpers.Desreferenciar(v.UsuarioModificacionId))
	})
}

// TestHistMstSolicitudCotizacionUsuarioModificacionIdUpdate verifica el valor de usuario_modificacion_id en el UPDATE
// para los tres casos del campo UsuarioModificacionId.
func TestHistMstSolicitudCotizacionUsuarioModificacionIdUpdate(t *testing.T) {
	t.Run("omitido", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("null", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    nil,
		}
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", nil)
	})

	t.Run("valor", func(t *testing.T) {
		helpers.DefinirFila(nil)
		m := &models.HistMstSolicitudCotizacion{
			Id:                       1,
			MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: 1},
			NumeroSolicitud:          helpers.Ptr("Prueba"),
			Vigencia:                 helpers.Ptr(int16(2026)),
			Consecutivo:              helpers.Ptr(1),
			FechaProcesamiento:       helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			EstadoId:                 1,
			UnidadEjecutoraId:        helpers.Ptr(1),
			TipoBienServicioId:       helpers.Ptr(1),
			Titulo:                   helpers.Ptr("Prueba"),
			FechaApertura:            models.NuevaFecha(2026, time.January, 15),
			FechaCierre:              models.NuevaFecha(2026, time.January, 15),
			FechaLimiteObservaciones: helpers.Ptr(time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)),
			Objetivo:                 helpers.Ptr("Prueba"),
			Requisitos:               helpers.Ptr("Prueba"),
			Observaciones:            helpers.Ptr("Prueba"),
			OrdenadorGastoId:         helpers.Ptr(1),
			DependenciaSolicitanteId: helpers.Ptr(1),
			JustificacionSeleccion:   helpers.Ptr("Prueba"),
			MedioPagoId:              helpers.Ptr(1),
			PlanAccion:               helpers.Ptr("Prueba"),
			ResponsableTerceroId:     helpers.Ptr(1),
			MetodoSeleccionId:        helpers.Ptr(1),
			NumeroNecesidad:          helpers.Ptr(1.5),
			DependenciaDestinoId:     helpers.Ptr(1),
			TipoContratoId:           helpers.Ptr(1),
			CriterioSeleccion:        helpers.Ptr("Prueba"),
			PlazoEjecucion:           helpers.Ptr("Prueba"),
			RegistroActual:           true,
			AnteriorId:               &models.HistMstSolicitudCotizacion{Id: 1},
			UsuarioCreacionId:        helpers.Ptr(1),
			UsuarioModificacionId:    helpers.Ptr(1),
		}
		esperado := helpers.Desreferenciar(m.UsuarioModificacionId)
		if err := models.UpdateHistMstSolicitudCotizacionById(m); err != nil {
			t.Fatal("No se pudo actualizar HistMstSolicitudCotizacion:", err)
		}
		helpers.VerificarColumnaEnviada(t, "usuario_modificacion_id", esperado)
	})
}
