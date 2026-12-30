// Pruebas de selección y consulta de models.ListadoVersionesSolicitud contra la
// base de datos real (tareas 1.1 a 1.8 del plan de la issue 107): prioridad por
// maestro, fallback a la versión actual, conflicto de integridad, modo estados,
// orden, paginación, filtros por visibilidad y resultados vacíos.
package integracion

import (
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/udistrital/cotizaciones_crud/models"
	"github.com/udistrital/cotizaciones_crud/tests/helpers"
)

// Identificadores de estado de prueba: estado_id no tiene FK en el esquema
// (cotizaciones_crud:database/agora_cotizaciones.sql), así que se usan ids
// arbitrarios que no coinciden con los catálogos reales.
const (
	estadoModListado    = 9101 // equivalente a MODIFICANDO_SOL_COT
	estadoRevListado    = 9102 // equivalente a EN_REVISION_ORD_COT
	estadoActualListado = 9103 // estado de la versión actual
	estadoOtroListado   = 9104 // estado que no participa en la selección
)

// vigenciaListado aísla los fixtures de los datos existentes en la base, que
// usan vigencias 2026 y 2027.
const vigenciaListado int16 = 2031

// guardarMastListado crea un maestro de solicitud activo con el creador
// indicado y programa su borrado físico al terminar la prueba. El maestro se
// crea antes que sus versiones, de modo que la limpieza en orden LIFO borra
// primero las versiones y después su llave foránea.
func guardarMastListado(t *testing.T, creador int) *models.MstSolicitudCotizacion {
	t.Helper()
	m := &models.MstSolicitudCotizacion{
		Activo:            true,
		FechaCreacion:     time.Now(),
		UsuarioCreacionId: helpers.Ptr(creador),
		FechaModificacion: time.Now(),
	}
	if _, err := models.AddMstSolicitudCotizacion(m); err != nil {
		t.Fatal("No se pudo crear MstSolicitudCotizacion:", err)
	}
	helpers.EliminarAlFinal(t, "mst_solicitud_cotizacion", m.Id)
	return m
}

// guardarVersionListado crea una versión de solicitud activa de la maestra
// indicada y programa su borrado físico al terminar la prueba. Los ajustes se
// aplican antes de guardar para fijar título, filtros de negocio u otros
// valores que varían entre versiones.
func guardarVersionListado(t *testing.T, mastId, estadoId int, registroActual bool, ajustes ...func(*models.HistMstSolicitudCotizacion)) *models.HistMstSolicitudCotizacion {
	t.Helper()
	v := &models.HistMstSolicitudCotizacion{
		MstSolicitudCotizacionId: &models.MstSolicitudCotizacion{Id: mastId},
		NumeroSolicitud:          helpers.Ptr("LIST-PRUEBA"),
		Vigencia:                 helpers.Ptr(vigenciaListado),
		EstadoId:                 estadoId,
		RegistroActual:           registroActual,
		Activo:                   true,
		FechaCreacion:            time.Now(),
		FechaModificacion:        time.Now(),
		UsuarioCreacionId:        helpers.Ptr(1),
		UsuarioModificacionId:    helpers.Ptr(1),
	}
	for _, ajustar := range ajustes {
		ajustar(v)
	}
	if _, err := models.AddHistMstSolicitudCotizacion(v); err != nil {
		t.Fatal("No se pudo crear HistMstSolicitudCotizacion:", err)
	}
	helpers.EliminarAlFinal(t, "hist_mst_solicitud_cotizacion", v.Id)
	return v
}

// conVigencia fija la vigencia de la versión.
func conVigencia(vigencia int16) func(*models.HistMstSolicitudCotizacion) {
	return func(v *models.HistMstSolicitudCotizacion) {
		v.Vigencia = helpers.Ptr(vigencia)
	}
}

// conTitulo fija el título de la versión.
func conTitulo(titulo string) func(*models.HistMstSolicitudCotizacion) {
	return func(v *models.HistMstSolicitudCotizacion) {
		v.Titulo = helpers.Ptr(titulo)
	}
}

