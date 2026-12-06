# generar_pruebas

Generador de pruebas del API. Lee el código fuente del proyecto como texto y produce tanto los _helpers_ compartidos como las pruebas de cada entidad. No usa plantillas externas: las fuentes de los helpers y las plantillas de las pruebas están embebidas en `helpers.go`, `capas.go` y `main.go`.

```shell
# Desde la raíz del proyecto
go run ./scripts/generar_pruebas
```

## Requisito previo

Las pruebas de ordenamiento de `GetAll` usan `models.ErrSortInvalido`, que define `scripts/corregir_sort`. Ejecute ese script antes de generar las pruebas:

```shell
go run ./scripts/corregir_sort
go run ./scripts/generar_pruebas
```

Si el modelo no tiene `ErrSortInvalido`, `tests/helpers` no compila.

## Qué lee

| Fuente | Qué extrae |
| -- | -- |
| `models/*.go` | Structs, tipos de campo y etiquetas `orm`: `pk`, `auto`, `rel(fk)`, `null`, `column`, `type(uuid)`. También el `TableName()` de cada modelo; los structs sin `TableName()` (como `Fecha`) no son modelos y se omiten. |
| `routers/router.go` | La ruta de cada controlador (`NSNamespace` + `NSInclude`), prefijada con `/v1`. |
| `controllers/*.go` | El archivo de cada controlador, para nombrar su `_test.go`. |
| `database/agora_cotizaciones.sql` | Columnas, tipo, longitud, `NOT NULL`/`PRIMARY KEY` y llaves foráneas. |

Al cruzar modelo y SQL, el generador **advierte** (por `stderr`, sin detenerse) cuando:

- una columna del modelo no existe en la tabla,
- una llave foránea declara `null` distinto al `NOT NULL` del SQL,
- un tipo de campo no tiene valor de ejemplo,
- una entidad no tiene un campo de texto o entero para la prueba de PUT.

Si un modelo no tiene controlador ni ruta, se omite.

## Conceptos clave

- **Campo opcional (escalar puntero).** Un campo cuyo tipo en el modelo es puntero (`*string`, `*int`, `*float64`...) y **no** es llave foránea. Representa una columna que admite `NULL`. El generador produce pruebas específicas de opcionalidad para cada uno de estos campos. Los produce el migrador `scripts/migrar_opcionales`.
- **Llave foránea (`rel(fk)`).** Campo que referencia a otro modelo. Es obligatoria cuando no tiene `null`, opcional cuando sí.
- **`UsuarioCreacionId` inmutable cuando no es null.** Un PUT no cambia `usuario_creacion_id` si el registro ya tiene valor, y la respuesta conserva el valor almacenado. Si el valor almacenado es null, el PUT lo asigna. `Update<E>ById` solo incluye la columna cuando el almacenado es null y el modelo trae un valor. Las pruebas comprueban la sentencia UPDATE, y `ProbarPut` en integración comprueba el valor persistido.
- **PUT conserva `Activo` y `UsuarioModificacionId`.** Si el cuerpo los omite, el PUT toma los valores almacenados. Las pruebas `Test<E>AuditoriaConservada` y `Test<E>AuditoriaConservadaIntegracion` lo verifican.
- **Campos de servicio.** `Id`, `Activo`, `FechaCreacion`, `FechaModificacion`. Los administra el servicio y no se incluyen en los datos de ejemplo.
- **Relación 1:1.** Cuando la columna `id` de la tabla es a su vez llave foránea a otra tabla, el `Id` no es autoincremental sino el `Id` del padre.
- **Valores de ejemplo.** Según el tipo: UUID fijo para `type(uuid)`, `{"prueba": true}` para columnas `json`/`jsonb`, `"Prueba"` (recortado a la longitud de la columna) para texto, `1` para `int`, `int16(2026)`, una fecha fija para `time.Time`, `models.NuevaFecha(2026, time.January, 15)` para `models.Fecha` (columnas `date`), `1.5` para `float64`, `true` para `bool`. Las llaves foráneas usan un registro recién creado (en integración) o `{Id: 1}` (en unitarias).

## Capas de prueba

El generador emite tres capas, cada una en su carpeta, más una capa de helpers compartidos.

| Capa | Carpeta | Base de datos | Qué prueba |
| -- | -- | -- | -- |
| Integración | `tests/integracion` | PostgreSQL real (variables `COTIZACIONES_CRUD_PG*`) | El ciclo CRUD completo de cada controlador contra una base de datos real, incluido el ordenamiento de `GetAll`. |
| Unitaria de controlador | `tests/unitarias/controladores` | Falsa (en memoria) | El POST/GET/PUT con campos opcionales, incluyendo `UsuarioCreacionId` (inmutable con valor, asignable cuando es null) y la conservación de `Activo` y `UsuarioModificacionId` en el PUT, el ordenamiento y la paginación del `GetAll`, la auditoría del PUT, el rechazo de un Id de ruta no numérico y de los campos obligatorios ausentes de cada controlador, sin servidor de base de datos. |
| Unitaria de modelo | `tests/unitarias/modelos` | Falsa (en memoria) | El SQL que `models.Add`/`Update`/`Get` envía y lee para cada campo opcional, el SQL y los errores del ordenamiento de `GetAll<E>`, y los filtros de `GetAll<E>` (`|`, escape y campo inexistente). |
| Helpers | `tests/helpers` | — | Utilidades compartidas por todas las capas. |

