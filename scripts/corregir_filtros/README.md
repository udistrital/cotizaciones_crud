# corregir_filtros

Aplica al `GetAll` de los modelos y controladores de bee los filtros validados (grupo 4
del plan `plans/issue-90/correcciones-crud-cotizaciones`).

## Qué cambia

| Archivo | Cambio | Regla |
|---|---|---|
| `models/filtros.go` | Se crea con `construirCondicion`, `validarCampo` y `dividirValores`. No se sobrescribe si existe. | D4, D5, C5, C6 |
| `models/<modelo>.go`, `GetAll` | El bucle de filtros se reemplaza por `construirCondicion(reflect.TypeOf(<Modelo>{}), query)` y `qs.SetCond(cond)`. | D4, C5, C6 |
| `controllers/<tabla>.go`, `GetAll` | El error 400 también cubre `models.ErrFiltroInvalido`. El mensaje dice "sortby, order or query". | D4 |
| `controllers/<tabla>.go`, `@Param query` | Documenta la sintaxis de `\|` y de los valores separados por `\|`. | Swagger |

Reglas de `construirCondicion`:

- Un campo que no existe en el modelo (ni por nombre Go ni por columna) devuelve
  `ErrFiltroInvalido` sin consultar la base. Un campo relacionado (`A__B`) se valida
  recorriendo los tipos.
- Las claves se combinan con AND, en orden alfabético de la clave, para que el SQL sea
  estable.
- `__in`: los valores separados por `|` forman la lista del `IN`.
- `__contains` e `__icontains`: los valores separados por `|` se combinan con OR. Un valor
  sin `|` produce la misma condición que antes.
- `\|` dentro de un valor es un `|` literal.
- `__isnull` convierte `true` o `1` en verdadero. Otros valores son falsos.
- Para los demás operadores, el valor se usa tal cual, con `\|` convertido en `|`.

## Uso

Desde la raíz del proyecto, después de `corregir_sort`, `migrar_opcionales`,
`corregir_auditoria` y `corregir_paginacion` (ver `scripts/README.md`):

```shell
go run ./scripts/corregir_filtros
go build ./...
go test ./scripts/corregir_filtros -count=1
```

Acepta una raíz distinta como argumento.

## Prerrequisito

`models/errores_filtro.go` define `ErrFiltroInvalido`. El script no lo crea. Ese archivo
existe antes de generar las pruebas, igual que `ErrSortInvalido` en `models/orden.go`.

## Comportamiento

- **Idempotente.** Un modelo que ya usa `construirCondicion` no cambia. Un controlador que ya
  menciona `ErrFiltroInvalido` no cambia.
- **Patrón no reconocido.** Si un `GetAll` no tiene el bucle de filtros que genera bee, o un
  controlador no tiene el bloque de error o la línea `@Param query` esperada, el script lo omite
  y lo advierte por `stderr`.
- **Operadores que no están en la lista.** `operadoresFiltro` cubre los operadores de la ORM
  de beego. Un sufijo que no esté en la lista se busca como nombre de campo, así que responde
  400. Por ejemplo, `Id__foo` responde 400.

## Pruebas

`main_test.go` aplica el script a `testdata/antes` (`mst_solicitud_cotizacion` sin filtros
corregidos), compara con `testdata/despues` (corregido a mano, usado como oráculo), verifica la
idempotencia, no sobrescribe un `models/filtros.go` existente, y advierte ante un `GetAll` no
reconocido.
