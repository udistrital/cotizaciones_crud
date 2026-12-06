# Scripts del CRUD de cotizaciones

Este documento indica el orden de ejecución de los scripts de `scripts/` y qué
depende de qué. Todos se ejecutan desde la raíz del proyecto, con `go run`.

## Resumen

| Script | Qué hace | Modifica | Depende de | Idempotente |
|---|---|---|---|---|
| `corregir_sort` | Agrega ordenamiento validado a `GetAll` (`ErrSortInvalido`, `construirOrden`) | `models/orden.go` (crea), modelos y controladores con `GetAll` | Código generado por bee | Sí |
| `migrar_opcionales` | Convierte en punteros los escalares nullable del SQL | `models/*.go` | `database/agora_cotizaciones.sql`, `ignorar.conf` | Sí |
| `corregir_auditoria` | `usuario_creacion_id` inmutable cuando tiene valor; el PUT conserva `activo` y `usuario_modificacion_id` | Modelos `Update<E>ById`, `Put` de controladores | Código generado por bee | Sí |
| `corregir_paginacion` | Valida `limit` y `offset` (400 si son inválidos; `limit=0` sin límite) | `GetAll` de controladores, crea `controllers/paginacion.go` | Código generado por bee | Sí |
| `corregir_filtros` | Valida los campos de `query` (400 si no existen); `Id__in` y `__icontains` aceptan varios valores separados por `\|`; `\|` es literal | `models/filtros.go` (crea), `GetAll` de modelos y controladores | `models/errores_filtro.go`, código generado por bee | Sí |
| `generar_pruebas` | Genera las pruebas de `tests/` desde modelos, rutas y el SQL | `tests/` (sobrescribe archivos con cabecera `NO EDITAR`) | `corregir_sort` (requisito), código final de modelos y controladores | Sí |



## Orden de ejecución

Para un código recién generado por bee, en este orden:

1. **`corregir_sort`.** Crea `models/orden.go` con `ErrSortInvalido`. Las pruebas de
   ordenamiento y `generar_pruebas` lo necesitan. Si el paquete ya declara
   `ErrSortInvalido` en otro archivo, el script no lo crea y no lo sobrescribe.
2. **`migrar_opcionales`.** Ajusta los tipos de los campos (`*T` o `T`) según la
   nulabilidad del SQL. Lee `ignorar.conf`, donde se listan los campos que se conservan
   como primitivos (por ejemplo `*.Id`, `*.Activo`, `*.UsuarioModificacionId`).
3. **`corregir_auditoria`.** Cambia `Update<E>ById` y `Put`. Debe ir después de
   `migrar_opcionales`: el código que genera compara `UsuarioCreacionId` contra `nil`, y
   solo compila si el campo ya es puntero.
4. **`corregir_paginacion`.** Cambia `GetAll`. Crea `controllers/paginacion.go` si no
   existe.
5. **`corregir_filtros`.** Cambia el bucle de filtros de `GetAll` y el error 400 de los
   controladores. Crea `models/filtros.go` si no existe. Depende de `models/errores_filtro.go`
   (`ErrFiltroInvalido`), que se crea antes, igual que `ErrSortInvalido`.
6. **`generar_pruebas`.** Regenera `tests/` al final, cuando modelos y controladores están
   en su forma definitiva. Si se ejecuta antes, las pruebas describen código que luego
   cambia.

Después de cada script, verifique que el código compila:

```shell
go build ./...
```

## Dependencias entre scripts

- `generar_pruebas` requiere `ErrSortInvalido` (de `corregir_sort`) y `ErrFiltroInvalido`
  (`models/errores_filtro.go`). Sin ellos, `tests/helpers` no compila.
- `corregir_filtros` requiere `ErrFiltroInvalido` (`models/errores_filtro.go`). El
  controlador que genera usa `models.ErrFiltroInvalido`.
- `corregir_auditoria` depende de que `UsuarioCreacionId` sea puntero, lo que deja
  `migrar_opcionales`.
- `corregir_paginacion`, `corregir_filtros` y `corregir_auditoria` modifican funciones
  distintas (`GetAll` en los tres, `Put` y `Update<E>ById` en el segundo). Son independientes
  entre sí, aunque `corregir_filtros` y `corregir_paginacion` tocan el mismo `GetAll`: el
  primero reemplaza el bucle de filtros y el segundo, el bloque de `limit` y `offset`.
- `migrar_opcionales` y `generar_pruebas` leen `database/agora_cotizaciones.sql`. Los demás
  scripts no leen la base de datos. Las pruebas de integración usan la base real, pero los
  scripts no.

## Lo que el orden no cubre

- Cambios a mano en un archivo que no tiene el patrón reconocido por el script. El script
  lo omite y lo advierte por `stderr`. Esos archivos se corrigen a mano antes de volver a
  ejecutar la secuencia.
- Cambios de esquema. Si `database/agora_cotizaciones.sql` cambia, hay que volver a
  ejecutar `migrar_opcionales` y `generar_pruebas`.
- Swagger. `bee generate docs` se ejecuta después de todo, con
  `GOROOT=/usr/local/go` en este entorno. Ver `swagger/`.
- Rutas. `bee generate routers` regenera `routers/commentsRouter.go` después de cambiar
  los controladores.

## Verificación

```shell
go vet ./...
go test ./scripts/... -count=1
go test ./tests/unitarias/... -count=1
# Integración: cargar COTIZACIONES_CRUD_PG* (por ejemplo, con set -a; source .env; set +a)
go test ./tests/integracion/... -count=1
```

## Cómo ver cada script

Cada script tiene su README con el uso, las reglas que aplica y sus pruebas:

- `scripts/corregir_sort/README.md`
- `scripts/corregir_auditoria/README.md`
- `scripts/corregir_paginacion/README.md`
- `scripts/corregir_filtros/README.md`
- `scripts/generar_pruebas/README.md`

`migrar_opcionales` no tiene README. Su descripción está en el comentario de
`scripts/migrar_opcionales/main.go`.