// conUnidad fija la unidad ejecutora de la versión.
func conUnidad(unidad int) func(*models.HistMstSolicitudCotizacion) {
	return func(v *models.HistMstSolicitudCotizacion) {
		v.UnidadEjecutoraId = helpers.Ptr(unidad)
	}
}

// conTipoBien fija la clasificación de tipo de bien de la versión.
func conTipoBien(tipoBien int) func(*models.HistMstSolicitudCotizacion) {
	return func(v *models.HistMstSolicitudCotizacion) {
		v.TipoBienServicioId = helpers.Ptr(tipoBien)
	}
}

// conOrdenador fija el ordenador de gasto de la versión.
func conOrdenador(ordenador int) func(*models.HistMstSolicitudCotizacion) {
	return func(v *models.HistMstSolicitudCotizacion) {
		v.OrdenadorGastoId = helpers.Ptr(ordenador)
	}
}

// conFechas fija las fechas de apertura y cierre de la versión.
func conFechas(apertura, cierre models.Fecha) func(*models.HistMstSolicitudCotizacion) {
	return func(v *models.HistMstSolicitudCotizacion) {
		v.FechaApertura = apertura
		v.FechaCierre = cierre
	}
}

// paramsPrioritaria retorna parámetros válidos del modo prioritaria con
// visibilidad de solicitante (tercero 1, el creador de los fixtures) y la
// vigencia de prueba, para aislar el resultado de los datos existentes.
func paramsPrioritaria() models.ListadoVersionesParams {
	return models.ListadoVersionesParams{
		Modo:                models.ModoPrioritaria,
		Visibilidad:         models.VisibilidadSolicitante,
		TerceroId:           1,
		EstadoModificandoId: estadoModListado,
		EstadoRevisionId:    estadoRevListado,
		Vigencia:            helpers.Ptr(vigenciaListado),
		Pagina:              0,
		Tamanio:             10,
	}
}

// paramsEstados retorna parámetros válidos del modo estados con visibilidad de
// solicitante y la vigencia de prueba.
func paramsEstados(estados ...int) models.ListadoVersionesParams {
	return models.ListadoVersionesParams{
		Modo:        models.ModoEstados,
		Visibilidad: models.VisibilidadSolicitante,
		TerceroId:   1,
		Estados:     estados,
		Vigencia:    helpers.Ptr(vigenciaListado),
		Pagina:      0,
		Tamanio:     10,
	}
}

// contieneVersion indica si la lista contiene la versión con el Id indicado.
func contieneVersion(lista []models.VersionSolicitudListado, id int) bool {
	for _, v := range lista {
		if v.Id == id {
			return true
		}
	}
	return false
}

// idsListado retorna los Ids de versión de la lista en el orden en que se
// recibieron.
func idsListado(lista []models.VersionSolicitudListado) []int {
	ids := make([]int, 0, len(lista))
	for _, v := range lista {
		ids = append(ids, v.Id)
	}
	return ids
}

// verificarUnicaVersion exige que el listado tenga una sola fila con el Id
// indicado y el Total indicado.
func verificarUnicaVersion(t *testing.T, lista []models.VersionSolicitudListado, total int64, esperado int64, idVersion int) {
	t.Helper()
	if total != esperado {
		t.Errorf("Se esperaba Total=%d y se obtuvo %d", esperado, total)
	}
	if len(lista) != 1 {
		t.Fatalf("Se esperaba 1 versión y se obtuvo %d: %v", len(lista), idsListado(lista))
	}
	if lista[0].Id != idVersion {
		t.Errorf("Se esperaba la versión %d y se obtuvo %d", idVersion, lista[0].Id)
	}
}

