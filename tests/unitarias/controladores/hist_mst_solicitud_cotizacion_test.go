// Código generado por scripts/generar_pruebas. NO EDITAR.
// Para regenerar: go run ./scripts/generar_pruebas

package controladores

import (
	"testing"
	"time"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Pruebas unitarias del POST de HistMstSolicitudCotizacionController (/v1/hist_mst_solicitud_cotizacion), sin base de datos.
// Cada escenario aplica a todos los campos escalares opcionales de la entidad.

const rutaHistMstSolicitudCotizacion = "/v1/hist_mst_solicitud_cotizacion"

// ejemploHistMstSolicitudCotizacion retorna la entidad con todos sus campos de ejemplo.
func ejemploHistMstSolicitudCotizacion() *models.HistMstSolicitudCotizacion {
	return &models.HistMstSolicitudCotizacion{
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
}

func cuerpoHistMstSolicitudCotizacion(t *testing.T) map[string]interface{} {
	t.Helper()
	return helpers.AMapa(t, ejemploHistMstSolicitudCotizacion())
}

// TestPostHistMstSolicitudCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPostHistMstSolicitudCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistMstSolicitudCotizacion(t)
	delete(cuerpo, "NumeroSolicitud")
	delete(cuerpo, "Vigencia")
	delete(cuerpo, "Consecutivo")
	delete(cuerpo, "FechaProcesamiento")
	delete(cuerpo, "UnidadEjecutoraId")
	delete(cuerpo, "TipoBienServicioId")
	delete(cuerpo, "Titulo")
	delete(cuerpo, "FechaLimiteObservaciones")
	delete(cuerpo, "Objetivo")
	delete(cuerpo, "Requisitos")
	delete(cuerpo, "Observaciones")
	delete(cuerpo, "OrdenadorGastoId")
	delete(cuerpo, "DependenciaSolicitanteId")
	delete(cuerpo, "JustificacionSeleccion")
	delete(cuerpo, "MedioPagoId")
	delete(cuerpo, "PlanAccion")
	delete(cuerpo, "ResponsableTerceroId")
	delete(cuerpo, "MetodoSeleccionId")
	delete(cuerpo, "NumeroNecesidad")
	delete(cuerpo, "DependenciaDestinoId")
	delete(cuerpo, "TipoContratoId")
	delete(cuerpo, "CriterioSeleccion")
	delete(cuerpo, "PlazoEjecucion")
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPostOpcionales(t, rutaHistMstSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "NumeroSolicitud", Columna: "numero_solicitud", Valor: nil},
		{Campo: "Vigencia", Columna: "vigencia", Valor: nil},
		{Campo: "Consecutivo", Columna: "consecutivo", Valor: nil},
		{Campo: "FechaProcesamiento", Columna: "fecha_procesamiento", Valor: nil},
		{Campo: "UnidadEjecutoraId", Columna: "unidad_ejecutora_id", Valor: nil},
		{Campo: "TipoBienServicioId", Columna: "tipo_bien_servicio_id", Valor: nil},
		{Campo: "Titulo", Columna: "titulo", Valor: nil},
		{Campo: "FechaLimiteObservaciones", Columna: "fecha_limite_observaciones", Valor: nil},
		{Campo: "Objetivo", Columna: "objetivo", Valor: nil},
		{Campo: "Requisitos", Columna: "requisitos", Valor: nil},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil},
		{Campo: "OrdenadorGastoId", Columna: "ordenador_gasto_id", Valor: nil},
		{Campo: "DependenciaSolicitanteId", Columna: "dependencia_solicitante_id", Valor: nil},
		{Campo: "JustificacionSeleccion", Columna: "justificacion_seleccion", Valor: nil},
		{Campo: "MedioPagoId", Columna: "medio_pago_id", Valor: nil},
		{Campo: "PlanAccion", Columna: "plan_accion", Valor: nil},
		{Campo: "ResponsableTerceroId", Columna: "responsable_tercero_id", Valor: nil},
		{Campo: "MetodoSeleccionId", Columna: "metodo_seleccion_id", Valor: nil},
		{Campo: "NumeroNecesidad", Columna: "numero_necesidad", Valor: nil},
		{Campo: "DependenciaDestinoId", Columna: "dependencia_destino_id", Valor: nil},
		{Campo: "TipoContratoId", Columna: "tipo_contrato_id", Valor: nil},
		{Campo: "CriterioSeleccion", Columna: "criterio_seleccion", Valor: nil},
		{Campo: "PlazoEjecucion", Columna: "plazo_ejecucion", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostHistMstSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPostHistMstSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistMstSolicitudCotizacion(t)
	cuerpo["NumeroSolicitud"] = nil
	cuerpo["Vigencia"] = nil
	cuerpo["Consecutivo"] = nil
	cuerpo["FechaProcesamiento"] = nil
	cuerpo["UnidadEjecutoraId"] = nil
	cuerpo["TipoBienServicioId"] = nil
	cuerpo["Titulo"] = nil
	cuerpo["FechaLimiteObservaciones"] = nil
	cuerpo["Objetivo"] = nil
	cuerpo["Requisitos"] = nil
	cuerpo["Observaciones"] = nil
	cuerpo["OrdenadorGastoId"] = nil
	cuerpo["DependenciaSolicitanteId"] = nil
	cuerpo["JustificacionSeleccion"] = nil
	cuerpo["MedioPagoId"] = nil
	cuerpo["PlanAccion"] = nil
	cuerpo["ResponsableTerceroId"] = nil
	cuerpo["MetodoSeleccionId"] = nil
	cuerpo["NumeroNecesidad"] = nil
	cuerpo["DependenciaDestinoId"] = nil
	cuerpo["TipoContratoId"] = nil
	cuerpo["CriterioSeleccion"] = nil
	cuerpo["PlazoEjecucion"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPostOpcionales(t, rutaHistMstSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "NumeroSolicitud", Columna: "numero_solicitud", Valor: nil},
		{Campo: "Vigencia", Columna: "vigencia", Valor: nil},
		{Campo: "Consecutivo", Columna: "consecutivo", Valor: nil},
		{Campo: "FechaProcesamiento", Columna: "fecha_procesamiento", Valor: nil},
		{Campo: "UnidadEjecutoraId", Columna: "unidad_ejecutora_id", Valor: nil},
		{Campo: "TipoBienServicioId", Columna: "tipo_bien_servicio_id", Valor: nil},
		{Campo: "Titulo", Columna: "titulo", Valor: nil},
		{Campo: "FechaLimiteObservaciones", Columna: "fecha_limite_observaciones", Valor: nil},
		{Campo: "Objetivo", Columna: "objetivo", Valor: nil},
		{Campo: "Requisitos", Columna: "requisitos", Valor: nil},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil},
		{Campo: "OrdenadorGastoId", Columna: "ordenador_gasto_id", Valor: nil},
		{Campo: "DependenciaSolicitanteId", Columna: "dependencia_solicitante_id", Valor: nil},
		{Campo: "JustificacionSeleccion", Columna: "justificacion_seleccion", Valor: nil},
		{Campo: "MedioPagoId", Columna: "medio_pago_id", Valor: nil},
		{Campo: "PlanAccion", Columna: "plan_accion", Valor: nil},
		{Campo: "ResponsableTerceroId", Columna: "responsable_tercero_id", Valor: nil},
		{Campo: "MetodoSeleccionId", Columna: "metodo_seleccion_id", Valor: nil},
		{Campo: "NumeroNecesidad", Columna: "numero_necesidad", Valor: nil},
		{Campo: "DependenciaDestinoId", Columna: "dependencia_destino_id", Valor: nil},
		{Campo: "TipoContratoId", Columna: "tipo_contrato_id", Valor: nil},
		{Campo: "CriterioSeleccion", Columna: "criterio_seleccion", Valor: nil},
		{Campo: "PlazoEjecucion", Columna: "plazo_ejecucion", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestPostHistMstSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPostHistMstSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstSolicitudCotizacion()
	helpers.ProbarPostOpcionales(t, rutaHistMstSolicitudCotizacion, cuerpoHistMstSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "NumeroSolicitud", Columna: "numero_solicitud", Valor: helpers.Desreferenciar(ejemplo.NumeroSolicitud)},
		{Campo: "Vigencia", Columna: "vigencia", Valor: helpers.Desreferenciar(ejemplo.Vigencia)},
		{Campo: "Consecutivo", Columna: "consecutivo", Valor: helpers.Desreferenciar(ejemplo.Consecutivo)},
		{Campo: "FechaProcesamiento", Columna: "fecha_procesamiento", Valor: helpers.Desreferenciar(ejemplo.FechaProcesamiento)},
		{Campo: "UnidadEjecutoraId", Columna: "unidad_ejecutora_id", Valor: helpers.Desreferenciar(ejemplo.UnidadEjecutoraId)},
		{Campo: "TipoBienServicioId", Columna: "tipo_bien_servicio_id", Valor: helpers.Desreferenciar(ejemplo.TipoBienServicioId)},
		{Campo: "Titulo", Columna: "titulo", Valor: helpers.Desreferenciar(ejemplo.Titulo)},
		{Campo: "FechaLimiteObservaciones", Columna: "fecha_limite_observaciones", Valor: helpers.Desreferenciar(ejemplo.FechaLimiteObservaciones)},
		{Campo: "Objetivo", Columna: "objetivo", Valor: helpers.Desreferenciar(ejemplo.Objetivo)},
		{Campo: "Requisitos", Columna: "requisitos", Valor: helpers.Desreferenciar(ejemplo.Requisitos)},
		{Campo: "Observaciones", Columna: "observaciones", Valor: helpers.Desreferenciar(ejemplo.Observaciones)},
		{Campo: "OrdenadorGastoId", Columna: "ordenador_gasto_id", Valor: helpers.Desreferenciar(ejemplo.OrdenadorGastoId)},
		{Campo: "DependenciaSolicitanteId", Columna: "dependencia_solicitante_id", Valor: helpers.Desreferenciar(ejemplo.DependenciaSolicitanteId)},
		{Campo: "JustificacionSeleccion", Columna: "justificacion_seleccion", Valor: helpers.Desreferenciar(ejemplo.JustificacionSeleccion)},
		{Campo: "MedioPagoId", Columna: "medio_pago_id", Valor: helpers.Desreferenciar(ejemplo.MedioPagoId)},
		{Campo: "PlanAccion", Columna: "plan_accion", Valor: helpers.Desreferenciar(ejemplo.PlanAccion)},
		{Campo: "ResponsableTerceroId", Columna: "responsable_tercero_id", Valor: helpers.Desreferenciar(ejemplo.ResponsableTerceroId)},
		{Campo: "MetodoSeleccionId", Columna: "metodo_seleccion_id", Valor: helpers.Desreferenciar(ejemplo.MetodoSeleccionId)},
		{Campo: "NumeroNecesidad", Columna: "numero_necesidad", Valor: helpers.Desreferenciar(ejemplo.NumeroNecesidad)},
		{Campo: "DependenciaDestinoId", Columna: "dependencia_destino_id", Valor: helpers.Desreferenciar(ejemplo.DependenciaDestinoId)},
		{Campo: "TipoContratoId", Columna: "tipo_contrato_id", Valor: helpers.Desreferenciar(ejemplo.TipoContratoId)},
		{Campo: "CriterioSeleccion", Columna: "criterio_seleccion", Valor: helpers.Desreferenciar(ejemplo.CriterioSeleccion)},
		{Campo: "PlazoEjecucion", Columna: "plazo_ejecucion", Valor: helpers.Desreferenciar(ejemplo.PlazoEjecucion)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// TestGetHistMstSolicitudCotizacionOpcionalesNull: la base de datos devuelve NULL en cada campo opcional.
func TestGetHistMstSolicitudCotizacionOpcionalesNull(t *testing.T) {
	helpers.ProbarGetOpcionales(t, rutaHistMstSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "NumeroSolicitud", Columna: "numero_solicitud", Valor: nil},
		{Campo: "Vigencia", Columna: "vigencia", Valor: nil},
		{Campo: "Consecutivo", Columna: "consecutivo", Valor: nil},
		{Campo: "FechaProcesamiento", Columna: "fecha_procesamiento", Valor: nil},
		{Campo: "UnidadEjecutoraId", Columna: "unidad_ejecutora_id", Valor: nil},
		{Campo: "TipoBienServicioId", Columna: "tipo_bien_servicio_id", Valor: nil},
		{Campo: "Titulo", Columna: "titulo", Valor: nil},
		{Campo: "FechaLimiteObservaciones", Columna: "fecha_limite_observaciones", Valor: nil},
		{Campo: "Objetivo", Columna: "objetivo", Valor: nil},
		{Campo: "Requisitos", Columna: "requisitos", Valor: nil},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil},
		{Campo: "OrdenadorGastoId", Columna: "ordenador_gasto_id", Valor: nil},
		{Campo: "DependenciaSolicitanteId", Columna: "dependencia_solicitante_id", Valor: nil},
		{Campo: "JustificacionSeleccion", Columna: "justificacion_seleccion", Valor: nil},
		{Campo: "MedioPagoId", Columna: "medio_pago_id", Valor: nil},
		{Campo: "PlanAccion", Columna: "plan_accion", Valor: nil},
		{Campo: "ResponsableTerceroId", Columna: "responsable_tercero_id", Valor: nil},
		{Campo: "MetodoSeleccionId", Columna: "metodo_seleccion_id", Valor: nil},
		{Campo: "NumeroNecesidad", Columna: "numero_necesidad", Valor: nil},
		{Campo: "DependenciaDestinoId", Columna: "dependencia_destino_id", Valor: nil},
		{Campo: "TipoContratoId", Columna: "tipo_contrato_id", Valor: nil},
		{Campo: "CriterioSeleccion", Columna: "criterio_seleccion", Valor: nil},
		{Campo: "PlazoEjecucion", Columna: "plazo_ejecucion", Valor: nil},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil},
	})
}

