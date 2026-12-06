package models

import "errors"

// ErrFiltroInvalido indica que un filtro de la consulta GetAll nombra un campo que no existe
// en el modelo. Los controladores lo traducen a HTTP 400, sin consultar la base de datos.
// Lo define el prerrequisito de filtros (grupo 4); construirCondicion lo devuelve.
var ErrFiltroInvalido = errors.New("filtro inválido: campo inexistente")