// Tarea 1.1: con versión actual y versión en modificación, se elige la de
// modificación; el DTO expone los campos del listado.
func TestListadoVersionesPrioritariaEligeModificacionSobreActual(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	mast := guardarMastListado(t, 1)
	actual := guardarVersionListado(t, mast.Id, estadoActualListado, true)
	mod := guardarVersionListado(t, mast.Id, estadoModListado, false, conFechas(models.NuevaFecha(2026, 3, 1), models.NuevaFecha(2026, 4, 1)))

	lista, total, err := models.ListadoVersionesSolicitud(paramsPrioritaria())
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, mod.Id)
	if contieneVersion(lista, actual.Id) {
		t.Error("La versión actual no debía aparecer cuando hay una versión en modificación")
	}

	// El DTO expone los campos requeridos por el listado del MID
	fila := lista[0]
	if fila.MstSolicitudCotizacionId != mast.Id {
		t.Errorf("Se esperaba el maestro %d y se obtuvo %d", mast.Id, fila.MstSolicitudCotizacionId)
	}
	if fila.EstadoId != estadoModListado {
		t.Errorf("Se esperaba el estado %d y se obtuvo %d", estadoModListado, fila.EstadoId)
	}
	if fila.Vigencia == nil || *fila.Vigencia != vigenciaListado {
		t.Errorf("Se esperaba la vigencia %d y se obtuvo %v", vigenciaListado, fila.Vigencia)
	}
	if fila.NumeroSolicitud == nil || *fila.NumeroSolicitud != "LIST-PRUEBA" {
		t.Errorf("Se esperaba el número de solicitud LIST-PRUEBA y se obtuvo %v", fila.NumeroSolicitud)
	}
	if fila.FechaApertura == nil || *fila.FechaApertura != "2026-03-01" {
		t.Errorf("Se esperaba la fecha de apertura 2026-03-01 y se obtuvo %v", fila.FechaApertura)
	}
	if fila.FechaCierre == nil || *fila.FechaCierre != "2026-04-01" {
		t.Errorf("Se esperaba la fecha de cierre 2026-04-01 y se obtuvo %v", fila.FechaCierre)
	}
}

// Tarea 1.2: sin versión en modificación, se elige la de revisión antes que la
// versión actual.
func TestListadoVersionesPrioritariaEligeRevisionSobreActual(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	mast := guardarMastListado(t, 1)
	actual := guardarVersionListado(t, mast.Id, estadoActualListado, true)
	rev := guardarVersionListado(t, mast.Id, estadoRevListado, false)

	lista, total, err := models.ListadoVersionesSolicitud(paramsPrioritaria())
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, rev.Id)
	if contieneVersion(lista, actual.Id) {
		t.Error("La versión actual no debía aparecer cuando hay una versión en revisión")
	}
}

// Tarea 1.3: sin versiones en los estados prioritarios, se elige la versión
// con RegistroActual=true.
func TestListadoVersionesPrioritariaFallbackAVersionActual(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	mast := guardarMastListado(t, 1)
	actual := guardarVersionListado(t, mast.Id, estadoActualListado, true)

	lista, total, err := models.ListadoVersionesSolicitud(paramsPrioritaria())
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, actual.Id)
}

