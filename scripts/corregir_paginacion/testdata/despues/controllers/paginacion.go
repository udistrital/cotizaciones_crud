package controllers

import (
	"errors"
	"strconv"

	beego "github.com/beego/beego/v2/server/web"
)

// ErrPaginacionInvalida indica que limit u offset de la consulta no son válidos.
var ErrPaginacionInvalida = errors.New("paginación inválida")

// parsearPaginacion lee limit y offset de la consulta. Sin valor usa 10 y 0. limit=0
// significa sin límite y se devuelve como -1, porque la ORM trata 0 como valor por
// defecto. Un valor que no es entero, un limit negativo o un offset negativo devuelven
// ErrPaginacionInvalida.
func parsearPaginacion(c *beego.Controller) (limit, offset int64, err error) {
	limit = 10
	if v := c.GetString("limit"); v != "" {
		n, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || n < 0 {
			return 0, 0, ErrPaginacionInvalida
		}
		if n == 0 {
			n = -1
		}
		limit = n
	}
	if v := c.GetString("offset"); v != "" {
		n, perr := strconv.ParseInt(v, 10, 64)
		if perr != nil || n < 0 {
			return 0, 0, ErrPaginacionInvalida
		}
		offset = n
	}
	return limit, offset, nil
}
