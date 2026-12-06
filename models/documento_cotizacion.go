package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type DocumentoCotizacion struct {
	Id                    int                 `orm:"column(id);pk;auto"`
	DocumentoRequeridoId  *DocumentoRequerido `orm:"column(documento_requerido_id);rel(fk)"`
	CotizacionId          *MstCotizacion      `orm:"column(cotizacion_id);rel(fk)"`
	DocumentoId           *Documento          `orm:"column(documento_id);rel(fk)"`
	Activo                bool                `orm:"column(activo)"`
	FechaCreacion         time.Time           `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId     *int                `orm:"column(usuario_creacion_id);null"`
	FechaModificacion     time.Time           `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId int                 `orm:"column(usuario_modificacion_id);null"`
}

func (t *DocumentoCotizacion) TableName() string {
	return "documento_cotizacion"
}

func init() {
	orm.RegisterModel(new(DocumentoCotizacion))
}

// AddDocumentoCotizacion insert a new DocumentoCotizacion into database and returns
// last inserted Id on success.
func AddDocumentoCotizacion(m *DocumentoCotizacion) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetDocumentoCotizacionById retrieves DocumentoCotizacion by Id. Returns error if
// Id doesn't exist
func GetDocumentoCotizacionById(id int) (v *DocumentoCotizacion, err error) {
	o := orm.NewOrm()
	v = &DocumentoCotizacion{}
	// RelatedSel expande las FK, igual que en GetAllDocumentoCotizacion
	if err = o.QueryTable(new(DocumentoCotizacion)).Filter("Id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllDocumentoCotizacion retrieves all DocumentoCotizacion matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllDocumentoCotizacion(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(DocumentoCotizacion)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(DocumentoCotizacion{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(DocumentoCotizacion{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	// El total se calcula antes de ordenar: PostgreSQL no admite ORDER BY en el COUNT
	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []DocumentoCotizacion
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

// UpdateDocumentoCotizacion updates DocumentoCotizacion by Id and returns error if
// the record to be updated doesn't exist
// columnas limits the updated columns; by default all except Id and FechaCreacion
func UpdateDocumentoCotizacionById(m *DocumentoCotizacion, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := DocumentoCotizacion{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"DocumentoRequeridoId", "CotizacionId", "DocumentoId", "Activo", "FechaModificacion", "UsuarioModificacionId"}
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

// DeleteDocumentoCotizacion deletes DocumentoCotizacion by Id and returns error if
// the record to be deleted doesn't exist
func DeleteDocumentoCotizacion(id int) (err error) {
	o := orm.NewOrm()
	v := DocumentoCotizacion{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&DocumentoCotizacion{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
