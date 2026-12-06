# corregir_paginacion

Aplica al `GetAll` de los controladores la paginación validada (grupo 3 del plan
`plans/issue-90/correcciones-crud-cotizaciones`).

## Qué cambia

| Archivo | Cambio |
|---|---|
| `controllers/paginacion.go` | Se crea con `parsearPaginacion`, que comparten los controladores. |
| `controllers/<tabla>.go`, `GetAll` | Reemplaza la lectura directa de `limit` y `offset` por `parsearPaginacion`. Un valor no válido responde 400 en JSON. |
| `controllers/<tabla>.go`, `@Param limit` y `@Param offset` | Documenta que son enteros no negativos y que `limit=0` significa sin límite. Se aplica también a controladores ya corregidos. |

Reglas:

- Sin `limit` ni `offset`, se usan 10 y 0.
- `limit` y `offset` deben ser enteros. `limit` y `offset` negativos responden 400.
- `limit=0` significa sin límite. La ORM trata 0 como valor por defecto, así que el
  controlador lo traduce a -1 (sin cláusula `LIMIT`).
- La validación ocurre antes de consultar la base de datos.

## Uso

Desde la raíz del proyecto:

```shell
go run ./scripts/corregir_paginacion
go build ./...
go test ./scripts/corregir_paginacion -count=1
```

Acepta una raíz distinta como argumento.

## Comportamiento

- **Idempotente.** Un `GetAll` ya corregido no cambia, y `paginacion.go` no se
  reescribe si existe.
- **Patrón no reconocido.** Si un `GetAll` no tiene el bloque de `limit` y `offset`
  que genera bee, el script lo omite y lo advierte por `stderr`.

## Pruebas

`main_test.go` aplica el script a `testdata/antes`, compara con `testdata/despues`
(corregido a mano, usado como oráculo), verifica la idempotencia y la advertencia ante
un `GetAll` no reconocido.