// TestGetHistMstSolicitudCotizacionOpcionalesConValor: la base de datos devuelve el valor de cada campo opcional.
func TestGetHistMstSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstSolicitudCotizacion()
	helpers.ProbarGetOpcionales(t, rutaHistMstSolicitudCotizacion, []helpers.CampoOpcional{
		{Campo: "NumeroSolicitud", Columna: "numero_solicitud", Valor: helpers.Desreferenciar(ejemplo.NumeroSolicitud)},
		{Campo: "Vigencia", Columna: "vigencia", Valor: helpers.Desreferenciar(ejemplo.Vigencia)},
		{Campo: "Consecutivo", Columna: "consecutivo", Valor: helpers.Desreferenciar(ejemplo.Consecutivo)},
		{Campo: "FechaProcesamiento", Columna: "fecha_procesamiento", Valor: helpers.Desreferenciar(ejemplo.FechaProcesamiento)},
		{Campo: "UnidadEjecutoraId", Columna: "unidad_ejecutora_id", Valor: helpers.Desreferenciar(ejemplo.UnidadEjecutoraId)},
		{Campo: "TipoBienServicioId", Columna: "tipo_bien_servicio_id", Valor: helpers.Desreferenciar(ejemplo.TipoBienServicioId)},
		{Campo: "Titulo", Columna: "titulo", Valor: helpers.Desreferenciar(ejemplo.Titulo)},
		{Campo: "FechaLimiteObservaciones", Columna: "fecha_limite_observaciones", Valor: helpers.Desreferenciar(ejemplo.FechaLimiteObservaciones)},
		{Campo: "Objetivo", Columna: "objetivo", Valor: helpers.Desreferenciar(ejemplo.Objetivo)},
		{Campo: "Requisitos", Columna: "requisitos", Valor: helpers.Desreferenciar(ejemplo.Requisitos)},
		{Campo: "Observaciones", Columna: "observaciones", Valor: helpers.Desreferenciar(ejemplo.Observaciones)},
		{Campo: "OrdenadorGastoId", Columna: "ordenador_gasto_id", Valor: helpers.Desreferenciar(ejemplo.OrdenadorGastoId)},
		{Campo: "DependenciaSolicitanteId", Columna: "dependencia_solicitante_id", Valor: helpers.Desreferenciar(ejemplo.DependenciaSolicitanteId)},
		{Campo: "JustificacionSeleccion", Columna: "justificacion_seleccion", Valor: helpers.Desreferenciar(ejemplo.JustificacionSeleccion)},
		{Campo: "MedioPagoId", Columna: "medio_pago_id", Valor: helpers.Desreferenciar(ejemplo.MedioPagoId)},
		{Campo: "PlanAccion", Columna: "plan_accion", Valor: helpers.Desreferenciar(ejemplo.PlanAccion)},
		{Campo: "ResponsableTerceroId", Columna: "responsable_tercero_id", Valor: helpers.Desreferenciar(ejemplo.ResponsableTerceroId)},
		{Campo: "MetodoSeleccionId", Columna: "metodo_seleccion_id", Valor: helpers.Desreferenciar(ejemplo.MetodoSeleccionId)},
		{Campo: "NumeroNecesidad", Columna: "numero_necesidad", Valor: helpers.Desreferenciar(ejemplo.NumeroNecesidad)},
		{Campo: "DependenciaDestinoId", Columna: "dependencia_destino_id", Valor: helpers.Desreferenciar(ejemplo.DependenciaDestinoId)},
		{Campo: "TipoContratoId", Columna: "tipo_contrato_id", Valor: helpers.Desreferenciar(ejemplo.TipoContratoId)},
		{Campo: "CriterioSeleccion", Columna: "criterio_seleccion", Valor: helpers.Desreferenciar(ejemplo.CriterioSeleccion)},
		{Campo: "PlazoEjecucion", Columna: "plazo_ejecucion", Valor: helpers.Desreferenciar(ejemplo.PlazoEjecucion)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}

// Las pruebas de PUT cubren los campos escalares opcionales.

// TestPutHistMstSolicitudCotizacionOpcionalesOmitidos: el cuerpo no incluye los campos opcionales.
func TestPutHistMstSolicitudCotizacionOpcionalesOmitidos(t *testing.T) {
	cuerpo := cuerpoHistMstSolicitudCotizacion(t)
	delete(cuerpo, "NumeroSolicitud")
	delete(cuerpo, "Vigencia")
	delete(cuerpo, "Consecutivo")
	delete(cuerpo, "FechaProcesamiento")
	delete(cuerpo, "UnidadEjecutoraId")
	delete(cuerpo, "TipoBienServicioId")
	delete(cuerpo, "Titulo")
	delete(cuerpo, "FechaLimiteObservaciones")
	delete(cuerpo, "Objetivo")
	delete(cuerpo, "Requisitos")
	delete(cuerpo, "Observaciones")
	delete(cuerpo, "OrdenadorGastoId")
	delete(cuerpo, "DependenciaSolicitanteId")
	delete(cuerpo, "JustificacionSeleccion")
	delete(cuerpo, "MedioPagoId")
	delete(cuerpo, "PlanAccion")
	delete(cuerpo, "ResponsableTerceroId")
	delete(cuerpo, "MetodoSeleccionId")
	delete(cuerpo, "NumeroNecesidad")
	delete(cuerpo, "DependenciaDestinoId")
	delete(cuerpo, "TipoContratoId")
	delete(cuerpo, "CriterioSeleccion")
	delete(cuerpo, "PlazoEjecucion")
	delete(cuerpo, "UsuarioCreacionId")
	delete(cuerpo, "UsuarioModificacionId")
	helpers.ProbarPutOpcionales(t, rutaHistMstSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "NumeroSolicitud", Columna: "numero_solicitud", Valor: nil, NoEnviada: false},
		{Campo: "Vigencia", Columna: "vigencia", Valor: nil, NoEnviada: false},
		{Campo: "Consecutivo", Columna: "consecutivo", Valor: nil, NoEnviada: false},
		{Campo: "FechaProcesamiento", Columna: "fecha_procesamiento", Valor: nil, NoEnviada: false},
		{Campo: "UnidadEjecutoraId", Columna: "unidad_ejecutora_id", Valor: nil, NoEnviada: false},
		{Campo: "TipoBienServicioId", Columna: "tipo_bien_servicio_id", Valor: nil, NoEnviada: false},
		{Campo: "Titulo", Columna: "titulo", Valor: nil, NoEnviada: false},
		{Campo: "FechaLimiteObservaciones", Columna: "fecha_limite_observaciones", Valor: nil, NoEnviada: false},
		{Campo: "Objetivo", Columna: "objetivo", Valor: nil, NoEnviada: false},
		{Campo: "Requisitos", Columna: "requisitos", Valor: nil, NoEnviada: false},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil, NoEnviada: false},
		{Campo: "OrdenadorGastoId", Columna: "ordenador_gasto_id", Valor: nil, NoEnviada: false},
		{Campo: "DependenciaSolicitanteId", Columna: "dependencia_solicitante_id", Valor: nil, NoEnviada: false},
		{Campo: "JustificacionSeleccion", Columna: "justificacion_seleccion", Valor: nil, NoEnviada: false},
		{Campo: "MedioPagoId", Columna: "medio_pago_id", Valor: nil, NoEnviada: false},
		{Campo: "PlanAccion", Columna: "plan_accion", Valor: nil, NoEnviada: false},
		{Campo: "ResponsableTerceroId", Columna: "responsable_tercero_id", Valor: nil, NoEnviada: false},
		{Campo: "MetodoSeleccionId", Columna: "metodo_seleccion_id", Valor: nil, NoEnviada: false},
		{Campo: "NumeroNecesidad", Columna: "numero_necesidad", Valor: nil, NoEnviada: false},
		{Campo: "DependenciaDestinoId", Columna: "dependencia_destino_id", Valor: nil, NoEnviada: false},
		{Campo: "TipoContratoId", Columna: "tipo_contrato_id", Valor: nil, NoEnviada: false},
		{Campo: "CriterioSeleccion", Columna: "criterio_seleccion", Valor: nil, NoEnviada: false},
		{Campo: "PlazoEjecucion", Columna: "plazo_ejecucion", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutHistMstSolicitudCotizacionOpcionalesNull: el cuerpo incluye cada campo opcional con null.
func TestPutHistMstSolicitudCotizacionOpcionalesNull(t *testing.T) {
	cuerpo := cuerpoHistMstSolicitudCotizacion(t)
	cuerpo["NumeroSolicitud"] = nil
	cuerpo["Vigencia"] = nil
	cuerpo["Consecutivo"] = nil
	cuerpo["FechaProcesamiento"] = nil
	cuerpo["UnidadEjecutoraId"] = nil
	cuerpo["TipoBienServicioId"] = nil
	cuerpo["Titulo"] = nil
	cuerpo["FechaLimiteObservaciones"] = nil
	cuerpo["Objetivo"] = nil
	cuerpo["Requisitos"] = nil
	cuerpo["Observaciones"] = nil
	cuerpo["OrdenadorGastoId"] = nil
	cuerpo["DependenciaSolicitanteId"] = nil
	cuerpo["JustificacionSeleccion"] = nil
	cuerpo["MedioPagoId"] = nil
	cuerpo["PlanAccion"] = nil
	cuerpo["ResponsableTerceroId"] = nil
	cuerpo["MetodoSeleccionId"] = nil
	cuerpo["NumeroNecesidad"] = nil
	cuerpo["DependenciaDestinoId"] = nil
	cuerpo["TipoContratoId"] = nil
	cuerpo["CriterioSeleccion"] = nil
	cuerpo["PlazoEjecucion"] = nil
	cuerpo["UsuarioCreacionId"] = nil
	cuerpo["UsuarioModificacionId"] = nil
	helpers.ProbarPutOpcionales(t, rutaHistMstSolicitudCotizacion, cuerpo, []helpers.CampoOpcional{
		{Campo: "NumeroSolicitud", Columna: "numero_solicitud", Valor: nil, NoEnviada: false},
		{Campo: "Vigencia", Columna: "vigencia", Valor: nil, NoEnviada: false},
		{Campo: "Consecutivo", Columna: "consecutivo", Valor: nil, NoEnviada: false},
		{Campo: "FechaProcesamiento", Columna: "fecha_procesamiento", Valor: nil, NoEnviada: false},
		{Campo: "UnidadEjecutoraId", Columna: "unidad_ejecutora_id", Valor: nil, NoEnviada: false},
		{Campo: "TipoBienServicioId", Columna: "tipo_bien_servicio_id", Valor: nil, NoEnviada: false},
		{Campo: "Titulo", Columna: "titulo", Valor: nil, NoEnviada: false},
		{Campo: "FechaLimiteObservaciones", Columna: "fecha_limite_observaciones", Valor: nil, NoEnviada: false},
		{Campo: "Objetivo", Columna: "objetivo", Valor: nil, NoEnviada: false},
		{Campo: "Requisitos", Columna: "requisitos", Valor: nil, NoEnviada: false},
		{Campo: "Observaciones", Columna: "observaciones", Valor: nil, NoEnviada: false},
		{Campo: "OrdenadorGastoId", Columna: "ordenador_gasto_id", Valor: nil, NoEnviada: false},
		{Campo: "DependenciaSolicitanteId", Columna: "dependencia_solicitante_id", Valor: nil, NoEnviada: false},
		{Campo: "JustificacionSeleccion", Columna: "justificacion_seleccion", Valor: nil, NoEnviada: false},
		{Campo: "MedioPagoId", Columna: "medio_pago_id", Valor: nil, NoEnviada: false},
		{Campo: "PlanAccion", Columna: "plan_accion", Valor: nil, NoEnviada: false},
		{Campo: "ResponsableTerceroId", Columna: "responsable_tercero_id", Valor: nil, NoEnviada: false},
		{Campo: "MetodoSeleccionId", Columna: "metodo_seleccion_id", Valor: nil, NoEnviada: false},
		{Campo: "NumeroNecesidad", Columna: "numero_necesidad", Valor: nil, NoEnviada: false},
		{Campo: "DependenciaDestinoId", Columna: "dependencia_destino_id", Valor: nil, NoEnviada: false},
		{Campo: "TipoContratoId", Columna: "tipo_contrato_id", Valor: nil, NoEnviada: false},
		{Campo: "CriterioSeleccion", Columna: "criterio_seleccion", Valor: nil, NoEnviada: false},
		{Campo: "PlazoEjecucion", Columna: "plazo_ejecucion", Valor: nil, NoEnviada: false},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: nil, NoEnviada: true},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: nil, NoEnviada: false},
	})
}

// TestPutHistMstSolicitudCotizacionOpcionalesConValor: el cuerpo incluye cada campo opcional con su valor.
func TestPutHistMstSolicitudCotizacionOpcionalesConValor(t *testing.T) {
	ejemplo := ejemploHistMstSolicitudCotizacion()
	helpers.ProbarPutOpcionales(t, rutaHistMstSolicitudCotizacion, cuerpoHistMstSolicitudCotizacion(t), []helpers.CampoOpcional{
		{Campo: "NumeroSolicitud", Columna: "numero_solicitud", Valor: helpers.Desreferenciar(ejemplo.NumeroSolicitud)},
		{Campo: "Vigencia", Columna: "vigencia", Valor: helpers.Desreferenciar(ejemplo.Vigencia)},
		{Campo: "Consecutivo", Columna: "consecutivo", Valor: helpers.Desreferenciar(ejemplo.Consecutivo)},
		{Campo: "FechaProcesamiento", Columna: "fecha_procesamiento", Valor: helpers.Desreferenciar(ejemplo.FechaProcesamiento)},
		{Campo: "UnidadEjecutoraId", Columna: "unidad_ejecutora_id", Valor: helpers.Desreferenciar(ejemplo.UnidadEjecutoraId)},
		{Campo: "TipoBienServicioId", Columna: "tipo_bien_servicio_id", Valor: helpers.Desreferenciar(ejemplo.TipoBienServicioId)},
		{Campo: "Titulo", Columna: "titulo", Valor: helpers.Desreferenciar(ejemplo.Titulo)},
		{Campo: "FechaLimiteObservaciones", Columna: "fecha_limite_observaciones", Valor: helpers.Desreferenciar(ejemplo.FechaLimiteObservaciones)},
		{Campo: "Objetivo", Columna: "objetivo", Valor: helpers.Desreferenciar(ejemplo.Objetivo)},
		{Campo: "Requisitos", Columna: "requisitos", Valor: helpers.Desreferenciar(ejemplo.Requisitos)},
		{Campo: "Observaciones", Columna: "observaciones", Valor: helpers.Desreferenciar(ejemplo.Observaciones)},
		{Campo: "OrdenadorGastoId", Columna: "ordenador_gasto_id", Valor: helpers.Desreferenciar(ejemplo.OrdenadorGastoId)},
		{Campo: "DependenciaSolicitanteId", Columna: "dependencia_solicitante_id", Valor: helpers.Desreferenciar(ejemplo.DependenciaSolicitanteId)},
		{Campo: "JustificacionSeleccion", Columna: "justificacion_seleccion", Valor: helpers.Desreferenciar(ejemplo.JustificacionSeleccion)},
		{Campo: "MedioPagoId", Columna: "medio_pago_id", Valor: helpers.Desreferenciar(ejemplo.MedioPagoId)},
		{Campo: "PlanAccion", Columna: "plan_accion", Valor: helpers.Desreferenciar(ejemplo.PlanAccion)},
		{Campo: "ResponsableTerceroId", Columna: "responsable_tercero_id", Valor: helpers.Desreferenciar(ejemplo.ResponsableTerceroId)},
		{Campo: "MetodoSeleccionId", Columna: "metodo_seleccion_id", Valor: helpers.Desreferenciar(ejemplo.MetodoSeleccionId)},
		{Campo: "NumeroNecesidad", Columna: "numero_necesidad", Valor: helpers.Desreferenciar(ejemplo.NumeroNecesidad)},
		{Campo: "DependenciaDestinoId", Columna: "dependencia_destino_id", Valor: helpers.Desreferenciar(ejemplo.DependenciaDestinoId)},
		{Campo: "TipoContratoId", Columna: "tipo_contrato_id", Valor: helpers.Desreferenciar(ejemplo.TipoContratoId)},
		{Campo: "CriterioSeleccion", Columna: "criterio_seleccion", Valor: helpers.Desreferenciar(ejemplo.CriterioSeleccion)},
		{Campo: "PlazoEjecucion", Columna: "plazo_ejecucion", Valor: helpers.Desreferenciar(ejemplo.PlazoEjecucion)},
		{Campo: "UsuarioCreacionId", Columna: "usuario_creacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioCreacionId)},
		{Campo: "UsuarioModificacionId", Columna: "usuario_modificacion_id", Valor: helpers.Desreferenciar(ejemplo.UsuarioModificacionId)},
	})
}
