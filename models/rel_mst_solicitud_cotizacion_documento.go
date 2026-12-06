package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type RelMstSolicitudCotizacionDocumento struct {
	Id                       int                     `orm:"column(id);pk;auto"`
	MstSolicitudCotizacionId *MstSolicitudCotizacion `orm:"column(mst_solicitud_cotizacion_id);rel(fk)"`
	DocumentoId              *Documento              `orm:"column(documento_id);rel(fk)"`
	Activo                   bool                    `orm:"column(activo)"`
	FechaCreacion            time.Time               `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId        *int                    `orm:"column(usuario_creacion_id);null"`
	FechaModificacion        time.Time               `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId    *int                    `orm:"column(usuario_modificacion_id);null"`
}

func (t *RelMstSolicitudCotizacionDocumento) TableName() string {
	return "rel_mst_solicitud_cotizacion_documento"
}

func init() {
	orm.RegisterModel(new(RelMstSolicitudCotizacionDocumento))
}

// AddRelMstSolicitudCotizacionDocumento insert a new RelMstSolicitudCotizacionDocumento into database and returns
// last inserted Id on success.
func AddRelMstSolicitudCotizacionDocumento(m *RelMstSolicitudCotizacionDocumento) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetRelMstSolicitudCotizacionDocumentoById retrieves RelMstSolicitudCotizacionDocumento by Id. Returns error if
// Id doesn't exist
func GetRelMstSolicitudCotizacionDocumentoById(id int) (v *RelMstSolicitudCotizacionDocumento, err error) {
	o := orm.NewOrm()
	v = &RelMstSolicitudCotizacionDocumento{}
	// RelatedSel expande las FK, igual que en GetAllRelMstSolicitudCotizacionDocumento
	if err = o.QueryTable(new(RelMstSolicitudCotizacionDocumento)).Filter("Id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllRelMstSolicitudCotizacionDocumento retrieves all RelMstSolicitudCotizacionDocumento matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllRelMstSolicitudCotizacionDocumento(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(RelMstSolicitudCotizacionDocumento)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(RelMstSolicitudCotizacionDocumento{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(RelMstSolicitudCotizacionDocumento{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	// El total se calcula antes de ordenar: PostgreSQL no admite ORDER BY en el COUNT
	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []RelMstSolicitudCotizacionDocumento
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

// UpdateRelMstSolicitudCotizacionDocumento updates RelMstSolicitudCotizacionDocumento by Id and returns error if
// the record to be updated doesn't exist
// columnas limits the updated columns; by default all except Id and FechaCreacion
func UpdateRelMstSolicitudCotizacionDocumentoById(m *RelMstSolicitudCotizacionDocumento, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := RelMstSolicitudCotizacionDocumento{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"MstSolicitudCotizacionId", "DocumentoId", "Activo", "FechaModificacion", "UsuarioModificacionId"}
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

// DeleteRelMstSolicitudCotizacionDocumento deletes RelMstSolicitudCotizacionDocumento by Id and returns error if
// the record to be deleted doesn't exist
func DeleteRelMstSolicitudCotizacionDocumento(id int) (err error) {
	o := orm.NewOrm()
	v := RelMstSolicitudCotizacionDocumento{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&RelMstSolicitudCotizacionDocumento{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