Cada carpeta recibe un `main_gen_test.go` con su `TestMain`:

- **Integración:** llama a `IniciarBaseDatos()`; si las variables no están definidas, las pruebas se omiten (`SKIP`). Configura beego y registra las rutas.
- **Unitaria de controlador:** llama a `ConectarFalso()` (base de datos falsa) y configura beego con las rutas.
- **Unitaria de modelo:** solo `ConectarFalso()`; no necesita beego ni rutas.

> Nota: la capa de integración se genera para entidades con controlador y ruta. Las pruebas de opcionales de las capas unitarias (controlador y modelo) se generan solo para entidades con al menos un campo escalar opcional. Las pruebas de ordenamiento (`*_orden_test.go`) y de validación de entradas (`*_validacion_test.go`) se generan para **todas** las entidades con controlador y ruta.

## Helpers

Las fuentes de `tests/helpers` se emiten desde el generador. Unas se copian tal cual (escritas a mano) y otras se construyen con plantilla.

### `basedatos.go` (copiado)

Conexión a la base de datos real y utilidades de lectura directa.

| Helper | Qué hace |
| -- | -- |
| `IdInexistente` | Constante de un Id que no existe en ninguna tabla (`999999999`). |
| `IniciarBaseDatos()` | Registra la base PostgreSQL de las variables `COTIZACIONES_CRUD_PG*`. Si faltan, no conecta y las pruebas se omiten. |
| `BaseDisponible()` | Indica si hay base de datos configurada. |
| `RequerirBaseDatos(t)` | Omite (`t.Skip`) la prueba si no hay base de datos. |
| `EliminarAlFinal(t, tabla, id)` | Programa el `DELETE` físico del registro al terminar la prueba (orden inverso a la creación). |
| `Fila(t, tabla, id)` | Devuelve el registro tal como está en la base, como mapa (vía `row_to_json`). |
| `SinColumnas(fila, cols...)` | Copia de la fila sin las columnas indicadas. |
| `Contar(t, tabla)` | Número de registros de la tabla. |

### `http.go` (copiado)

Envío de peticiones al enrutador de beego (sin levantar servidor) y lectura de la respuesta institucional (`Success`/`Status`/`Message`/`Data`/`Total`).

| Helper | Qué hace |
| -- | -- |
| `Peticion(metodo, ruta, cuerpo)` | Envía una petición HTTP al handler de beego y devuelve el `ResponseRecorder`. |
| `JSON(t, v)` | Serializa `v` a JSON para el cuerpo. |
| `AMapa(t, v)` | Convierte un valor (p. ej. un modelo) al mapa que tendría en el JSON de la respuesta. |
| `Respuesta.Dato(t)` | Campo `Data` como objeto. |
| `Respuesta.Lista(t)` | Campo `Data` como lista de objetos. |
| `Respuesta.IdDato(t)` | `Id` del objeto en `Data`. |
| `Respuesta.TotalLista(t)` | Campo `Total` de un GetAll. |
| `VerificarExito(t, w, estado)` | Comprueba el código HTTP, `Success=true` y `Status` igual al código. |
| `VerificarError(t, w, estado)` | Comprueba el código HTTP, `Success=false` y `Status` igual al código. |
| `VerificarFiltroInvalido(t, ruta)` | GetAll con `query` mal formado: 400, `Data` nulo y mensaje con el formato esperado. |
| `VerificarIgual(t, desc, obtenido, esperado)` | Compara dos valores con `reflect.DeepEqual`. |

### `verificaciones.go` (copiado)

Pruebas CRUD de alto nivel usadas por la capa de integración.

| Helper | Qué hace |
| -- | -- |
| `FechaCliente` | Fecha que el cliente envía en campos administrados y que el servicio debe ignorar. |
| `CrearPorPost(t, ruta, tabla, cuerpo)` | Crea por POST, verifica 201 y programa el borrado. Devuelve el Id. |
| `VerificarCamposAdministrados(t, tabla, id)` | Comprueba que el servicio asigna `Activo=true` y las fechas, ignorando lo enviado. |
| `ProbarPostInvalido(t, ruta)` | POST responde 400 ante JSON mal formado o cuerpo vacío. |
| `ProbarGetOne(t, ruta, id)` | GET por Id, verifica 200 y devuelve el objeto. |
| `ProbarGetOneInexistente(t, ruta)` | GET responde 404 ante Id inexistente o no numérico. |
| `ConsultarGetAll(t, ruta, params)` | Ejecuta GetAll y devuelve la lista. |
| `ConsultarPagina(t, ruta, params)` | Ejecuta GetAll y devuelve lista y `Total`. |
| `ContieneId(lista, id)` | Indica si la lista contiene un objeto con ese Id. |
| `ProbarGetAll(t, ruta, tabla, id)` | Prueba el GetAll completo: filtro por Id, lista vacía, `Total`, `limit`/`offset`, `order` asc/desc, `fields`, `sortby` sin `order` (igual que asc), y 400 ante `sortby` inexistente, `order` inválido o filtros mal formados. |
| `VerificarFKExpandida(t, dato, campo, relacionado)` | Comprueba que la llave foránea venga expandida con los datos del relacionado (anidados solo por Id). |
| `ProbarPut(t, ruta, tabla, id, campo, valor, columna)` | Prueba el PUT: actualiza el campo indicado, conserva `fecha_creacion`, actualiza `fecha_modificacion` y 400/404 ante Id distinto, JSON inválido, Id inexistente o Id no numérico. Sobre `usuario_creacion_id` verifica la regla vigente: si el registro ya tiene valor, no cambia; si es null, toma el valor enviado. |
| `ProbarDelete(t, ruta, tabla, id)` | Prueba el borrado lógico: 200, `activo=false`, `fecha_modificacion` actualizada, demás columnas intactas, registro aún consultable y 404 ante Id inexistente o no numérico. |

