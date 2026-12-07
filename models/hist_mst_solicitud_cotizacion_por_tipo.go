package models

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/beego/beego/v2/client/orm"
	"github.com/lib/pq"
)

// ErrTipoInvalido indica que el tipo pedido no es BIEN, SERVICIO ni MIXTO.
// Los controladores lo traducen a HTTP 400.
var ErrTipoInvalido = errors.New("tipo inválido: debe ser BIEN, SERVICIO o MIXTO")

// ParsearIdsTipo convierte una lista de IDs de tipo_bien_servicio separada por comas en
// IDs enteros positivos. Los espacios alrededor de cada ID se ignoran y los elementos
// vacíos se omiten. Un valor vacío devuelve una lista vacía sin error. Cualquier otro
// elemento que no sea un entero positivo devuelve error.
func ParsearIdsTipo(valor string) ([]int64, error) {
	ids := []int64{}
	for _, parte := range strings.Split(valor, ",") {
		parte = strings.TrimSpace(parte)
		if parte == "" {
			continue
		}
		id, err := strconv.ParseInt(parte, 10, 64)
		if err != nil || id <= 0 {
			return nil, fmt.Errorf("id de tipo de bien o servicio inválido: %q", parte)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

// literalArreglo devuelve la lista de IDs como literal de arreglo de PostgreSQL, por ejemplo
// {1,2}. Se envía como texto y no como slice, porque el ORM expande los slices en un
// argumento por elemento.
func literalArreglo(ids []int64) string {
	valor, _ := pq.Int64Array(ids).Value()
	return valor.(string)
}

// GetAllHistMstSolicitudCotizacionPorTipo devuelve la página de solicitudes vigentes cuya
// clase coincide con tipo, y el total de solicitudes del filtro.
//
// tipo es BIEN, SERVICIO o MIXTO. BIEN exige que todos los detalles vigentes pertenezcan a
// bien, lista de la que se toman los IDs de bien; SERVICIO hace lo mismo con servicio.
// MIXTO exige al menos dos tipos distintos por ID, sin usar las listas. Supuesto vigente: bien y
// servicio son dos tipos distintos, y la clasificación BIEN, SERVICIO y MIXTO se apoya en ese
// supuesto. Si aparecen varios tipos de bien o de servicio, la clasificación debe revisarse.
// Solo cuentan las versiones vigentes y activos del maestro, las relaciones activas y los detalles vigentes y activos.
//
// La página sale ordenada por Id descendente. Un tipo distinto de los tres valores
// devuelve ErrTipoInvalido sin consultar la base de datos.
//
// limit se usa como LIMIT literal: debe ser mayor que cero. El modelo no interpreta cero
// como sin límite, porque la consulta usa SQL directo y no la omisión de LIMIT del ORM. El
// controlador traduce limit=0 al máximo entero antes de llamar a esta función.
func GetAllHistMstSolicitudCotizacionPorTipo(tipo string, bien, servicio []int64, offset, limit int64) ([]interface{}, int64, error) {
	var condicion string
	var argsCondicion []interface{}
	switch tipo {
	case "BIEN":
		condicion = "bool_and(d.tipo_bien_servicio_id = ANY(?))"
		argsCondicion = []interface{}{literalArreglo(bien)}
	case "SERVICIO":
		condicion = "bool_and(d.tipo_bien_servicio_id = ANY(?))"
		argsCondicion = []interface{}{literalArreglo(servicio)}
	case "MIXTO":
		condicion = "COUNT(DISTINCT d.tipo_bien_servicio_id) >= 2"
	default:
		return nil, 0, ErrTipoInvalido
	}

	// Ids de las solicitudes del filtro: una fila por maestro vigente.
	base := `SELECT m.id
FROM hist_mst_solicitud_cotizacion m
JOIN rel_hist_mst_det_solicitud_cotizacion r ON r.maestro_id = m.id AND r.activo = true
JOIN hist_det_solicitud_cotizacion d ON d.id = r.detalle_id AND d.registro_actual = true AND d.activo = true
WHERE m.registro_actual = true AND m.activo = true
GROUP BY m.id
HAVING ` + condicion

	o := orm.NewOrm()
	var total int64
	if err := o.Raw(`SELECT COUNT(*) FROM (`+base+`) t`, argsCondicion...).QueryRow(&total); err != nil {
		return nil, 0, err
	}

	argsPagina := append(append([]interface{}{}, argsCondicion...), limit, offset)
	var l []HistMstSolicitudCotizacion
	if _, err := o.Raw(`SELECT m.* FROM hist_mst_solicitud_cotizacion m
WHERE m.id IN (`+base+`)
ORDER BY m.id DESC
LIMIT ? OFFSET ?`, argsPagina...).QueryRows(&l); err != nil {
		return nil, 0, err
	}

	ml := make([]interface{}, 0, len(l))
	for _, v := range l {
		ml = append(ml, v)
	}
	return ml, total, nil
}