// Tarea 1.4: dos versiones activas en los estados prioritarios de una misma
// solicitud causan ErrConflictoIntegridad antes de paginar, sin elegir una
// arbitrariamente. El conflicto se acota a la visibilidad y a la vigencia de la
// petición, según el orden del diseño.
func TestListadoVersionesPrioritariaConflictoIntegridad(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// Un maestro de otro creador con conflicto no dispara error: la visibilidad
	// del solicitante se aplica antes de detectar el conflicto.
	mastOtro := guardarMastListado(t, 999)
	guardarVersionListado(t, mastOtro.Id, estadoModListado, false)
	guardarVersionListado(t, mastOtro.Id, estadoRevListado, false)

	// Un maestro con conflicto en otra vigencia tampoco dispara error: vigencia
	// se aplica antes de detectar el conflicto.
	mastOtraVigencia := guardarMastListado(t, 1)
	guardarVersionListado(t, mastOtraVigencia.Id, estadoModListado, false, conVigencia(2032))
	guardarVersionListado(t, mastOtraVigencia.Id, estadoRevListado, false, conVigencia(2032))

	params := paramsPrioritaria()
	if _, _, err := models.ListadoVersionesSolicitud(params); err != nil {
		t.Errorf("Un conflicto fuera del alcance de la visibilidad o la vigencia no debía causar error: %v", err)
	}

	// Conflicto real: una solicitud con versión en modificación y versión en
	// revisión. Se crea antes que una solicitud sin conflicto para que, con
	// tamanio=1, la página muestre solo la solicitud sin conflicto (id más
	// alto): si el conflicto se detectara después de paginar, no habría error.
	mastConflicto := guardarMastListado(t, 1)
	guardarVersionListado(t, mastConflicto.Id, estadoModListado, false)
	guardarVersionListado(t, mastConflicto.Id, estadoRevListado, false)
	mastNormal := guardarMastListado(t, 1)
	guardarVersionListado(t, mastNormal.Id, estadoModListado, false)

	params = paramsPrioritaria()
	params.Tamanio = 1
	_, _, err := models.ListadoVersionesSolicitud(params)
	if !errors.Is(err, models.ErrConflictoIntegridad) {
		t.Fatalf("Se esperaba ErrConflictoIntegridad con tamanio=1 y se obtuvo %v", err)
	}
	if !strings.Contains(err.Error(), strconv.Itoa(mastConflicto.Id)) {
		t.Error("El error de integridad debía identificar la solicitud en conflicto:", err)
	}

	// La detección no depende de la página solicitada: una página fuera del
	// rango sigue respondiendo el conflicto.
	params = paramsPrioritaria()
	params.Pagina = 100
	if _, _, err := models.ListadoVersionesSolicitud(params); !errors.Is(err, models.ErrConflictoIntegridad) {
		t.Errorf("Se esperaba ErrConflictoIntegridad en una página fuera del rango y se obtuvo %v", err)
	}

	// Dos versiones en el mismo estado prioritario también son conflicto.
	mastDoble := guardarMastListado(t, 1)
	guardarVersionListado(t, mastDoble.Id, estadoModListado, false)
	guardarVersionListado(t, mastDoble.Id, estadoModListado, false)
	if _, _, err := models.ListadoVersionesSolicitud(paramsPrioritaria()); !errors.Is(err, models.ErrConflictoIntegridad) {
		t.Errorf("Se esperaba ErrConflictoIntegridad con dos versiones en el mismo estado y se obtuvo %v", err)
	}
}

// Tarea 1.5: el modo estados devuelve todas las versiones activas que
// coinciden, admite varias versiones de un mismo maestro y no agrega la
// versión actual como fallback.
func TestListadoVersionesModoEstados(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	mast := guardarMastListado(t, 1)
	mod1 := guardarVersionListado(t, mast.Id, estadoModListado, false)
	mod2 := guardarVersionListado(t, mast.Id, estadoModListado, false)
	otra := guardarVersionListado(t, mast.Id, estadoOtroListado, false)
	actual := guardarVersionListado(t, mast.Id, estadoActualListado, true)

	// Un maestro solo con la versión actual no aparece sin fallback.
	mastSoloActual := guardarMastListado(t, 1)
	soloActual := guardarVersionListado(t, mastSoloActual.Id, estadoActualListado, true)

	lista, total, err := models.ListadoVersionesSolicitud(paramsEstados(estadoModListado))
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 2 || len(lista) != 2 {
		t.Fatalf("Se esperaban 2 versiones en modificación y se obtuvo Total=%d con %d filas: %v", total, len(lista), idsListado(lista))
	}
	if !contieneVersion(lista, mod1.Id) || !contieneVersion(lista, mod2.Id) {
		t.Errorf("Debían aparecer las dos versiones en modificación %d y %d: %v", mod1.Id, mod2.Id, idsListado(lista))
	}
	if contieneVersion(lista, otra.Id) || contieneVersion(lista, actual.Id) || contieneVersion(lista, soloActual.Id) {
		t.Errorf("Solo debían aparecer las versiones en modificación: %v", idsListado(lista))
	}

	// La versión actual aparece únicamente cuando su estado está en la lista.
	lista, total, err = models.ListadoVersionesSolicitud(paramsEstados(estadoModListado, estadoActualListado))
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 4 || len(lista) != 4 {
		t.Fatalf("Se esperaban 4 versiones (2 en modificación y 2 actuales) y se obtuvo Total=%d con %d filas: %v", total, len(lista), idsListado(lista))
	}
	if !contieneVersion(lista, actual.Id) || !contieneVersion(lista, soloActual.Id) {
		t.Errorf("Debían aparecer las versiones actuales %d y %d: %v", actual.Id, soloActual.Id, idsListado(lista))
	}
	if contieneVersion(lista, otra.Id) {
		t.Errorf("La versión en estado %d no estaba en la lista de estados: %v", estadoOtroListado, idsListado(lista))
	}
}

