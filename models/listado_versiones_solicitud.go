package models

import (
	"errors"
	"fmt"
	"math"
	"strings"

	"github.com/beego/beego/v2/client/orm"
)

// Modos de selección del listado de versiones de solicitud.
const (
	// ModoPrioritaria elige una sola versión por solicitud: la de
	// MODIFICANDO_SOL_COT, si existe; si no, la de EN_REVISION_ORD_COT; si
	// tampoco, la versión actual (RegistroActual=true). Responde
	// ErrConflictoIntegridad si una solicitud tiene más de una versión activa
	// en los dos estados prioritarios.
	ModoPrioritaria = "prioritaria"
	// ModoEstados devuelve todas las versiones activas cuyo estado esté en la
	// lista recibida, sin elegir una versión por solicitud y sin detectar
	// conflictos.
	ModoEstados = "estados"
)

// Modos de visibilidad del listado de versiones de solicitud.
const (
	// VisibilidadSolicitante acota el alcance a las solicitudes cuyo maestro
	// fue creado por el tercero indicado; se aplica antes de seleccionar y
	// también acota la detección de conflictos.
	VisibilidadSolicitante = "solicitante"
	// VisibilidadEncargado filtra por el ordenador de gasto de la versión ya
	// elegida en modo prioritaria (sin retroceder a otra versión) y de cada
	// versión coincidente en modo estados; no acota la detección de conflictos.
	VisibilidadEncargado = "encargado"
)

// ErrConflictoIntegridad indica que una solicitud tiene más de una versión
// activa en los estados prioritarios dentro del alcance de la petición. El
// listado no elige una versión arbitraria: el controlador lo traduce a HTTP
// 409 con el mensaje del error, que identifica las solicitudes en conflicto.
var ErrConflictoIntegridad = errors.New("conflicto de integridad: la solicitud tiene más de una versión prioritaria activa")

// ListadoVersionesParams reúne los parámetros del listado de versiones. El
// controlador los recibe de la consulta HTTP, aplica los valores por omisión
// (pagina 0, tamanio 10) y valida rangos y modos antes de consultar; esta
// función solo construye la sentencia con los valores recibidos.
type ListadoVersionesParams struct {
	Modo                string  // ModoPrioritaria o ModoEstados
	Visibilidad         string  // VisibilidadSolicitante o VisibilidadEncargado
	TerceroId           int     // tercero de la visibilidad; requerido
	EstadoModificandoId int     // estado MODIFICANDO_SOL_COT; requerido en modo prioritaria
	EstadoRevisionId    int     // estado EN_REVISION_ORD_COT; requerido en modo prioritaria
	Estados             []int   // estados a listar; requerido en modo estados
	Vigencia            *int16  // vigencia opcional de las versiones
	UnidadEjecutoraId   *int    // unidad ejecutora opcional de la versión elegida
	TipoBienServicioId  *int    // clasificación opcional de la versión elegida
	Busqueda            *string // subtítulo literal opcional, sin distinción de mayúsculas
	Pagina              int     // página base 0
	Tamanio             int     // tamaño de página, entre 1 y 100
}

// VersionSolicitudListado es la fila del listado de versiones que expone el
// endpoint. Las fechas usan el formato 2006-01-02 y los campos opcionales
// quedan en nil cuando la columna es NULL.
type VersionSolicitudListado struct {
	Id                       int
	MstSolicitudCotizacionId int
	EstadoId                 int
	NumeroSolicitud          *string
	Vigencia                 *int16
	UnidadEjecutoraId        *int
	TipoBienServicioId       *int
	Titulo                   *string
	FechaApertura            *string
	FechaCierre              *string
	DependenciaSolicitanteId *int
}

// ListadoVersionesResponse representa el envelope estándar del listado de
// versiones. Total cuenta las filas filtradas antes de aplicar la paginación.
type ListadoVersionesResponse struct {
	Success bool                      `json:"Success"`
	Status  string                    `json:"Status"`
	Message string                    `json:"Message"`
	Data    []VersionSolicitudListado `json:"Data"`
	Total   int64                     `json:"Total"`
}

