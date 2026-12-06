# corregir_auditoria

Aplica al código de bee los cambios de auditoría del PUT (grupos 1 y 2 del plan
`plans/issue-90/correcciones-crud-cotizaciones`).

## Qué cambia

| Archivo | Cambio | Decisión |
|---|---|---|
| `models/<tabla>.go`, `Update<Modelo>ById` | `usuario_creacion_id` sale de las columnas por defecto. Se agrega solo cuando el almacenado es null y el modelo trae un valor. | D1, D2 |
| `controllers/<tabla>.go`, `Put` | Lee el registro almacenado (`almacenado, errActual :=`), fusiona el cuerpo sobre él y conserva `usuario_creacion_id` si ya tenía valor. | D2, D3 |

Los campos que el cuerpo omite (`activo`, `usuario_modificacion_id`, y los demás)
conservan su valor almacenado.

## Uso

Desde la raíz del proyecto:

```shell
go run ./scripts/corregir_auditoria
```

Acepta una raíz distinta como argumento. Después de ejecutarlo, verifique:

```shell
go build ./...
go test ./scripts/corregir_auditoria -count=1
```

## Comportamiento

- **Idempotente.** Un archivo ya corregido no cambia. Una segunda ejecución no
  emite advertencias.
- **Patrón no reconocido.** Si un `Put` no tiene la lectura `_, errActual :=
  models.Get<Modelo>ById(id)`, o un modelo no tiene el bloque por defecto de
  columnas, el script lo omite y lo advierte por `stderr`. Esos archivos se
  corrigen a mano.
- **Sin cambios de esquema.** No modifica migraciones ni `database/`.

## Pruebas

`main_test.go` aplica el script a `testdata/antes` (código de `mst_solicitud_cotizacion`
sin corregir), compara con `testdata/despues` (corregido a mano, usado como oráculo),
verifica la idempotencia y la advertencia ante un `Put` no reconocido.