// El modo estados aplica visibilidad y filtros a cada versión coincidente,
// sin seleccionar una versión representativa por maestro.
func TestListadoVersionesModoEstadosAplicaFiltrosPorVersion(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	mastVisible := guardarMastListado(t, 1)
	coincidente := guardarVersionListado(t, mastVisible.Id, estadoModListado, false,
		conOrdenador(7), conUnidad(77101), conTipoBien(77201), conTitulo("Coincidencia literal"))
	noCoincideEncargado := guardarVersionListado(t, mastVisible.Id, estadoModListado, false,
		conOrdenador(8), conUnidad(77101), conTipoBien(77201), conTitulo("Coincidencia literal"))
	noCoincideVigencia := guardarVersionListado(t, mastVisible.Id, estadoModListado, false,
		conOrdenador(7), conVigencia(2032), conUnidad(77101), conTipoBien(77201), conTitulo("Coincidencia literal"))
	mastOtroSolicitante := guardarMastListado(t, 2)
	otroCreador := guardarVersionListado(t, mastOtroSolicitante.Id, estadoModListado, false,
		conOrdenador(7), conUnidad(77101), conTipoBien(77201), conTitulo("Coincidencia literal"))

	params := paramsEstados(estadoModListado)
	params.UnidadEjecutoraId = helpers.Ptr(77101)
	params.TipoBienServicioId = helpers.Ptr(77201)
	params.Busqueda = helpers.Ptr("coincidencia literal")
	lista, total, err := models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 2 || len(lista) != 2 {
		t.Fatalf("La visibilidad del solicitante y los filtros debían dejar 2 versiones; Total=%d filas=%v", total, idsListado(lista))
	}
	if !contieneVersion(lista, coincidente.Id) || !contieneVersion(lista, noCoincideEncargado.Id) ||
		contieneVersion(lista, noCoincideVigencia.Id) || contieneVersion(lista, otroCreador.Id) {
		t.Errorf("El modo estados no respetó la visibilidad del solicitante o la lista de versiones: %v", idsListado(lista))
	}

	params.Visibilidad = models.VisibilidadEncargado
	params.TerceroId = 7
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 2 || len(lista) != 2 {
		t.Fatalf("La visibilidad del encargado debía dejar 2 versiones; Total=%d filas=%v", total, idsListado(lista))
	}
	if !contieneVersion(lista, coincidente.Id) || !contieneVersion(lista, otroCreador.Id) ||
		contieneVersion(lista, noCoincideEncargado.Id) || contieneVersion(lista, noCoincideVigencia.Id) {
		t.Errorf("El modo estados no filtró cada versión por encargado y vigencia: %v", idsListado(lista))
	}
}

// Tarea 1.6: Total, orden Id desc, pagina y tamanio se aplican sobre el
// conjunto final: versiones seleccionadas por maestro en modo prioritario y
// versiones coincidentes en modo estados.
func TestListadoVersionesTotalOrdenYPaginacion(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// Cuatro solicitudes con versión actual y versión en modificación: el
	// conjunto final del modo prioritario son las cuatro versiones en
	// modificación, ordenadas por Id descendente.
	var esperadas []int
	for i := 0; i < 4; i++ {
		mast := guardarMastListado(t, 1)
		guardarVersionListado(t, mast.Id, estadoActualListado, true)
		mod := guardarVersionListado(t, mast.Id, estadoModListado, false)
		esperadas = append(esperadas, mod.Id)
	}
	// Las versiones se crearon en orden ascendente de Id.
	orden := []int{esperadas[3], esperadas[2], esperadas[1], esperadas[0]}

	params := paramsPrioritaria()
	params.Tamanio = 2
	lista, total, err := models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 4 {
		t.Errorf("Se esperaba Total=4 en la primera página y se obtuvo %d", total)
	}
	helpers.VerificarIgual(t, "Primera página priorizando Id desc", idsListado(lista), orden[:2])

	params.Pagina = 1
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 4 {
		t.Errorf("Se esperaba Total=4 en la segunda página y se obtuvo %d", total)
	}
	helpers.VerificarIgual(t, "Segunda página priorizando Id desc", idsListado(lista), orden[2:])

	// Modo estados: dos versiones de una solicitud y una de otra, con un estado
	// que no se usa en la parte prioritaria de la prueba.
	mastA := guardarMastListado(t, 1)
	est1 := guardarVersionListado(t, mastA.Id, estadoOtroListado, false)
	est2 := guardarVersionListado(t, mastA.Id, estadoOtroListado, false)
	mastB := guardarMastListado(t, 1)
	est3 := guardarVersionListado(t, mastB.Id, estadoOtroListado, false)
	esperadasEstados := []int{est3.Id, est2.Id, est1.Id}

	params = paramsEstados(estadoOtroListado)
	params.Tamanio = 2
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 3 {
		t.Errorf("Se esperaba Total=3 en la primera página de estados y se obtuvo %d", total)
	}
	helpers.VerificarIgual(t, "Primera página del modo estados", idsListado(lista), esperadasEstados[:2])

	params.Pagina = 1
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 3 {
		t.Errorf("Se esperaba Total=3 en la segunda página de estados y se obtuvo %d", total)
	}
	helpers.VerificarIgual(t, "Segunda página del modo estados", idsListado(lista), esperadasEstados[2:])
}

