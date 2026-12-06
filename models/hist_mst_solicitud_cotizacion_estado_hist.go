package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type HistMstSolicitudCotizacionEstadoHist struct {
	Id                           int                         `orm:"column(id);pk;auto"`
	ResponsableTerceroId         int                         `orm:"column(responsable_tercero_id)"`
	Justificacion                string                      `orm:"column(justificacion)"`
	EstadoHistId                 int                         `orm:"column(estado_hist_id)"`
	HistMstSolicitudCotizacionId *HistMstSolicitudCotizacion `orm:"column(hist_mst_solicitud_cotizacion_id);rel(fk)"`
	Activo                       bool                        `orm:"column(activo)"`
	FechaCreacion                time.Time                   `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId            *int                        `orm:"column(usuario_creacion_id);null"`
	FechaModificacion            time.Time                   `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId        *int                        `orm:"column(usuario_modificacion_id);null"`
}

func (t *HistMstSolicitudCotizacionEstadoHist) TableName() string {
	return "hist_mst_solicitud_cotizacion_estado_hist"
}

func init() {
	orm.RegisterModel(new(HistMstSolicitudCotizacionEstadoHist))
}

// AddHistMstSolicitudCotizacionEstadoHist insert a new HistMstSolicitudCotizacionEstadoHist into database and returns
// last inserted Id on success.
func AddHistMstSolicitudCotizacionEstadoHist(m *HistMstSolicitudCotizacionEstadoHist) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetHistMstSolicitudCotizacionEstadoHistById retrieves HistMstSolicitudCotizacionEstadoHist by Id. Returns error if
// Id doesn't exist
func GetHistMstSolicitudCotizacionEstadoHistById(id int) (v *HistMstSolicitudCotizacionEstadoHist, err error) {
	o := orm.NewOrm()
	v = &HistMstSolicitudCotizacionEstadoHist{}
	// RelatedSel expande las FK, igual que en GetAllHistMstSolicitudCotizacionEstadoHist
	if err = o.QueryTable(new(HistMstSolicitudCotizacionEstadoHist)).Filter("Id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllHistMstSolicitudCotizacionEstadoHist retrieves all HistMstSolicitudCotizacionEstadoHist matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllHistMstSolicitudCotizacionEstadoHist(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(HistMstSolicitudCotizacionEstadoHist)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(HistMstSolicitudCotizacionEstadoHist{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(HistMstSolicitudCotizacionEstadoHist{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	// El total se calcula antes de ordenar: PostgreSQL no admite ORDER BY en el COUNT
	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []HistMstSolicitudCotizacionEstadoHist
	qs = qs.OrderBy(sortFields...)
	if _, err = qs.Limit(limit, offset).All(&l, fields...); err == nil {
		if len(fields) == 0 {
			for _, v := range l {
				ml = append(ml, v)
			}
		} else {
			// trim unused fields
			for _, v := range l {
				m := make(map[string]interface{})
				val := reflect.ValueOf(v)
				for _, fname := range fields {
					m[fname] = val.FieldByName(fname).Interface()
				}
				ml = append(ml, m)
			}
		}
		return ml, total, nil
	}
	return nil, 0, err
}

// UpdateHistMstSolicitudCotizacionEstadoHist updates HistMstSolicitudCotizacionEstadoHist by Id and returns error if
// the record to be updated doesn't exist
// columnas limits the updated columns; by default all except Id and FechaCreacion
func UpdateHistMstSolicitudCotizacionEstadoHistById(m *HistMstSolicitudCotizacionEstadoHist, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := HistMstSolicitudCotizacionEstadoHist{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"ResponsableTerceroId", "Justificacion", "EstadoHistId",
				"HistMstSolicitudCotizacionId", "Activo", "FechaModificacion", "UsuarioModificacionId"}
			// usuario_creacion_id solo se asigna cuando el almacenado es null (D1); con valor no cambia (D2)
			if v.UsuarioCreacionId == nil && m.UsuarioCreacionId != nil {
				columnas = append(columnas, "UsuarioCreacionId")
			}
		}
		if num, err = o.Update(m, columnas...); err == nil {
			fmt.Println("Number of records updated in database:", num)
		}
	}
	return
}

// DeleteHistMstSolicitudCotizacionEstadoHist deletes HistMstSolicitudCotizacionEstadoHist by Id and returns error if
// the record to be deleted doesn't exist
func DeleteHistMstSolicitudCotizacionEstadoHist(id int) (err error) {
	o := orm.NewOrm()
	v := HistMstSolicitudCotizacionEstadoHist{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&HistMstSolicitudCotizacionEstadoHist{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