### `validacion.go` (copiado)

Verificadores de rechazo de entradas inválidas. Los usan la capa unitaria de controlador (`*_validacion_test.go`) y la de integración.

| Helper | Qué hace |
| -- | -- |
| `IdsNoNumericos` | Ids de ruta no enteros usados en las pruebas (`abc`, `12abc`). |
| `ProbarIdNoNumerico(t, metodo, ruta, cuerpo)` | Por cada Id no numérico (subprueba): 404 institucional y sin consultar la base (el Id no se convierte en 0). En integración la verificación de que no hubo consulta no tiene efecto. |
| `ProbarPostRechazado(t, ruta, cuerpo)` | POST responde 400 institucional y la validación lo rechaza sin consultar la base. |
| `ProbarPutRechazado(t, ruta, cuerpo)` | PUT al registro 1 (con `Id: 1` en el cuerpo) responde 400 institucional y la validación lo rechaza sin consultar la base. |
| `ProbarPostFKInexistente(t, ruta, tabla, cuerpo, campo)` | POST con la FK apuntando a `IdInexistente`: 400 y la tabla conserva la misma cantidad de registros. |
| `ProbarPutFKInexistente(t, ruta, tabla, id, campo)` | PUT con la FK apuntando a `IdInexistente`: 400 y la fila queda igual. |

### `falso_gen.go` (generado)

Controlador (driver) falso de `database/sql`: registra cada sentencia SQL con sus argumentos y devuelve una fila cuyo `id` es 1. Permite las pruebas unitarias sin servidor de base de datos.

| Helper | Qué hace |
| -- | -- |
| `Sentencia` | Una sentencia SQL recibida, con su texto y argumentos. |
| `CampoOpcional` | Describe un campo opcional: nombre en el modelo/JSON, nombre de columna y valor esperado (`nil` = NULL). |
| `ConectarFalso()` | Registra el alias `default` del ORM con el driver falso. |
| `DefinirFila(valores)` | Fija la única fila que devolverá la siguiente consulta (por columna; `nil` es NULL). |
| `SimularError(prefijo, err)` | La siguiente sentencia que empiece por `prefijo` (`INSERT`, `UPDATE` o `SELECT`) devuelve `err`, como si fallara la base. Se aplica una sola vez; `SimularError("", nil)` lo descarta. |
| `ErrorSimuladoPendiente()` | Indica si el error simulado aún no se aplicó. |
| `DefinirFilas(filas...)` | Fija varias filas, en orden. Sin argumentos la consulta no devuelve filas. El `SELECT COUNT(*)` devuelve la cantidad de filas definidas, como `Total`. El falso no aplica `ORDER BY`, `LIMIT` ni `OFFSET`: el orden se verifica sobre el SQL capturado. |
| `LimpiarSentencia()` | Borra la última sentencia registrada, para comprobar que una petición no consultó la base. |
| `UltimaSentencia()` | Última sentencia SQL recibida. |
| `ValorColumna(s, columna)` | Valor que un INSERT o UPDATE envía para esa columna. |
| `Desreferenciar(p)` | Valor apuntado por `p`, o `nil` si es `nil`. |
| `VerificarColumnaEnviada(t, columna, esperado)` | Comprueba el valor que la última sentencia envía (INSERT/UPDATE); `nil` exige NULL. |
| `VerificarValorLeido(t, campo, esperado, obtenido)` | Compara valor leído con el esperado (fechas como instantes). |
| `ProbarPostOpcionales(t, ruta, cuerpo, campos)` | POST por el falso: verifica 201, el valor que llega a la "base" y el que devuelve la respuesta. |
| `ProbarGetOpcionales(t, ruta, campos)` | Fija una fila con esos valores, hace GET del registro 1 y verifica la respuesta. |
| `ProbarPutOpcionales(t, ruta, cuerpo, campos)` | PUT por el falso al registro 1: verifica 200, el valor del UPDATE y el de la respuesta. Un campo con `NoEnviada` verifica que el UPDATE no incluya la columna (`VerificarColumnaNoEnviada`). |
| `VerificarColumnaNoEnviada(t, columna)` | Comprueba que la última sentencia no incluya la columna. Se usa para `usuario_creacion_id` cuando el registro ya tiene valor. |
| `VerificarSQLAusente(t, fragmento)` | Comprueba que la sentencia SQL no contenga el fragmento. Se usa para verificar que `limit=0` no lleva `LIMIT`. |