// Tarea 1.7: visibilidad del solicitante por el creador del maestro, aplicada
// antes de seleccionar.
func TestListadoVersionesVisibilidadSolicitante(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	mastVisible := guardarMastListado(t, 1)
	visible := guardarVersionListado(t, mastVisible.Id, estadoModListado, false)
	mastOculto := guardarMastListado(t, 2)
	oculto := guardarVersionListado(t, mastOculto.Id, estadoModListado, false)

	lista, total, err := models.ListadoVersionesSolicitud(paramsPrioritaria())
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, visible.Id)
	if contieneVersion(lista, oculto.Id) {
		t.Error("La versión del maestro de otro creador no debía aparecer con visibilidad de solicitante")
	}
}

// Tarea 1.7: visibilidad de encargado sobre la versión ya elegida; si la
// versión elegida no coincide con terceroId se excluye el maestro sin
// retroceder a otra versión.
func TestListadoVersionesVisibilidadEncargadoSinRetroceso(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	// Maestro A: la versión elegida (modificación) tiene ordenador 1.
	mastA := guardarMastListado(t, 1)
	modA := guardarVersionListado(t, mastA.Id, estadoModListado, false, conOrdenador(1))
	guardarVersionListado(t, mastA.Id, estadoActualListado, true, conOrdenador(2))

	// Maestro B: la versión elegida tiene ordenador 2, pero la actual tiene 1.
	// No debe aparecer: no se retrocede a la versión actual.
	mastB := guardarMastListado(t, 1)
	modB := guardarVersionListado(t, mastB.Id, estadoModListado, false, conOrdenador(2))
	actualB := guardarVersionListado(t, mastB.Id, estadoActualListado, true, conOrdenador(1))

	params := paramsPrioritaria()
	params.Visibilidad = models.VisibilidadEncargado
	lista, total, err := models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, modA.Id)
	if contieneVersion(lista, modB.Id) || contieneVersion(lista, actualB.Id) {
		t.Errorf("El maestro B no debía aparecer sin retroceso a la versión actual: %v", idsListado(lista))
	}
}

// Tarea 1.7: la vigencia se aplica antes de seleccionar.
func TestListadoVersionesVigenciaAntesDeSeleccionar(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	mast2031 := guardarMastListado(t, 1)
	v2031 := guardarVersionListado(t, mast2031.Id, estadoModListado, false)
	mast2032 := guardarMastListado(t, 1)
	v2032 := guardarVersionListado(t, mast2032.Id, estadoModListado, false, conVigencia(2032))

	lista, total, err := models.ListadoVersionesSolicitud(paramsPrioritaria())
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, v2031.Id)
	if contieneVersion(lista, v2032.Id) {
		t.Error("La versión con otra vigencia no debía aparecer")
	}
}