// filaListadoVersiones es la fila interna de la consulta: el DTO más las
// columnas de Total y conflicto que la sentencia agrega a cada fila. Beego la
// lee por nombre de columna; el struct no está registrado en la ORM.
type filaListadoVersiones struct {
	Id                       int     `orm:"column(id)"`
	MstSolicitudCotizacionId int     `orm:"column(mst_solicitud_cotizacion_id)"`
	EstadoId                 int     `orm:"column(estado_id)"`
	NumeroSolicitud          *string `orm:"column(numero_solicitud)"`
	Vigencia                 *int16  `orm:"column(vigencia)"`
	UnidadEjecutoraId        *int    `orm:"column(unidad_ejecutora_id)"`
	TipoBienServicioId       *int    `orm:"column(tipo_bien_servicio_id)"`
	Titulo                   *string `orm:"column(titulo)"`
	FechaApertura            *string `orm:"column(fecha_apertura)"`
	FechaCierre              *string `orm:"column(fecha_cierre)"`
	DependenciaSolicitanteId *int    `orm:"column(dependencia_solicitante_id)"`
	Total                    int64   `orm:"column(total)"`
	Conflicto                int64   `orm:"column(conflicto)"`
	ConflictoIds             string  `orm:"column(conflicto_ids)"`
}

// ListadoVersionesSolicitud retorna las versiones de solicitud que cumplen los
// parámetros indicados y el Total del conjunto final (antes de paginar). En
// modo prioritaria retorna ErrConflictoIntegridad —sin lista— cuando una
// solicitud del alcance de la petición tiene más de una versión activa en los
// estados prioritarios, aunque el conflicto no caiga en la página pedida. Los
// parámetros se validan en el controlador antes de llamar esta función.
func ListadoVersionesSolicitud(p ListadoVersionesParams) ([]VersionSolicitudListado, int64, error) {
	consulta, args, err := construirListadoVersiones(p)
	if err != nil {
		return nil, 0, err
	}
	var filas []filaListadoVersiones
	if _, err := orm.NewOrm().Raw(consulta, args...).QueryRows(&filas); err != nil {
		return nil, 0, err
	}
	if len(filas) == 0 {
		// La sentencia siempre produce al menos la fila de g; se responde
		// vacío ante un resultado inesperado.
		return []VersionSolicitudListado{}, 0, nil
	}
	total := filas[0].Total
	// El conflicto se detecta antes de paginar: una página vacía o fuera del
	// rango no lo oculta.
	if filas[0].Conflicto > 0 {
		return nil, total, fmt.Errorf("%w (solicitudes: %s)", ErrConflictoIntegridad, filas[0].ConflictoIds)
	}
	// Con la página vacía, la fila única solo aporta el Total: p.id es NULL y
	// el Id escaneado queda en 0.
	if filas[0].Id == 0 {
		return []VersionSolicitudListado{}, total, nil
	}
	lista := make([]VersionSolicitudListado, 0, len(filas))
	for _, f := range filas {
		lista = append(lista, VersionSolicitudListado{
			Id:                       f.Id,
			MstSolicitudCotizacionId: f.MstSolicitudCotizacionId,
			EstadoId:                 f.EstadoId,
			NumeroSolicitud:          f.NumeroSolicitud,
			Vigencia:                 f.Vigencia,
			UnidadEjecutoraId:        f.UnidadEjecutoraId,
			TipoBienServicioId:       f.TipoBienServicioId,
			Titulo:                   f.Titulo,
			FechaApertura:            f.FechaApertura,
			FechaCierre:              f.FechaCierre,
			DependenciaSolicitanteId: f.DependenciaSolicitanteId,
		})
	}
	return lista, total, nil
}