### `fechas.go` (copiado)

Verificadores del formato de las columnas `date` (`models.Fecha`) en el JSON.

| Helper | Qué hace |
| -- | -- |
| `FechaGuardada`, `FechaJSON` | Columna `date` como la entrega `lib/pq` (medianoche marcada como UTC) y texto esperado en el JSON (`2026-01-15`). |
| `ProbarGetFechas(t, ruta, fila, esperado)` | Fija una fila en la base falsa, hace GET del registro 1 y compara el texto de cada campo del JSON. |
| `VerificarFechaJSON(t, dato, campo, fila, columna)` | Campo `date`: solo el día (`2006-01-02`) e igual a la columna. |
| `ProbarFechasEstables(t, ruta, tabla, id, columnas...)` | Envía dos veces por PUT lo que devuelve GET y comprueba que las columnas no cambien. |

### `persistencia.go` (copiado)

Errores de persistencia simulados para la capa unitaria de controlador.

| Helper | Qué hace |
| -- | -- |
| `ErrBaseNoDisponible` | Error de `lib/pq` con SQLSTATE `08006` (connection_failure): la base no está disponible. |
| `ErrRestriccion` | Error de `lib/pq` con SQLSTATE `23503` (foreign_key_violation): la base rechaza los datos. |
| `ProbarErrorPersistencia(t, metodo, ruta, cuerpo, prefijo, err, estado, servicio)` | Simula `err` en la siguiente sentencia que empiece por `prefijo`, envía la petición y comprueba el estado, la estructura institucional (`Success=false`, `Data` nulo), el mensaje del servicio y que no exponga detalles internos (`pq:`, SQL, código o texto del error). Falla si la petición no llegó a la sentencia que debía fallar. |

### `orden_gen.go` (generado)

Verificadores del ordenamiento de `GetAll`. Los usan las pruebas `*_orden_test.go` de las capas unitarias de controlador y de modelo.

| Helper | Qué hace |
| -- | -- |
| `VerificarSQL(t, fragmento)` | Comprueba que la última sentencia SQL contenga el fragmento (por ejemplo `ORDER BY T0."id" ASC` o `LIMIT 1 OFFSET 1`). |
| `VerificarSinConsulta(t)` | Comprueba que la petición no ejecutó ninguna sentencia SQL: la validación debe rechazarla antes de consultar la base. En la capa de integración no tiene efecto, porque el falso no está registrado. |
| `ConsultarOrdenado(t, ruta, params, fragmento)` | Ejecuta GetAll, verifica 200 y que el SQL contenga el fragmento. Devuelve la lista y el `Total`. |
| `ProbarSortInvalido(t, ruta, params)` | Verifica 400 con la estructura institucional, `Data` nulo y que no se consultó la base. |
| `LlamarSinPanico(t, f)` | Ejecuta `f` y marca la prueba como fallida si provoca un pánico. Devuelve el error de `f`. |
| `VerificarErrorSortInvalido(t, err, campo)` | Comprueba que `err` envuelva `models.ErrSortInvalido` y, si `campo` no está vacío, que el mensaje lo nombre. |

### `punteros_gen.go` (generado)

| Helper | Qué hace |
| -- | -- |
| `Ptr[T](v)` | Devuelve un puntero al valor. Los campos opcionales son punteros y Go no permite tomar la dirección de un literal; los registros de ejemplo usan `Ptr(valor)`. |

### `registros_gen.go` (generado)

Dos funciones por modelo:

| Helper | Qué hace |
| -- | -- |
| `Nuevo<Modelo>(t)` | Registro de ejemplo válido **sin guardar**; crea en la base sus llaves foráneas. En relación 1:1 toma el `Id` del padre. |
| `Crear<Modelo>(t)` | Guarda el registro con `models.Add<Modelo>` (con `Activo` y fechas) y programa su borrado. |

## Pruebas generadas por capa

### Integración — `tests/integracion/<entidad>_test.go`

Un archivo por controlador. Prueban el ciclo CRUD completo contra PostgreSQL. Todas empiezan con `RequerirBaseDatos(t)`, por lo que se omiten si no hay base configurada.

