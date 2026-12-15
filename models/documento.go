package models

import (
	"fmt"
	"reflect"
	"time"

	"github.com/beego/beego/v2/client/orm"
)

type Documento struct {
	Id                    int       `orm:"column(id);pk;auto"`
	TipoDocumentoId       int       `orm:"column(tipo_documento_id)"`
	Nombre                *string   `orm:"column(nombre);null" json:"Nombre,omitempty"`
	Enlace                string    `orm:"column(enlace)"`
	Activo                bool      `orm:"column(activo)"`
	FechaCreacion         time.Time `orm:"column(fecha_creacion);type(timestamp without time zone)"`
	UsuarioCreacionId     *int      `orm:"column(usuario_creacion_id);null"`
	FechaModificacion     time.Time `orm:"column(fecha_modificacion);type(timestamp without time zone);null"`
	UsuarioModificacionId *int      `orm:"column(usuario_modificacion_id);null"`
}

func (t *Documento) TableName() string {
	return "documento"
}

func init() {
	orm.RegisterModel(new(Documento))
}

// AddDocumento insert a new Documento into database and returns
// last inserted Id on success.
func AddDocumento(m *Documento) (id int64, err error) {
	o := orm.NewOrm()
	id, err = o.Insert(m)
	return
}

// GetDocumentoById retrieves Documento by Id. Returns error if
// Id doesn't exist
func GetDocumentoById(id int) (v *Documento, err error) {
	o := orm.NewOrm()
	v = &Documento{}
	// RelatedSel expande las FK, igual que en GetAllDocumento
	if err = o.QueryTable(new(Documento)).Filter("Id", id).RelatedSel().One(v); err == nil {
		return v, nil
	}
	return nil, err
}

// GetAllDocumento retrieves all Documento matches certain condition. Returns empty list if
// no records exist
// Total is the number of records matching the query filters, ignoring offset and limit.
func GetAllDocumento(query map[string]string, fields []string, sortby []string, order []string,
	offset int64, limit int64) (ml []interface{}, total int64, err error) {
	o := orm.NewOrm()
	qs := o.QueryTable(new(Documento)).RelatedSel()
	// query k=v: los nombres de campo se validan contra el modelo (ErrFiltroInvalido) y los
	// valores con | se separan en construirCondicion
	cond, err := construirCondicion(reflect.TypeOf(Documento{}), query)
	if err != nil {
		return nil, 0, err
	}
	qs = qs.SetCond(cond)
	// order by: sortby sin order se ordena ascendente; los campos inválidos y el order
	// incorrecto se rechazan con ErrSortInvalido antes de consultar la base de datos
	sortFields, err := construirOrden(reflect.TypeOf(Documento{}), sortby, order)
	if err != nil {
		return nil, 0, err
	}

	// El total se calcula antes de ordenar: PostgreSQL no admite ORDER BY en el COUNT
	total, err = qs.Count()
	if err != nil {
		return nil, 0, err
	}
	var l []Documento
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

// UpdateDocumento updates Documento by Id and returns error if
// the record to be updated doesn't exist
// columnas limits the updated columns; by default all except Id and FechaCreacion
func UpdateDocumentoById(m *Documento, columnas ...string) (err error) {
	o := orm.NewOrm()
	v := Documento{Id: m.Id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if len(columnas) == 0 {
			columnas = []string{"TipoDocumentoId", "Nombre", "Enlace", "Activo", "FechaModificacion", "UsuarioModificacionId"}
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

// DeleteDocumento deletes Documento by Id and returns error if
// the record to be deleted doesn't exist
func DeleteDocumento(id int) (err error) {
	o := orm.NewOrm()
	v := Documento{Id: id}
	// ascertain id exists in the database
	if err = o.Read(&v); err == nil {
		var num int64
		if num, err = o.Delete(&Documento{Id: id}); err == nil {
			fmt.Println("Number of records deleted in database:", num)
		}
	}
	return
}