// construirListadoVersiones retorna la sentencia única del listado y sus
// argumentos en el orden textual en que aparecen los marcadores ?. La
// sentencia empieza por SELECT y nombra las columnas del resultado en la lista
// de selección externa, de modo que el controlador falso de pruebas pueda
// leerlas.
func construirListadoVersiones(p ListadoVersionesParams) (string, []interface{}, error) {
	switch p.Modo {
	case ModoPrioritaria:
		return construirPrioritaria(p)
	case ModoEstados:
		return construirEstados(p)
	default:
		return "", nil, fmt.Errorf("modo de listado no reconocido: %q", p.Modo)
	}
}

// construirPrioritaria arma la sentencia del modo prioritaria: detecta el
// conflicto de integridad y pagina las versiones elegidas por prioridad. El
// orden de los argumentos es: Total (conjunto final), conflicto, página
// (conjunto final otra vez), límite y desplazamiento.
func construirPrioritaria(p ListadoVersionesParams) (string, []interface{}, error) {
	if err := validarVisibilidad(p); err != nil {
		return "", nil, err
	}
	final, argsFinal := versionFinalPrioritaria(p)
	conflicto, argsConflicto := conflictoPrioritaria(p)

	// g es una fila única: el Total se cuenta sobre el conjunto final y el
	// conflicto sobre los maestros con más de una versión prioritaria activa.
	g := "SELECT (SELECT count(*) FROM (" + final + ") z) AS total, k.conflicto, k.conflicto_ids " +
		"FROM (SELECT count(*) AS conflicto, COALESCE(string_agg(x.mst_id::text, ','), '') AS conflicto_ids FROM (" + conflicto + ") x) k"
	pagina := "SELECT " + columnasListado("f", true) + " FROM (" + final + ") f ORDER BY f.id DESC LIMIT ? OFFSET ?"
	consulta := "SELECT " + columnasListado("p", false) + ", g.total, g.conflicto, g.conflicto_ids " +
		"FROM (" + g + ") g LEFT JOIN (" + pagina + ") p ON true ORDER BY p.id DESC"

	args := append([]interface{}{}, argsFinal...)
	args = append(args, argsConflicto...)
	args = append(args, argsFinal...)
	args = append(args, int64(p.Tamanio), int64(offsetPagina(p)))
	return consulta, args, nil
}

// construirEstados arma la sentencia del modo estados: pagina las versiones
// activas cuyo estado esté en la lista, sin selección por solicitud y con
// conflicto fijo en 0. El orden de los argumentos es: conjunto final dos veces
// (Total y página), límite y desplazamiento.
func construirEstados(p ListadoVersionesParams) (string, []interface{}, error) {
	if err := validarVisibilidad(p); err != nil {
		return "", nil, err
	}
	if len(p.Estados) == 0 {
		return "", nil, errors.New("el modo estados requiere al menos un estado")
	}
	final, argsFinal := versionFinalEstados(p)

	g := "SELECT (SELECT count(*) FROM (" + final + ") z) AS total, 0 AS conflicto, '' AS conflicto_ids"
	pagina := "SELECT " + columnasListado("f", true) + " FROM (" + final + ") f ORDER BY f.id DESC LIMIT ? OFFSET ?"
	consulta := "SELECT " + columnasListado("p", false) + ", g.total, g.conflicto, g.conflicto_ids " +
		"FROM (" + g + ") g LEFT JOIN (" + pagina + ") p ON true ORDER BY p.id DESC"

	args := append([]interface{}{}, argsFinal...)
	args = append(args, argsFinal...)
	args = append(args, int64(p.Tamanio), int64(offsetPagina(p)))
	return consulta, args, nil
}

// validarVisibilidad exige una visibilidad del conjunto cerrado, para que un
// valor desconocido no amplíe el alcance de la consulta.
func validarVisibilidad(p ListadoVersionesParams) error {
	if p.Visibilidad != VisibilidadSolicitante && p.Visibilidad != VisibilidadEncargado {
		return fmt.Errorf("visibilidad no reconocida: %q", p.Visibilidad)
	}
	return nil
}