| Prueba | Qué prueba | Entrada | Salida esperada |
| -- | -- | -- | -- |
| `Test<E>Post` | Creación. Con Id autoincremental: dos POST dan Ids crecientes y se ignora el Id enviado. En relación 1:1: el Id es obligatorio y debe existir. Las llaves foráneas obligatorias no pueden ir nulas. El servicio asigna `Activo=true` y las fechas. JSON inválido → 400. | Cuerpo válido con `Activo=false`, fechas de cliente e Id inexistente. | 201 y registro con campos administrados correctos; 400 ante cuerpos inválidos o FK obligatoria nula. |
| `Test<E>GetOne` | Consulta por Id, con llaves foráneas expandidas. Id inexistente/no numérico → 404. | Id de un registro creado. | 200 con el objeto y sus FK expandidas; 404 para Id inexistente. |
| `Test<E>GetAll` | Filtro por Id y por cada FK, lista vacía sin resultados, `Total`, paginación (`limit`/`offset`), orden asc/desc, `sortby` sin `order` (igual que asc), `fields` y 400 ante `sortby` inexistente, `order` inválido o filtros mal formados. | Registro creado y parámetros `query`/`sortby`/`order`/`limit`/`offset`/`fields`. | Listas y `Total` coherentes con cada filtro; FK expandidas; 400 ante parámetros mal formados. |
| `Test<E>Put` | Actualiza un campo (primer texto editable; si no hay, primer entero; último recurso `UsuarioModificacionId`). Conserva creación, actualiza modificación, 400/404 ante Id distinto o inexistente. | Registro creado + nuevo valor del campo. | 200 y columna actualizada; `fecha_creacion`/`usuario_creacion_id` intactos; 400/404 en los casos de error. |
| `Test<E>Delete` | Borrado lógico. | Id de un registro creado. | 200, `activo=false`, `fecha_modificacion` actualizada, resto intacto, aún consultable; 404 ante Id inexistente. |
| `Test<E>Fechas` | Solo entidades con columnas `date`: GET devuelve cada una solo con el día guardado; dos GET + PUT no las cambian. | Registro creado por POST. | `2026-01-15` en el JSON e igual a la columna; columnas intactas tras los PUT. |
| `Test<E><FK>Inexistente` | Por cada FK (obligatoria u opcional): la FK debe referenciar un registro existente. | Cuerpo de POST y de PUT con la FK `{Id: 999999999}`. | 400 en ambos; no se crea ningún registro y el existente no cambia. |
| `Test<E><FK>Opcional` | Por cada FK **opcional**: el registro sin esa FK se puede crear, consultar (GetOne/GetAll), actualizar y borrar. | Cuerpo con la FK en `null`. | El registro se crea y la FK sale `null`; CRUD completo funciona. |
| `Test<E><Campo>OpcionalOmitido` | Por cada escalar opcional: si se **omite** del payload, el servicio lo devuelve `null` y la columna queda `NULL`. | Cuerpo sin ese campo. | GetOne devuelve `null`; la fila en base tiene la columna `NULL`. |
| `Test<E><Campo>OpcionalNulo` | Por cada escalar opcional: si se envía `null`, mismo resultado. | Cuerpo con el campo en `null`. | GetOne devuelve `null`; la fila en base tiene la columna `NULL`. |

### Unitaria de controlador — `tests/unitarias/controladores/<entidad>_test.go`

Un archivo por entidad **con campos opcionales**. Ejercen el POST/GET/PUT del controlador contra la base de datos falsa (sin PostgreSQL). Cada prueba cubre todos los campos opcionales de la entidad a la vez. Se apoyan en `ejemplo<E>()` (entidad con todos sus campos de ejemplo, FK como `{Id: 1}`).

| Prueba | Qué prueba | Entrada | Salida esperada |
| -- | -- | -- | -- |
| `TestPost<E>OpcionalesOmitidos` | POST sin los campos opcionales. | Cuerpo sin esos campos. | El INSERT envía `NULL` y la respuesta los trae `null`. |
| `TestPost<E>OpcionalesNull` | POST con los campos opcionales en `null`. | Cuerpo con los campos en `null`. | Igual: `NULL` en el INSERT y `null` en la respuesta. |
| `TestPost<E>OpcionalesConValor` | POST con los campos opcionales con su valor. | Cuerpo con los valores de ejemplo. | El INSERT envía el valor y la respuesta lo devuelve igual. |
| `TestGet<E>OpcionalesNull` | GET cuando la base falsa devuelve `NULL`. | Fila falsa con las columnas en `NULL`. | La respuesta trae los campos `null`. |
| `TestGet<E>OpcionalesConValor` | GET cuando la base falsa devuelve valores. | Fila falsa con los valores. | La respuesta devuelve esos valores. |
| `TestPut<E>OpcionalesOmitidos` | PUT sin los campos opcionales que el PUT actualiza (no aplica a los campos no actualizables; se omite si la entidad no tiene otros). | Cuerpo sin esos campos. | El UPDATE envía `NULL` y la respuesta los trae `null`. |
| `TestPut<E>OpcionalesNull` | PUT con los campos en `null`. | Cuerpo con los campos en `null`. | Igual que el anterior. |
| `TestPut<E>OpcionalesConValor` | PUT con los campos con su valor. | Cuerpo con los valores. | El UPDATE envía el valor y la respuesta lo devuelve. |

### Unitaria de modelo — `tests/unitarias/modelos/<entidad>_test.go`

