package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type HistMstCotizacion struct {
	Id                    int                `orm:"column(id);pk;auto"`
	MstCotizacionId       *MstCotizacion     `orm:"column(mst_cotizacion_id);rel(fk);null"`
	FechaEnvio            time.Time          `orm:"column(fecha_envio);type(timestamp without time zone)"`
	Descripcion           *string            `orm:"column(descripcion);null"`
	InformacionEntrega    *string            `orm:"column(informacion_entrega);null"`
	Descuentos            *string            `orm:"column(descuentos);null"`
	Observaciones         *string            `orm:"column(observaciones);null"`
	FechaVencimiento      time.Time          `orm:"column(fecha_vencimiento);type(timestamp without time zone)"`
	SoporteCotizacion     string             `orm:"column(soporte_cotizacion);type(uuid)"`
	RegistroActual        bool               `orm:"column(registro_actual)"`
	AnteriorId            *HistMstCotizacion `orm:"column(anterior_id);rel(fk);null"`
	EstadoId              int                `orm:"column(estado_id)"`
	Activo                bool               `orm:"column(activo)"`
	FechaCreacion         time.Time          `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId     *int               `orm:"column(usuario_creacion_id);null"`
	FechaModificacion     time.Time          `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId *int               `orm:"column(usuario_modificacion_id);null"`
}

func (t *HistMstCotizacion) TableName() string {
	return "hist_mst_cotizacion"
}

func init() {
	orm.RegisterModel(new(HistMstCotizacion))
}

// AddHistMstCotizacion insert a new HistMstCotizacion into database and returns
// last inserted Id on success.
func AddHistMstCotizacion(m *HistMstCotizacion) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetHistMstCotizacionById retrieves HistMstCotizacion by Id. Returns error if
// Id doesn't exist
func GetHistMstCotizacionById(id int) (v *HistMstCotizacion, err error) {
	o := orm.NewOrm()
	v = &HistMstCotizacion{}
	// RelatedSel expande las FK, igual que en GetAllHistMstCotizacion
	if err = o.QueryTable(new(HistMstCotizacion)).Filter("Id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllHistMstCotizacion retrieves all HistMstCotizacion matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllHistMstCotizacion(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(HistMstCotizacion)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(HistMstCotizacion{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(HistMstCotizacion{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	// El total se calcula antes de ordenar: PostgreSQL no admite ORDER BY en el COUNT
	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []HistMstCotizacion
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

// UpdateHistMstCotizacion updates HistMstCotizacion by Id and returns error if
// the record to be updated doesn't exist
// columnas limits the updated columns; by default all except Id and FechaCreacion
func UpdateHistMstCotizacionById(m *HistMstCotizacion, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := HistMstCotizacion{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"MstCotizacionId", "AnteriorId", "EstadoId", "FechaEnvio", "Descripcion", "InformacionEntrega",
				"Descuentos", "Observaciones", "FechaVencimiento", "SoporteCotizacion", "RegistroActual", "Activo",
				"FechaModificacion", "UsuarioModificacionId"}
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

// DeleteHistMstCotizacion deletes HistMstCotizacion by Id and returns error if
// the record to be deleted doesn't exist
func DeleteHistMstCotizacion(id int) (err error) {
	o := orm.NewOrm()
	v := HistMstCotizacion{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&HistMstCotizacion{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