// versionFinalPrioritaria retorna el conjunto final del modo prioritaria y sus
// argumentos: una versión por solicitud elegida por prioridad (modificación,
// revisión, versión actual; empates por Id descendente) con los filtros de
// negocio y la visibilidad de encargado aplicados sobre esa versión elegida.
// El orden de los argumentos es: prioridad y estado de las candidatas, alcance
// (vigencia y solicitante) y después los filtros sobre la versión elegida.
func versionFinalPrioritaria(p ListadoVersionesParams) (string, []interface{}) {
	alcance, argsAlcance := condicionesAlcance(p)

	candidatas := "SELECT " + columnasListado("h", false) + ", h.ordenador_gasto_id, " +
		"ROW_NUMBER() OVER (PARTITION BY h.mst_solicitud_cotizacion_id " +
		"ORDER BY CASE WHEN h.estado_id = ? THEN 0 WHEN h.estado_id = ? THEN 1 WHEN h.registro_actual THEN 2 ELSE 3 END, h.id DESC) AS rn " +
		"FROM hist_mst_solicitud_cotizacion h " +
		"JOIN mst_solicitud_cotizacion m ON m.id = h.mst_solicitud_cotizacion_id " +
		"WHERE h.activo = true AND m.activo = true AND (h.estado_id IN (?, ?) OR h.registro_actual = true)" + alcance

	args := []interface{}{p.EstadoModificandoId, p.EstadoRevisionId, p.EstadoModificandoId, p.EstadoRevisionId}
	args = append(args, argsAlcance...)

	filtros := ""
	if p.Visibilidad == VisibilidadEncargado {
		filtros += " AND c.ordenador_gasto_id = ?"
		args = append(args, p.TerceroId)
	}
	if p.UnidadEjecutoraId != nil {
		filtros += " AND c.unidad_ejecutora_id = ?"
		args = append(args, *p.UnidadEjecutoraId)
	}
	if p.TipoBienServicioId != nil {
		filtros += " AND c.tipo_bien_servicio_id = ?"
		args = append(args, *p.TipoBienServicioId)
	}
	if p.Busqueda != nil && *p.Busqueda != "" {
		filtros += " AND strpos(lower(c.titulo), lower(?)) > 0"
		args = append(args, *p.Busqueda)
	}

	final := "SELECT " + columnasListado("c", false) + " FROM (" + candidatas + ") c WHERE c.rn = 1" + filtros
	return final, args
}

// versionFinalEstados retorna el conjunto final del modo estados y sus
// argumentos: cada versión activa cuyo estado esté en la lista, con el alcance
// y los filtros (incluida la visibilidad de encargado) aplicados sobre cada
// versión. El orden de los argumentos es: estados, alcance y filtros.
func versionFinalEstados(p ListadoVersionesParams) (string, []interface{}) {
	alcance, argsAlcance := condicionesAlcance(p)

	marcas := make([]string, len(p.Estados))
	args := make([]interface{}, 0, len(p.Estados)+4)
	for i, estado := range p.Estados {
		marcas[i] = "?"
		args = append(args, estado)
	}

	consulta := "SELECT " + columnasListado("h", false) +
		" FROM hist_mst_solicitud_cotizacion h" +
		" JOIN mst_solicitud_cotizacion m ON m.id = h.mst_solicitud_cotizacion_id" +
		" WHERE h.activo = true AND m.activo = true AND h.estado_id IN (" + strings.Join(marcas, ", ") + ")" + alcance
	args = append(args, argsAlcance...)

	if p.Visibilidad == VisibilidadEncargado {
		consulta += " AND h.ordenador_gasto_id = ?"
		args = append(args, p.TerceroId)
	}
	if p.UnidadEjecutoraId != nil {
		consulta += " AND h.unidad_ejecutora_id = ?"
		args = append(args, *p.UnidadEjecutoraId)
	}
	if p.TipoBienServicioId != nil {
		consulta += " AND h.tipo_bien_servicio_id = ?"
		args = append(args, *p.TipoBienServicioId)
	}
	if p.Busqueda != nil && *p.Busqueda != "" {
		consulta += " AND strpos(lower(h.titulo), lower(?)) > 0"
		args = append(args, *p.Busqueda)
	}
	return consulta, args
}