// Tarea 1.7: unidad ejecutora, clasificación y búsqueda se aplican sobre la
// versión elegida; una versión que no participa en la selección no puede hacer
// aparecer la solicitud porque coincida con el filtro.
func TestListadoVersionesFiltrosSobreVersionElegida(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	mast := guardarMastListado(t, 1)
	actual := guardarVersionListado(t, mast.Id, estadoActualListado, true,
		conTitulo("TituloActual"), conUnidad(77101), conTipoBien(77201))
	// Versión activa que no es candidata a selección (ni prioritaria ni
	// actual), con valores que sí cumplen los filtros de prueba.
	noElegida := guardarVersionListado(t, mast.Id, estadoOtroListado, false,
		conTitulo("TituloHistorico"), conUnidad(77999), conTipoBien(77999))

	// Búsqueda literal sin comodines, sin distinción de mayúsculas.
	params := paramsPrioritaria()
	params.Busqueda = helpers.Ptr("TituloHistorico")
	lista, total, err := models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 0 || len(lista) != 0 {
		t.Errorf("La versión no elegida no debía hacer aparecer la solicitud: Total=%d filas=%v", total, idsListado(lista))
	}

	params.Busqueda = helpers.Ptr("tituloactual")
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, actual.Id)

	// Unidad ejecutora sobre la versión elegida.
	params = paramsPrioritaria()
	params.UnidadEjecutoraId = helpers.Ptr(77999)
	if _, total, err = models.ListadoVersionesSolicitud(params); err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	} else if total != 0 {
		t.Errorf("La unidad de la versión no elegida no debía coincidir: Total=%d", total)
	}

	params.UnidadEjecutoraId = helpers.Ptr(77101)
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, actual.Id)

	// Clasificación de tipo de bien sobre la versión elegida.
	params = paramsPrioritaria()
	params.TipoBienServicioId = helpers.Ptr(77999)
	if _, total, err = models.ListadoVersionesSolicitud(params); err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	} else if total != 0 {
		t.Errorf("La clasificación de la versión no elegida no debía coincidir: Total=%d", total)
	}

	params.TipoBienServicioId = helpers.Ptr(77201)
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	verificarUnicaVersion(t, lista, total, 1, actual.Id)

	// La versión que no participa en la selección nunca se devuelve.
	if contieneVersion(lista, noElegida.Id) {
		t.Error("La versión que no es candidata no debía aparecer en el listado")
	}
}

// Tarea 1.8: sin coincidencias el listado queda vacío con Total=0, y una
// página fuera del rango queda vacía conservando el Total del conjunto final.
func TestListadoVersionesVacioYFueraDeRango(t *testing.T) {
	helpers.RequerirBaseDatos(t)

	for i := 0; i < 3; i++ {
		mast := guardarMastListado(t, 1)
		guardarVersionListado(t, mast.Id, estadoActualListado, true)
		guardarVersionListado(t, mast.Id, estadoModListado, false)
	}

	// Sin coincidencias: Total=0 y lista vacía.
	params := paramsPrioritaria()
	params.Vigencia = helpers.Ptr(int16(9999))
	lista, total, err := models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 0 || len(lista) != 0 {
		t.Errorf("Se esperaba Total=0 con lista vacía y se obtuvo Total=%d con %d filas", total, len(lista))
	}

	// Página fuera del rango: lista vacía con el Total del conjunto final.
	params = paramsPrioritaria()
	params.Pagina = 5
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 3 {
		t.Errorf("Se esperaba Total=3 en una página fuera del rango y se obtuvo %d", total)
	}
	if len(lista) != 0 {
		t.Errorf("Se esperaba la lista vacía y se obtuvo %v", idsListado(lista))
	}

	// Igual en modo estados.
	params = paramsEstados(estadoModListado)
	params.Pagina = 7
	params.Tamanio = 2
	lista, total, err = models.ListadoVersionesSolicitud(params)
	if err != nil {
		t.Fatal("ListadoVersionesSolicitud falló:", err)
	}
	if total != 3 {
		t.Errorf("Se esperaba Total=3 en el modo estados fuera del rango y se obtuvo %d", total)
	}
	if len(lista) != 0 {
		t.Errorf("Se esperaba la lista vacía y se obtuvo %v", idsListado(lista))
	}
}