Un archivo por entidad **con campos opcionales**. Verifican directamente el SQL que las funciones del modelo generan, usando la base de datos falsa. Por cada campo opcional se emiten tres funciones, cada una con subpruebas (`t.Run`):

| Prueba (por campo) | Subpruebas | Qué prueba | Salida esperada |
| -- | -- | -- | -- |
| `Test<E><Campo>` (sobre `Add<E>`) | `omitido`, `null`, `valor` | Valor que el **INSERT** envía para la columna según cómo venga el campo. | `omitido`/`null` → la columna va `NULL`; `valor` → va el valor. |
| `Test<E><Campo>Get` (sobre `Get<E>ById`) | `null`, `valor` | Lectura de la columna desde la base falsa. | `NULL` llega como `nil`; un valor llega igual. |
| `Test<E><Campo>Update` (sobre `Update<E>ById`) | `omitido`, `null`, `valor` | Valor que el **UPDATE** envía para la columna. Solo para campos actualizables. | `omitido`/`null` → la columna va `NULL`; `valor` → va el valor. |

En las tres, el campo bajo prueba se omite, se pone en `nil` o se asigna su valor, manteniendo el resto de los campos con sus ejemplos. La verificación usa `VerificarColumnaEnviada` (para INSERT/UPDATE) o `VerificarValorLeido` (para GET).

## Pruebas de validación de entradas

Para **todas** las entidades con controlador y ruta se genera `tests/unitarias/controladores/<archivo>_validacion_test.go`. Envían la petición al router con la base falsa, que devuelve un registro para cualquier Id: si el controlador convirtiera el Id no numérico en 0, la consulta se ejecutaría y respondería 200.

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>GetOneIdNoNumerico` | GET a `<ruta>/abc` y `<ruta>/12abc`. | 404 institucional, sin consulta. |
| `Test<E>PutIdNoNumerico` | PUT a `<ruta>/abc` y `<ruta>/12abc` con un cuerpo válido. | 404 institucional, sin consulta. |
| `Test<E>DeleteIdNoNumerico` | DELETE a `<ruta>/abc` y `<ruta>/12abc`. | 404 institucional, sin consulta. |
| `Test<E>PostSin<Campo>` | Por cada escalar **obligatorio** (columna `NOT NULL` en el SQL que no es FK, ni puntero, ni campo de servicio): subpruebas `omitido` y `null`; si es texto, también `vacio` (`""`) y `espacios`. | 400 institucional, sin consulta. |
| `Test<E>PutSin<Campo>` | Las mismas subpruebas en un PUT al registro 1. | 400 institucional, sin consulta. |
| `Test<E>PostObligatoriosConCeroOFalse` | Solo si hay obligatorios numéricos o booleanos: se envían explícitamente con `0` o `false`. | 201: la validación no rechaza valores cero explícitos. |

Los controladores validan los obligatorios con `validarObligatorios` (`controllers/validacion.go`) y la lista `obligatorios<E>` de cada controlador. Al cambiar una columna `NOT NULL` en el SQL, actualice esa lista: el generador produce las pruebas a partir del SQL y fallarán si la lista no coincide.

Las llaves foráneas hacia registros inexistentes solo pueden comprobarse con las restricciones reales de PostgreSQL, por eso se prueban en integración (`Test<E><FK>Inexistente`).

## Pruebas de columnas date

Para las entidades con columnas `date` (campos `models.Fecha`, definido en `models/fecha.go`) se genera `tests/unitarias/controladores/<archivo>_fechas_test.go`. `models.Fecha` es solo el día en el JSON y se guarda y se lee sin conversiones de zona horaria.

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>GetFechasSoloDia` | La base falsa devuelve cada columna `date` como la entrega `lib/pq`. | El JSON trae `2026-01-15`. |
| `Test<E>Post<Campo>SoloDia` | POST con `2026-01-15`, `2026-01-15T00:00:00Z` y `2026-01-15T23:30:00-05:00`; y con formatos inválidos. | 201, el INSERT envía `2026-01-15` y la respuesta trae `2026-01-15`; 400 sin consulta ante formatos inválidos. |

## Pruebas de errores de persistencia

Para **todas** las entidades con controlador y ruta se genera `tests/unitarias/controladores/<archivo>_persistencia_test.go`. La base falsa falla a propósito (`SimularError`) en cada punto donde el controlador accede a la base. Si la base no está disponible la respuesta es **500** (`The database is not available`); si rechaza los datos, **400**.

| Prueba | Subpruebas (sentencia que falla → estado) |
| -- | -- |
| `Test<E>PostErrorPersistencia` | `INSERT` no disponible → 500; `INSERT` restricción → 400 |
| `Test<E>GetOneErrorPersistencia` | `SELECT` no disponible → 500 |
| `Test<E>GetAllErrorPersistencia` | `SELECT` no disponible → 500 |
| `Test<E>PutErrorPersistencia` | lectura previa no disponible → 500; `UPDATE` no disponible → 500; `UPDATE` restricción → 400 |
| `Test<E>DeleteErrorPersistencia` | lectura previa no disponible → 500; `UPDATE` no disponible → 500; `UPDATE` otro error → 400 con mensaje `Error service Delete` |