// conflictoPrioritaria retorna la subconsulta de maestros con más de una
// versión activa en los dos estados prioritarios dentro del alcance de la
// petición (versiones y maestros activos, vigencia y visibilidad de
// solicitante). No se acota por la visibilidad de encargado ni por los filtros
// de negocio: esos filtros se aplican después de elegir la versión. El orden
// de los argumentos es: estados prioritarios y alcance.
func conflictoPrioritaria(p ListadoVersionesParams) (string, []interface{}) {
	alcance, argsAlcance := condicionesAlcance(p)
	conflicto := "SELECT h.mst_solicitud_cotizacion_id AS mst_id " +
		"FROM hist_mst_solicitud_cotizacion h " +
		"JOIN mst_solicitud_cotizacion m ON m.id = h.mst_solicitud_cotizacion_id " +
		"WHERE h.activo = true AND m.activo = true AND h.estado_id IN (?, ?)" + alcance +
		" GROUP BY h.mst_solicitud_cotizacion_id HAVING count(*) > 1"
	args := []interface{}{p.EstadoModificandoId, p.EstadoRevisionId}
	args = append(args, argsAlcance...)
	return conflicto, args
}

// condicionesAlcance retorna el fragmento WHERE y los argumentos que limitan
// el alcance de cualquier subconsulta: vigencia opcional y, en visibilidad de
// solicitante, el creador del maestro. Usa los alias h (versión) y m (maestro)
// de las sentencias que la incorporan. La visibilidad de encargado se aplica
// después de seleccionar, por lo que no forma parte del alcance.
func condicionesAlcance(p ListadoVersionesParams) (string, []interface{}) {
	var fragmento strings.Builder
	var args []interface{}
	if p.Vigencia != nil {
		fragmento.WriteString(" AND h.vigencia = ?")
		args = append(args, *p.Vigencia)
	}
	if p.Visibilidad == VisibilidadSolicitante {
		fragmento.WriteString(" AND m.usuario_creacion_id = ?")
		args = append(args, p.TerceroId)
	}
	return fragmento.String(), args
}

// columnasListado retorna las columnas del DTO con el alias indicado,
// separadas por coma y espacio (el controlador falso de pruebas parsea esa
// lista para nombrar las columnas de la fila). Con fechas=true convierte las
// columnas date a texto en formato 2006-01-02, que es el formato del JSON.
func columnasListado(alias string, fechas bool) string {
	fechaApertura := alias + ".fecha_apertura"
	fechaCierre := alias + ".fecha_cierre"
	if fechas {
		fechaApertura = "to_char(" + alias + ".fecha_apertura, 'YYYY-MM-DD') AS fecha_apertura"
		fechaCierre = "to_char(" + alias + ".fecha_cierre, 'YYYY-MM-DD') AS fecha_cierre"
	}
	return strings.Join([]string{
		alias + ".id",
		alias + ".mst_solicitud_cotizacion_id",
		alias + ".estado_id",
		alias + ".numero_solicitud",
		alias + ".vigencia",
		alias + ".unidad_ejecutora_id",
		alias + ".tipo_bien_servicio_id",
		alias + ".titulo",
		fechaApertura,
		fechaCierre,
		alias + ".dependencia_solicitante_id",
	}, ", ")
}

// offsetPagina calcula el desplazamiento de la página: pagina por tamanio,
// sin desbordar int64 (se limita al máximo cuando el producto no cabe).
func offsetPagina(p ListadoVersionesParams) int64 {
	if p.Pagina <= 0 || p.Tamanio <= 0 {
		return 0
	}
	if int64(p.Pagina) > math.MaxInt64/int64(p.Tamanio) {
		return math.MaxInt64
	}
	return int64(p.Pagina) * int64(p.Tamanio)
}
