package models

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/beego/beego/v2/client/orm"
)

// operadoresFiltro son los operadores de la ORM que pueden seguir al nombre del campo en un
// filtro (campo__operador). Un sufijo que no esté aquí se trata como un nombre de campo.
var operadoresFiltro = map[string]bool{
	"exact": true, "iexact": true, "contains": true, "icontains": true,
	"gt": true, "gte": true, "lt": true, "lte": true,
	"startswith": true, "istartswith": true, "endswith": true, "iendswith": true,
	"in": true, "isnull": true, "regex": true, "iregex": true,
	"year": true, "month": true, "day": true, "week_day": true,
	"hour": true, "minute": true, "second": true,
}

// separadorValores separa los valores de un filtro: Id__in:1|2 y campo__icontains:a|b. Para
// escribir un | literal se usa \|.
const separadorValores = "|"

// dividirValores separa el valor por | y devuelve las partes. \| dentro del valor es un |
// literal y no separa.
func dividirValores(valor string) []string {
	var partes []string
	var actual strings.Builder
	for i := 0; i < len(valor); i++ {
		switch {
		case valor[i] == '\\' && i+1 < len(valor) && string(valor[i+1]) == separadorValores:
			actual.WriteString(separadorValores)
			i++
		case string(valor[i]) == separadorValores:
			partes = append(partes, actual.String())
			actual.Reset()
		default:
			actual.WriteByte(valor[i])
		}
	}
	return append(partes, actual.String())
}

// nombreColumna devuelve el nombre de la columna de una etiqueta orm, o "" si no tiene.
func nombreColumna(etiqueta string) string {
	i := strings.Index(etiqueta, "column(")
	if i < 0 {
		return ""
	}
	resto := etiqueta[i+len("column("):]
	if j := strings.Index(resto, ")"); j >= 0 {
		return resto[:j]
	}
	return ""
}

// buscarCampo busca un campo del struct por su nombre en Go o por el nombre de su columna.
func buscarCampo(tipo reflect.Type, nombre string) (reflect.StructField, bool) {
	for i := 0; i < tipo.NumField(); i++ {
		campo := tipo.Field(i)
		if campo.Name == nombre || nombreColumna(campo.Tag.Get("orm")) == nombre {
			return campo, true
		}
	}
	return reflect.StructField{}, false
}

// validarCampo comprueba que cada segmento de la ruta (Campo o Campo__Subcampo) exista en el
// modelo. Un último segmento que sea operador se acepta sin buscarlo como campo. Un nombre que
// no existe devuelve un error que envuelve ErrFiltroInvalido.
func validarCampo(tipo reflect.Type, ruta []string) error {
	for i, segmento := range ruta {
		if i > 0 && i == len(ruta)-1 && operadoresFiltro[segmento] {
			return nil
		}
		for tipo.Kind() == reflect.Ptr {
			tipo = tipo.Elem()
		}
		if tipo.Kind() != reflect.Struct {
			return fmt.Errorf("%w: %s", ErrFiltroInvalido, strings.Join(ruta, "__"))
		}
		campo, ok := buscarCampo(tipo, segmento)
		if !ok {
			return fmt.Errorf("%w: %s", ErrFiltroInvalido, segmento)
		}
		tipo = campo.Type
	}
	return nil
}

// construirCondicion convierte los filtros de GetAll en una condición de la ORM. Las claves se
// recorren en orden para que la sentencia SQL sea estable. Las claves se combinan con AND. En
// __in, los valores separados por | son una lista. En __contains e __icontains, los valores
// separados por | se combinan con OR. Un campo que no existe devuelve un error que envuelve
// ErrFiltroInvalido, sin construir ninguna condición.
func construirCondicion(tipo reflect.Type, query map[string]string) (*orm.Condition, error) {
	claves := make([]string, 0, len(query))
	for clave := range query {
		claves = append(claves, clave)
	}
	sort.Strings(claves)
	cond := orm.NewCondition()
	for _, clave := range claves {
		valor := query[clave]
		// rewrite dot-notation to Object__Attribute
		expr := strings.ReplaceAll(clave, ".", "__")
		ruta := strings.Split(expr, "__")
		if err := validarCampo(tipo, ruta); err != nil {
			return nil, err
		}
		operador := ""
		if len(ruta) > 1 && operadoresFiltro[ruta[len(ruta)-1]] {
			operador = ruta[len(ruta)-1]
		}
		partes := dividirValores(valor)
		switch {
		case operador == "isnull":
			cond = cond.And(expr, valor == "true" || valor == "1")
		case operador == "in":
			cond = cond.And(expr, partes)
		case (operador == "contains" || operador == "icontains") && len(partes) > 1:
			grupo := orm.NewCondition()
			for _, parte := range partes {
				grupo = grupo.Or(expr, parte)
			}
			cond = cond.AndCond(grupo)
		case operador == "contains" || operador == "icontains":
			cond = cond.And(expr, partes[0])
		default:
			cond = cond.And(expr, strings.ReplaceAll(valor, `\|`, separadorValores))
		}
	}
	return cond, nil
}