La clasificación de los errores está en `controllers/errores.go` (`abortarSiBaseNoDisponible`): responde 500 ante errores de conexión (clases SQLSTATE 08, 53, 57, 58 y XX, errores de red, conexión cerrada o tiempo agotado) y deja los demás como 400/404.

## Pruebas de ordenamiento (`GetAll`)

Para **todas** las entidades con controlador y ruta se generan dos archivos más: uno por capa unitaria, con el nombre `<archivo>_orden_test.go`. Verifican el comportamiento de `sortby`, `order`, `limit`, `offset` y `Total` en cada capa, para saber en cuál está un fallo.

### Unitaria de modelo — `tests/unitarias/modelos/<entidad>_orden_test.go`

Llaman a `models.GetAll<E>` directamente y verifican la sentencia SQL capturada y el error devuelto.

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>GetAllOrdenSinOrderEsAsc` | `sortby=Id`, sin `order`. | Sin error; SQL con `ORDER BY T0."id" ASC`. |
| `Test<E>GetAllOrdenDesc` | `sortby=Id`, `order=desc`. | Sin error; SQL con `ORDER BY T0."id" DESC`. |
| `Test<E>GetAllOrdenCampoInexistente` | `sortby=campo_falso`. | Error que envuelve `ErrSortInvalido` y nombra el campo; sin pánico; sin consulta. |
| `Test<E>GetAllOrdenOrderInvalido` | `order=ascending`. | Error que envuelve `ErrSortInvalido`; sin consulta. |
| `Test<E>GetAllPaginacionYTotal` | `limit=1`, `offset=1`, 3 filas definidas. | `Total` igual a 3 (no a la página); SQL con `LIMIT 1 OFFSET 1`. |

### Unitaria de controlador — `tests/unitarias/controladores/<entidad>_orden_test.go`

Envían la petición HTTP al router con la base falsa.

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>GetAllOrdenSortbySinOrderEsAsc` | `sortby=Id`, 3 filas. | 200; SQL con `ORDER BY T0."id" ASC`; 3 registros y `Total` 3. |
| `Test<E>GetAllOrdenOrderDesc` | `sortby=Id&order=desc`. | 200; SQL con `ORDER BY T0."id" DESC`. |
| `Test<E>GetAllOrdenCampoInexistente` | `sortby=campo_falso` (con y sin `order`). | 400 institucional, `Data` nulo, sin consulta. |
| `Test<E>GetAllOrdenOrderInvalido` | `sortby=Id&order=ascending`. | 400 institucional, `Data` nulo, sin consulta. |
| `Test<E>GetAllPaginacionYTotal` | `sortby=Id&order=asc&limit=1&offset=1`. | 200; SQL con `LIMIT 1 OFFSET 1`; `Total` 3. |

### Integración

El helper `ProbarGetAll`, usado por `Test<E>GetAll`, también verifica `sortby` sin `order` contra el orden ascendente real de la base, y los casos 400 de campo inexistente y `order` inválido.

## Pruebas de paginación (`GetAll`)

Generadas en `scripts/generar_pruebas/paginacion.go` para todas las entidades con controlador y ruta. Verifican la regla del grupo 3 del plan: `limit` y `offset` no válidos responden 400 sin consultar la base; sin parámetros se usan 10 y 0; `limit=0` significa sin límite.

### Unitaria de controlador — `tests/unitarias/controladores/<entidad>_paginacion_test.go`

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>GetAllPaginacionInvalida` | `limit=-1`, `limit=abc`, `limit=1.5`, `offset=-1`, `offset=abc` (un subcaso por valor). | 400 institucional y sin consulta a la base. |
| `Test<E>GetAllPaginacionPorDefecto` | Sin parámetros. | 200; SQL con `LIMIT 10`. |
| `Test<E>GetAllPaginacionSinLimite` | `limit=0`. | 200; SQL sin `LIMIT`. |

### Integración — `tests/integracion/<entidad>_paginacion_test.go`

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>GetAllLimitCero` | `limit=0`, con un registro creado. | El registro aparece en la lista: no hay límite de filas. |
| `Test<E>GetAllLimitNegativo` | `limit=-1`. | 400 institucional. |

## Pruebas de auditoría del PUT

Generadas en `scripts/generar_pruebas/auditoria.go`. Verifican los grupos 1 y 2 del plan: `usuario_creacion_id` es inmutable cuando tiene valor (D2), se asigna cuando es null (D1), y el PUT conserva `activo` y `usuario_modificacion_id` cuando el cuerpo no los trae (D3).

### Unitaria de modelo — `tests/unitarias/modelos/<entidad>_test.go`

`Test<E>UsuarioCreacionIdUpdate` con los subcasos:

| Subcaso | Entrada | Salida esperada |
| -- | -- | -- |
| `omitido` | El modelo no trae `UsuarioCreacionId`. | El UPDATE no incluye `usuario_creacion_id`. |
| `null` | `UsuarioCreacionId` en nil. | El UPDATE no incluye `usuario_creacion_id`. |
| `valor` | `UsuarioCreacionId` con 7, y el almacenado es null. | El UPDATE incluye 7. |
| `almacenado` | `UsuarioCreacionId` con 9, y el almacenado tiene 5. | El UPDATE no incluye `usuario_creacion_id`. |

### Unitaria de controlador — `tests/unitarias/controladores/<entidad>_auditoria_test.go`

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>UsuarioCreacionIdInmutable` | El almacenado tiene `usuario_creacion_id` 5; el cuerpo envía 999. | 200; el UPDATE no incluye la columna; la respuesta devuelve 5. |
| `Test<E>UsuarioCreacionIdAsignaNull` | El almacenado es null; el cuerpo envía 999. | 200; el UPDATE incluye 999. |
| `Test<E>AuditoriaConservada` | El almacenado tiene `activo=true` y `usuario_modificacion_id=7`; el cuerpo no los trae. | 200; el UPDATE incluye `true` y 7. |

### Integración — `tests/integracion/<entidad>_auditoria_test.go`

| Prueba | Salida esperada |
| -- | -- |
| `Test<E>UsuarioCreacionIdInmutable` | Tras un PUT con otro `UsuarioCreacionId`, el valor de la base no cambia. |
| `Test<E>AuditoriaConservadaIntegracion` | Tras un PUT sin `Activo` ni `UsuarioModificacionId`, la base conserva ambos valores. |

Las entidades con llave foránea a sí mismas (por ejemplo `solicitud_cotizacion_observacion_proveedor_respuesta.respuesta_a_id`) no tienen prueba de expansión de la FK ni de creación de la FK relacionada. El generador deja la FK en `nil` y registra una advertencia si la columna es NOT NULL.

## Pruebas de filtros (`GetAll`)

Generadas en `scripts/generar_pruebas/filtros.go`. Verifican el grupo 4 del plan: un campo de
`query` que no existe responde 400 sin consultar la base (D4); `Id__in` y `__icontains` aceptan
varios valores separados por `|` (C5, C6); `\|` es un `|` literal (D5); y un valor sin `|`
produce la misma condición que antes.

Las pruebas de OR y de escape usan el primer campo de texto de la entidad. Si la entidad no
tiene campo de texto (por ejemplo `MstSolicitudCotizacion`), esas dos pruebas no se generan.

### Unitaria de modelo — `tests/unitarias/modelos/<entidad>_filtros_test.go`

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>GetAllFiltroInexistente` | `CampoInexistente=1`. | Error que envuelve `ErrFiltroInvalido`; sin consulta. |
| `Test<E>GetAllFiltroSinPipe` | `Id=1`. | SQL con `WHERE T0."id" = $1`; un argumento. |
| `Test<E>GetAllFiltroIn` | `Id__in=1\|2`. | SQL con `IN (`; dos argumentos. |
| `Test<E>GetAllFiltroOr` | `<Texto>__icontains=verif\|hola`. | SQL con ` OR `; dos argumentos. |
| `Test<E>GetAllFiltroEscape` | `<Texto>__icontains=a\|b`. | Un argumento: `%a\|b%`. |
| `Test<E>GetAllFiltroAnd` | `Id=1` y `<Texto>__icontains=x`. | SQL con ` AND `. |

### Unitaria de controlador — `tests/unitarias/controladores/<entidad>_filtros_test.go`

| Prueba | Entrada | Salida esperada |
| -- | -- | -- |
| `Test<E>GetAllFiltroInexistente400` | `?query=CampoInexistente:1`. | 400 institucional; sin consulta. |
| `Test<E>SwaggerFiltros` | Lee el controlador. | El comentario `@Param query` indica la sintaxis de los valores separados por barra vertical y del escape de barra vertical. |

### Integración — `tests/integracion/<entidad>_filtros_test.go`

| Prueba | Salida esperada |
| -- | -- |
| `Test<E>GetAllFiltroInexistente400Integracion` | 400 con la base real. |
| `Test<E>GetAllFiltroInIntegracion` | `Id__in` con el Id creado y `IdInexistente` devuelve el registro creado. |
| `Test<E>GetAllFiltroIcontainsOrIntegracion` | Solo si hay campo de texto: `__icontains` con varios valores devuelve el registro creado. |

## Resumen del flujo

1. `leerSQL`, `leerRutas`, `leerControllers`, `leerModelos` cargan las cuatro fuentes.
2. `completar` cruza cada modelo con su tabla SQL, fija los valores de ejemplo, el campo de PUT y clasifica relaciones (obligatorias/opcionales) y escalares opcionales.
3. `generarHelpers` escribe `tests/helpers` (copiados + generados, incluido `orden_gen.go`).
4. Por cada entidad se escribe su prueba de integración en `tests/integracion`.
5. `generarCapas` escribe los `TestMain` de cada carpeta; las pruebas unitarias de controlador y de modelo para las entidades con campos opcionales; y las pruebas `*_orden_test.go`, `*_validacion_test.go` y `*_persistencia_test.go` para todas las entidades.

Todos los archivos generados llevan la cabecera `NO EDITAR` y se regeneran con `go run ./scripts/generar_pruebas`.
