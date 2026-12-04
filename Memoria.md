# Memoria — Wherever Backend

> Constitución §10. Por fase o slice: estado, decisiones con porqué, errores a evitar. Máx 10000 líneas. Sin datos sensibles.

## Fase nv-00 — Estructura SDD (2026-10-28)
- Estado: estructura SDD creada (`.specify/memory/constitution.md` canónico + espejo raíz + templates + specs `nv-00…nv-03` + docs vivos + `.claude/` con 5 sub-agentes y skills). **Tareas sin ejecutar.**
- Decisión: canónico en `.specify/memory` (estándar Spec Kit) + espejo en raíz. Porqué: compatibilidad con herramientas y visibilidad.
- Decisión: backend en Go + Fiber, stateless multi-instancia (≥2), MongoDB + Neo4j + Redis. Porqué: requisitos del curso (NoSQL y grafos, balanceador, Redis).
- Decisión: JSON `snake_case`, colecciones en español plural. Porqué: coherencia con la app móvil y el equipo.
- Decisión: etapa recortada a arquitectura base. Porqué: pedido del docente; la funcionalidad llega con `nv-04+`.
- Deuda: observabilidad completa (`/metrics`, OTel, Grafana), Trivy/ZAP/RESTler, Terraform/AWS, CD, mutación como gate.
- A evitar: hash falso, token opaco, bases simuladas en integración, workaround sin issue, módulos de negocio en `nv-00…nv-03`.

## Alineación con el contrato de producto (2026-10-29)
- Estado: constitución 1.1.0; specs `nv-00…nv-03`, docs, skills y agentes alineados con `Wherever_Endpoints_CRUD.xlsx` y los dos documentos de diseño (app y backend). Sigue sin código; tareas **sin ejecutar**.
- Decisión: el Excel es el contrato de negocio y cada spec `nv-04+` copia sus filas a `docs/endpoints.md`. Porqué: el equipo ya lo diseñó por pantalla; evita inventar rutas.
- Decisión: llaves de Redis con los nombres del Excel (`jwt_revocado:`, `login_fallos:`, `rate:`) en lugar de `blacklist:`/`attempts:`/`lockout:`. Porqué: un solo vocabulario entre backend y documentación.
- Decisión: con Redis caído solo el rate limit usa memoria por instancia; revocados, bloqueo, idempotencia y candados son fail-closed (503). Porqué: en memoria cada instancia vería un estado distinto y un token revocado seguiría sirviendo en otra.
- Decisión: `/ready` sigue en 200 `degraded` sin Redis, aunque la hoja J9 dice 503 si falla cualquiera. Porqué: Redis es compartido; con 503 el balanceador sacaría a todas las instancias a la vez. Confirmado por el usuario el 2026-10-29. Falta corregir la fila `/ready` de la hoja J9 del Excel (dueño: Jorge Alberto Rodríguez Enriquez).
- Decisión: códigos 410/423/503 y `traza_id` en los errores; roles `consumidor/comerciante/administrador`; JWT 15 min + refresh 30 días; `APP_ENV`; Docker Compose y `Dockerfile` en `nv-01`.
- Deuda que piden los documentos y queda diferida: `/metrics`, Loki, alertas, `POST /api/v1/errores`, SonarCloud, SBOM CycloneDX, Trivy/Dockle/Cosign, RESTler/ZAP, Pact, caos con Toxiproxy/k6, quality gate GO/STOP, cola de tareas, servicio de ML, WebSocket, Terraform/AWS.
- A evitar: guardar en memoria del proceso cualquier estado de seguridad; usar los nombres de llaves anteriores.

## Ejecución nv-00 (2026-11-02)
- Estado: T1 ejecutada. Creados `go.mod` (módulo `github.com/WhereverApp2026/wherever-backend`, `go 1.22`), `Makefile`, `.golangci.yml` (v2), `.gitignore`, `configs/.env.example`, `internal/platform/config/config_example_test.go` (3/3 verdes) y `scripts/critic-guardrails.sh` (PASS). Spec en Borrador con evidencia, sin firma.
- Decisión: ruta del módulo = `github.com/WhereverApp2026/wherever-backend`. Porqué: GitHub informó que el repositorio se movió de `Wherever-M-vil-2026` a `wherever-backend`; se cambiaron módulo y remoto antes de que nv-01 agregue imports internos.
- Decisión: `go 1.22` en `go.mod` aunque la máquina local tenga Go 1.27. Porqué: el stack pide 1.22+ y no hay que obligar al equipo ni a CI a la última versión.
- Decisión: `critic-guardrails.sh` nace en `nv-00` con B1/B2 activos y B3/B4 en `SKIP` mientras no haya `cmd/api/main.go` ni rutas; si aparecen sin que `nv-01` implemente la verificación, falla. Porqué: el criterio de `nv-00` exige critic PASS y no se vale un verde falso.
- Decisión: B2 busca el valor del token como argumento (quita los literales y busca el identificador) o como atributo de `slog`; un mensaje que solo dice "token inválido" pasa. Porqué: lo prohibido es filtrar el token, no nombrarlo.
- A evitar: golangci-lint < v2.15 con Go 1.27 falla con "export data version 4"; el `Makefile` lo fija con `go run ...@v2.15.0`.
- A evitar: gosec G304 con rutas armadas con `filepath.Join` en tests; usar constante.
- Pendiente: `scripts/check_coverage.sh` (nv-03), `govulncheck` y Semgrep en `ci-pr.yml` (nv-01). `make` no está instalado en esta máquina Windows; los comandos del `Makefile` se corrieron a mano.

## Ejecución nv-01 (2026-11-02)
- Estado: T1 ejecutada en la rama `nv-01-foundation` (sale de `nv-00-constitucion`, aún sin merge). Pipeline, salud, config, errores, limitador, JWT configurado, compose, Dockerfile, CI y scripts. Unit 30 + Integration 14 + Security 8 verdes; lint, critic, endpoints, sdd y semgrep en 0. Spec en Borrador con evidencia, sin firma.
- Decisión: `go 1.26` mínimo en `go.mod` (sube desde 1.22). Porqué: Testcontainers v0.44 lo exige. CI y el builder de Docker usan el último parche de 1.27 para que govulncheck no marque la librería estándar.
- Decisión: Fiber v2 aunque está marcado como deprecado en favor de v3. Porqué: la constitución §3 fija Fiber v2; migrar a v3 requiere enmienda.
- Decisión: etapa `request_timeout` (plazo de 60 s en el contexto) entre `request_id` y `proxy_headers`. Porqué: el NFR de timeout necesita un lugar en el pipeline; no altera el orden constitucional. El critic B3 compara la lista exacta.
- Decisión: la etapa `errors` también escribe la línea de acceso. Porqué: es la única que ve el código final de la respuesta (el error se traduce ahí).
- Decisión: JWT global y opcional: sin encabezado la petición sigue anónima, un token presente e inválido siempre es 401, y las rutas protegidas usan `RequireRoles`. La revocación `jwt_revocado:{jti}` es fail-closed (503). Porqué: hoy no hay rutas protegidas y `ping`/`health` son públicas.
- Decisión: limitador de escrituras por IP mientras no exista auth. Porqué: corre antes de JWT (constitución §4); con auth se puede llavear por usuario. Login 5/5min y Admin 200/min llegan con sus módulos.
- Decisión: tras un fallo de Redis el limitador no lo reintenta durante 5 s y go-redis queda con 1 reintento de conexión. Porqué: con los 5 reintentos por defecto cada petición tardaba ~0,5 s más con Redis caído.
- Decisión: credenciales de Neo4j en la URI y Redis acepta `redis://`. Porqué: no sumar claves de entorno; dev corre sin credenciales en 127.0.0.1.
- Decisión: `check_sdd.sh` exige 7 secciones `## ` más `## Aprobación`, sin nombres fijos. Porqué: nv-00/nv-01 no siguen los nombres de `.specify/templates/spec-template.md` y nv-02/nv-03 sí. Pendiente: unificar.
- Decisión: puertos del compose configurables (`MONGO_HOST_PORT`, etc.). Porqué: esta máquina ya tiene un servicio MongoDB en 27017.
- A evitar: en Docker Desktop para Windows Ryuk no arranca; `tests/integration` lo desactiva solo en Windows y apaga los contenedores en `TestMain`. En CI (Linux) sigue activo.
- A evitar: Windows (Control de aplicaciones) bloquea al azar algunos `*.test.exe`; reintentar o compilar con `go test -c -o bin/x.test.exe`.
- A evitar: heredocs largos con comillas en el Bash de la herramienta se rompen; escribir el archivo directo.
- A evitar: `semgrep --config=auto` no corre con `--metrics=off`.
- A evitar: govulncheck v1.1.4 (x/tools v0.29) entra en pánico con `unexpected expr: *ast.KeyValueExpr` al analizar como Linux con Go 1.27; en Windows pasaba porque se compilan otros archivos. Usar ≥ v1.9.0 y, para reproducir CI en local, instalar la herramienta nativa y correrla con `GOOS=linux`.
- Deuda: `make` no está instalado en esta máquina; `TRUSTED_PROXIES` vacío hasta tener balanceador.

## Ejecución nv-02 (2026-11-02)
- Estado: T1 ejecutada en la rama `nv-02-molde` (sale de `nv-01-foundation`, aún sin merge). Paginación por cursor, registro único de validators (`go-playground/validator` v10.30.6), contrato `service.Lister[T]` y test de arquitectura; cero rutas nuevas. Unit 46 verdes, cobertura 48,3 %; lint, critic, endpoints, sdd y semgrep en 0. Spec en Borrador con evidencia, sin firma.
- Decisión: cursor = Base64 URL sin relleno de `{"_id","orden"}`; `_id` debe ser un ObjectId hexadecimal y se rechazan campos extra o basura. No va firmado. Porqué: es opaco pero no secreto; el service siempre filtra por dueño, así que un cursor forjado solo cambia el punto de inicio.
- Decisión: `NewPaginationQuery()` trae `limite=20` y el parser de query solo pisa lo que llega. Porqué: distinguir `limite` ausente (20) de `limite=0` explícito (422).
- Decisión: el validator vive en `Deps.Validator` y lo construye `cmd/api/main.go` con `validation.New()`, que falla al arrancar si una regla no se registra. Porqué: sin estado global y con el mismo validador para todos los handlers.
- Decisión: los nombres de campo en los errores salen de la etiqueta `query` o `json`. Porqué: el cliente ve `limite`/`cursor`, no los nombres de Go.
- Molde para `nv-04+`: el handler parsea a un DTO, llama `deps.Validator.Struct(dto)` y devuelve el error tal cual (422 con `campos`); el service se construye con sus dependencias y devuelve `apperr`; solo `repository.go` importa los drivers. `internal/arch/arch_test.go` lo vigila: handlers = archivos de `internal/http` (no middlewares) y `handler.go`/`*_handler.go` de cada módulo.
- A evitar: la cobertura de un test de otro paquete (p. ej. `internal/arch`) no cuenta para el paquete probado sin `-coverpkg`; por eso `validCursor` y `NewPageResult` salen en 0 % aunque se ejercitan.
- A evitar: semgrep no está instalado en esta máquina; correrlo con `docker run --rm -v "$(pwd -W):/src" -w /src semgrep/semgrep:1.95.0 ...` y `MSYS_NO_PATHCONV=1` en Git Bash.

## Ejecución nv-03 (2026-11-02)
- Estado: T2 ejecutada en la rama `nv-03-puerta` (sale de `nv-02-molde`; `main` ya tiene nv-01 y nv-02 por el merge del PR #3). Cobertura global bloqueante, delta y mutación advisory, en CI y en el `Makefile`. Spec en Borrador con evidencia, sin firma.
- Piloto (código de nv-02): cobertura global 79,6 % (Unit + Integration + Security con `-coverpkg`; solo Unit 56,1 %), delta 93,8 % (60/64 líneas), mutación 0,56 (23/41) en 107 s. Porqué se registra: el umbral de mutación no se fija hasta tener más slices medidos (§2.5); el 80 % de delta sigue informativo.
- Decisión: cada suite escribe su perfil con `-coverpkg=./internal/...,./cmd/...` y `check_coverage.sh` los une. Porqué: no repetir las suites para medir y contar lo que cubre un test de otro paquete (p. ej. `internal/arch`). `go tool cover` suma los bloques repetidos.
- Cifras de cobertura, para no confundirlas (las tres pasan el 45 %): el gate del CI une Unit + Integration + Security y midió 80,2 % en el PR #4 (Linux); en local la misma unión dio 79,6 %; `make cover` o `check_coverage.sh` sin perfiles mide solo Unit y da 56,1 %. Comparar siempre la cifra del CI con la unión, no con la de Unit.
- Primera corrida en CI (PR #4): `check_coverage` OK 80,2 %, 9 pruebas de scripts OK, delta vacío y mutación sin archivos (el PR solo cambió scripts y CI), como se esperaba.
- Go local actualizado a 1.27.3 (2026-11-02): `govulncheck` 0 vulnerabilidades y Unit verde.
- Decisión: `delta-check` y `mutation` son pasos del job `pipeline`, no jobs aparte. Porqué: respetan el orden §8 (antes de `semgrep`) y reutilizan `bin/coverage.out` sin artifacts.
- Decisión: go-mutesting = fork `avito-tech` con pseudo-versión fijada (no publica tags) y solo en `pull_request`. Porqué: el original de zimmski está abandonado; en `push` a main el delta es vacío.
- A evitar: go-mutesting deja `report.json` en la raíz aunque `json_output` sea false; `mutation.sh` lo borra y `.gitignore` lo ignora.
- A evitar: en go-mutesting "PASS" = mutante muerto (bueno) y "FAIL" = mutante vivo. El score solo usa los tests del paquete del archivo, así que lo que prueba `internal/arch` no cuenta.
- A evitar: Python en la consola de Windows imprime mal los acentos; el script reconfigura stdout a UTF-8.

## Ejecución nv-04 (2026-11-02)
- Estado: aprobada por Osmar Reséndiz el 2026-11-02 (PR #6), salvo T7. T1–T6 y T8 ejecutadas en la rama `nv-04-auth` (sale de `main` con nv-03). Once endpoints de J1, colecciones `sesiones` y `tokens_un_uso`, `usuarios` mínimo, mailer en memoria y de log, índices por script y suites Database y Contract nuevas. T7 (Google) diferida. Spec en Borrador con evidencia, sin firma.
- Decisión D-1 (resuelta el 2026-11-18 en nv-72 con el camino B; aquí quedó pendiente): Google sin `fecha_nacimiento`. Hasta que el responsable de A1 (Alexander Dominguez Zarate) apruebe la propuesta de la spec, no hay `/auth/google` ni la dependencia `google.golang.org/api/idtoken` (excepción de stack, Apache-2.0, mantenida por Google) ni `GOOGLE_CLIENT_ID`.
- Decisión: llaves `jwt_revocado:{jti}` y `login_fallos:{correo}` aunque la spec nv-04 decía `blacklist:/attempts:/lockout:`. Porqué: la constitución §6 y la alineación del 2026-10-29 fijan esos nombres; nv-01 ya usa `jwt_revocado:`. El bloqueo es la misma llave con 5 o más y su TTL da los minutos del 423.
- Decisión: índices declarados por módulo (`Indexes()`), reunidos en `internal/indexes` y creados solo por `scripts/indexes` (`make indexes`). Porqué: constitución §5; el plan decía "en el arranque".
- Decisión: `sesiones` guarda `jti_vigente` (subido a la hoja J1 en la v3 del Excel junto con `refresh_hash_previo`; su vencimiento se calcula con `ultimo_uso` + vida del access, sin campo extra); al cerrar una, todas, por reutilización o al cambiar contraseña se revoca el access vigente de cada sesión, y al rotar el refresh el access anterior. Porqué: sin eso un teléfono "cerrado" seguía entrando hasta 15 min.
- Decisión: los módulos montan sus rutas con `httpapi.Module` (`Routes(v1, limiter)`) y reciben el validador por constructor; se quitó `Deps.Validator` de nv-02. Porqué: el handler necesita su service y el limitador para sus políticas por ruta; `internal/http` sigue sin importar drivers.
- Decisión: el service se prueba en `tests/integration` (bases reales) y el armado del módulo para pruebas va en `internal/testutil/authtest` (aparte de `testutil` para no crear un ciclo con los tests internos de `auth`). Security, Database y Contract usan `testutil.RunWithStack`.
- Decisión: login 5 por 5 min por IP; `refresh`, `recuperar`, `restablecer` y `verificar-correo` 10 por min por IP, cada una con su llave. Valor provisional (spec), medir antes de endurecer.
- Decisión: `202` sin cuerpo (`c.Status`), porque `SendStatus` escribe "Accepted" como texto.
- Deuda: proveedor real de correo (hoy `mailer.Log` en todos los entornos: los enlaces no salen); `MAIL_FROM` llega con él. Para nv-05: `auth.Service.CreateSession` y `SendVerification` son los puntos de entrada (su spec dice `CrearSesion`).
- A evitar: `require.Equal(..., readAll(t, resp))` consume el cuerpo antes de decodificarlo (EOF); leer primero y luego afirmar.
- A evitar: en Windows, Control de aplicaciones bloquea siempre el `cover.exe` de Go 1.27.3 recién instalado; la cobertura se mide en `golang:1.27.3` con `-v //var/run/docker.sock:/var/run/docker.sock --network host` (Testcontainers funciona desde el contenedor). No se cambió la política.
- A evitar: gosec G101 marca nombres como `tokens_un_uso` o `recuperar_password`; se anota `#nosec G101` con motivo y en `_test.go` se excluye por configuración.
- A evitar: heredocs largos con comillas en el Bash de la herramienta siguen fallando; escribir el archivo directo.
- A evitar: go-mutesting reemplaza el archivo original mientras prueba cada mutante (deja un `.go.tmp`). No hacer `git add`, compilar ni editar `.go` durante `scripts/mutation.sh`: aquí se llegó a stagear un mutante de `password.go`; se corrigió re-stageando tras la corrida.
- Decisión: `/ready` da 503 (`indices_mongodb: error`) si falta un índice declarado; lo verifica `mongo.IndexVerifier` sin crearlo. Porqué: si alguien arranca la API sin `make indexes`, sin `ux_correo` dos registros en carrera crearían cuentas duplicadas; el balanceador no le manda tráfico hasta que existan.
- Decisión: `scripts/mutation.sh` copia el árbol (versionados + nuevos no ignorados) a un directorio temporal y muta ahí; en PR solo `MUTATION_SCOPE` (por defecto `internal/auth/{service,tokens}.go` cambiados) y la completa en `.github/workflows/nightly.yml` (`--full`, 120 min). Línea base: 0,62 sobre los 18 archivos de nv-04.
- Límite conocido de la mutación: con `skip_without_test: true` go-mutesting solo muta archivos con un `_test.go` del mismo nombre, y solo corre las pruebas de su paquete. De 36 candidatos de `internal/` muta 12 (también en `--full`); salta `auth/service.go`, `handler.go`, `repository.go`, `usuarios/repository.go` y todo lo que se prueba en `tests/`. Por eso la línea base 0,62 solo mide 7 de los 18 archivos de nv-04 (`password`, `tokens`, `app`, `roles`, `config`, `mailer`, `registry`) y el 0,79 del alcance de PR solo mide `tokens.go`: ninguno dice nada de la calidad de las pruebas del service. Para medirlo: un `--exec` en el nightly que corra las pruebas de integración del paquete (lento). Un `service_test.go` con repositorios simulados daría el número pero va contra la regla de bases reales.
- Verificado (2026-11-02): la constitución del repo dice `jwt_revocado:{jti}` y `login_fallos:{correo}` desde el primer commit (980dff8), igual que la hoja J1 v3; el critic B2 no tiene excepción por `blacklist:`. `specs/nv-03` sin diferencias con `main`.
- Medición nv-04: cobertura unida 83,7 % (solo Unit 36,4 %; el gate de CI une las cinco suites), delta 81,4 %, mutación 0,62 en 31 min (línea base de 7 archivos, ahora nightly) y 0,79 en 3 min 43 s con el alcance de PR (solo `tokens.go`; ver el límite conocido).
- A evitar: `check_delta_coverage.py` en Windows leía `git diff` como cp1252 y caía con acentos; ahora fija UTF-8. Y medirlo siempre después de unir los cinco perfiles: `check_coverage.sh` sin perfiles sobrescribe `bin/coverage.out` solo con Unit.

## Ejecución nv-05 (2026-11-03)
- Estado: T1–T8 ejecutadas en la rama `nv-05-usuarios` (sale de `main` con nv-04). 16 endpoints de A1, `usuarios` completo con sus 7 índices, `ciudades` con importación, `exportaciones` y el trabajo nocturno de privacidad. Aprobada por Osmar Reséndiz el 2026-11-03 (PRs #7 y #8; firma aparte porque los dos ya estaban fusionados).
- Decisión (revisor, 2026-11-03): D-2 = "mis datos" por enlace de un solo uso de 24 h (`descargar_exportacion` en `tokens_un_uso`) y `POST /usuarios/exportaciones/descargar`. Porqué: no mandar datos personales completos por correo. El JSON vive en `exportaciones.datos_json` solo hasta que se descarga: la descarga lo borra en la misma operación (`TakeReady`, estado `descargada`, `descargada_en`) y el documento queda como registro del límite de una por día hasta que lo borra `ttl_exportacion`.
- Límite conocido: `datos_json` va dentro del documento y un documento de MongoDB no pasa de 16 MB. Hoy solo exportan `usuarios` y `sesiones` (pocos KB); cuando planes, reseñas, check-ins y postales registren su `Exporter` puede crecer. Antes de eso: guardar el archivo en S3 (o GridFS) y dejar en `exportaciones` solo la referencia.
- Decisión (revisor): `gocron` v2.22.0 (MIT) como excepción de stack; corre dentro de la API a las 03:00 de America/Mexico_City con el candado `lock:borrado_nocturno` (SET NX, TTL 30 min, se suelta con script que compara el token). Se usó v2.22.0 y no v2.23.0 porque esta tenía una semana de publicada.
- Decisión: D-1 sigue pendiente; nv-05 no agrega `perfil_completo`.
- Decisión: `internal/usuarios` = modelo y repositorio; `internal/usuarios/account` = service y handler. Porqué: auth usa el repositorio de usuarios y el service de usuarios usa a auth (abrir sesión, verificación, cerrar sesiones); en un solo paquete sería un ciclo.
- Decisión: versión vieja en `If-Match` = 409 y sin cabecera = 400 (la spec decía 412/428). Porqué: la constitución §5 no tiene esos códigos y define el choque de versión como 409.
- Decisión (reemplazada por nv-104: el borrado es inmediato y una cuenta en borrado ya no entra): una cuenta en eliminación pendiente puede iniciar sesión (`User.CanSignIn`). Porqué: al pedir la eliminación se cierran todas las sesiones y entrar es la única forma de cancelar; los tokens de antes sí quedan inválidos. Refuerzo pedido por el revisor: con la cuenta pendiente solo responden `GET /usuarios/yo` y `cancelar-eliminacion`; el resto de rutas con JWT dan 403 con `usuarios.RequireActive`, que lee el estado en cada petición protegida. `logout` y `logout-todos` quedan abiertos (2026-11-03, revisor): cerrar sesión no cambia el estado de la cuenta y la persona debe poder hacerlo.
- Decisión: el código de amigo lo genera el repositorio (31 caracteres sin 0/O/1/I/L, 8 de largo, `crypto/rand`) y reintenta hasta 5 veces si choca con `ux_codigo_amigo`. Porqué: toda cuenta lo trae, también las que crea auth en pruebas; el índice no es parcial.
- Decisión: `jti_expira_en` no existe; nv-04 calcula el vencimiento con `ultimo_uso` + vida del access.
- Decisión: ARCO por registro. Orden del borrado: sesiones → exportaciones → usuario (el documento del usuario al final; si algo falla la cuenta sigue pendiente y se reintenta la noche siguiente). Exportan `usuarios` (perfil sin hashes) y `sesiones` (dispositivo, IP y fechas).
- Excel v3 actualizado (2026-11-03): `PUT /usuarios/yo/gustos` ya dice que no suma puntos y que los 50 se dan al registrarse (hojas A1 y Resumen endpoints; respaldo previo en el scratchpad). El total de `Índice!G27` (=SUM) se recalcula al abrir.
- Pendiente de subir al Excel (hoja A1): colección `exportaciones` y sus 3 índices, tipo `descargar_exportacion`, ruta de descarga, `privacidad.buscable_por_telefono` y los catálogos provisionales de movilidad, tema y unidades.
- Deuda: `Purger`/`Exporter` de planes, check-ins, reseñas y señales llegan con sus módulos; hoy "Borrar mi historial" no borra nada porque no existe historial. Proximidad en el autocompletado de ciudades. Proveedor de correo (sin él, ni la verificación ni el enlace de exportación salen).
- Decisión: el teléfono se normaliza antes de validar (`account.NormalizePhone` quita espacios, guiones, puntos y paréntesis) y lo que quede debe ser E.164; sin `+` y lada del país es 422. Porqué: la spec pide "se normaliza a E.164" y el mismo número escrito distinto debe dar el mismo HMAC (si no, `ux_telefono_hash` no detecta el duplicado).
- Spec nv-05 actualizada por el revisor (2026-11-03) con los 16 endpoints, el guardia de eliminación pendiente, D-2 aprobada y el límite de 16 MB. Se agregaron las pruebas que pedía y faltaban: PATCH concurrente con la misma versión (gana una), dos instancias procesan cada cuenta una sola vez, el enlace de descarga vence a las 24 h y el archivo se borra al descargarlo (en Security).
- A evitar: insertar un usuario sin `codigo_amigo` choca en `ux_codigo_amigo` con el segundo que tampoco lo tenga (el índice no es parcial); insertar siempre con `Repository.Create` o con código.
- A evitar: el validador de `gtefield` reporta el nombre del campo de Go; el mensaje es fijo ("mayor o igual que el mínimo").

## Ejecución nv-06 (2026-11-03)
- Estado: T1–T8 ejecutadas en la rama `nv-06-correo` (sale de `main` con nv-05 cerrada, tras fusionar el PR #8). Adaptador SMTP con la librería estándar, cola en segundo plano, tres plantillas en español, Mailpit en el compose y en las pruebas, aviso de exportación con reintento. Aprobada por Osmar Reséndiz el 2026-11-03 (PR #9).
- Decisión (ajustes del revisor antes de ejecutar): `MAIL_FROM` nuevo (en nv-04 no existía) y obligatorio con `SMTP_HOST`; `Name` en `mailer.Message` para el saludo; en prod la API no arranca sin `SMTP_HOST`, con `SMTP_TLS=none` o con `APP_LINK_BASE` sin `https://`; `SMTP_USER` con `SMTP_TLS=none` falla en cualquier entorno.
- Decisión: dos caminos de correo. Las peticiones usan `mailer.Async` (cola acotada, nunca bloquea, descarta y cuenta si se llena) sobre `mailer.Retrying` (2 intentos, 1 s, `MAIL_TIMEOUT` por intento); el trabajo nocturno usa `mailer.Retrying` directo porque necesita saber si el aviso salió (`auth.Service.WithSyncMailer`). Al apagar, la cola se vacía antes de cerrar las bases.
- Decisión (revisor): cada reintento del aviso de exportación invalida el enlace anterior (`usado_en`) y crea uno nuevo, porque solo guardamos el hash. Tope de 72 h desde `lista_en` (el TTL la borra aunque el aviso no salga); las 24 h de descarga cuentan desde `aviso_enviado_en`, sin pasar de las 72 h.
- Decisión: la autenticación SMTP se niega sin TLS aunque el servidor sea localhost (`smtp.PlainAuth` sí la mandaría ahí). Los errores del envío no llevan la respuesta cruda del servidor; el log solo dice tipo, destinatario enmascarado, resultado ("tiempo agotado", "sin conexión", "rechazado") y duración.
- Para la spec móvil: los enlaces de los correos llevan el token en el **fragmento** (`{APP_LINK_BASE}/restablecer#token=…`, `/exportacion#token=…`; la verificación de correo usa código desde nv-91). La página o la app debe leerlo de `location.hash` (o del intent del App Link), no de la consulta, y mandarlo por `POST` a la API (`restablecer`, `exportaciones/descargar`). Así el token no queda en los logs del servidor que sirve la página ni en el `Referer`. No usar `wherever://` en producción: otra app podría registrar el mismo esquema e interceptar el token.
- Mailpit fijado en `axllent/mailpit:v1.21.8`; en pruebas SMTP 1026 y API 8026 (dev: 1025 y 8025).
- Deuda: proveedor sin elegir (SES, Resend o Brevo; SMTP lo hace cambio de configuración), dominio propio con SPF/DKIM/DMARC, Android App Links, aviso de privacidad con el proveedor como encargado (LFPDPPP), plantillas de marca, rebotes y quejas. Pendiente de subir al Excel: `exportaciones.aviso_enviado_en`.
- Decisión: `// nosemgrep` en el import de `text/template` de `render.go`, con su motivo. Porqué: la regla de Semgrep avisa de XSS, pero ese paquete solo arma la parte `text/plain`; el HTML del correo usa `html/template` y su escape tiene prueba.
- A evitar: Mailpit lista los correos del más nuevo al más viejo; elegir por enlace o asunto, no por posición.
- A evitar: en el Bash de la herramienta, un heredoc de Python con `"\r\n"` se escribe como salto de línea real; para cadenas con escapes usar el editor o un archivo de script.

## Ejecución nv-07 (en curso, 2026-11-03)
- Estado: rama `nv-07-aws-dev` desde `main` (con nv-06 y la firma de nv-05). `infra/aws-dev` escrito y validado (`fmt`, `validate`, Trivy, critic). Perfil `wherever-dev` = `arn:aws:iam::816101201001:user/wherever-deployer` (sin `iam:ListUsers`). Permisos con cuenta comprobados antes del `apply` (IAM, Scheduler, Budgets y SSM responden "no existe", no "acceso denegado") y `run-instances --dry-run` → `DryRunOperation` (ya sin `OptInRequired`). `terraform apply` hecho el 2026-11-03 (21 recursos; un segundo `plan` sin cambios): instancia `i-056aba7efc9f57205`, IP elástica `18.227.230.50`, `https://18-227-230-50.sslip.io`. Arranque terminado (Docker 25, Compose v2.39.4, swap 2 GB), SSM `Online`, `verificar.sh` → OK. Desplegado el mismo día: IP en Atlas, parámetros en `/wherever/dev/` (`APP_ENV=staging`, `TRUSTED_PROXIES=172.16.0.0/12` para confiar solo en Caddy por la red de Docker, llaves JWT/HMAC nuevas distintas de las locales), `/ready` 200 por HTTPS con las cuatro dependencias. Falta: ciclo de apagado/encendido, `verificar.sh` con la instancia apagada, `destroy` y firma. En `/wherever/dev/` hay `HMAC_SECRET` y `JWT_SECRET` (creados a mano a las 15:44, nombres de otra guía) que nada en el repo lee: borrarlos (el permiso automático para escribir en el almacén de secretos se negó; lo corre el usuario).
- Cuentas AWS (nueva experiencia: cada proyecto es una cuenta). `051904434716` = "IntegradOps", la que se creó el 2026-11-03 con el plan gratuito (US$100 de crédito, **vence el 2027-05-02**; al vencer, o se cierra el entorno o se actualiza el plan). El entorno se despliega en el proyecto **"Ctrl Shift Create" = `816101201001`** (creado el 2026-11-02).
- Decisión: MongoDB en Atlas (la EC2 solo corre API, Redis, Neo4j y Caddy); la IP elástica va al Network Access de Atlas. Imagen construida en local y copiada por SSH (repo privado, sin registro). `APP_ENV=staging`.
- Decisión: nada se aplica con el usuario raíz ni con un usuario administrador. Usuario IAM `wherever-deployer` en `816101201001` con `wherever-dev-deployer-policy` (`infra/aws-dev/iam/`: región `us-east-2` y prefijos `wherever-dev-*` / `/wherever/dev/*`, más `ec2:ImportKeyPair` y `ec2:DeleteKeyPair`). El `dev-user` del proyecto tiene `AdministratorAccess`: no se usa para Terraform ni para el MCP.
- Decisión: el presupuesto no descuenta créditos (`include_credit = false`). Porqué: en el plan nuevo todo sale del crédito y, contándolo, la alerta nunca sonaría. La IP elástica (IPv4 pública) cuesta unos US$0.005/h ≈ US$3.6 al mes del crédito aunque la instancia esté apagada.
- Excepción Trivy AWS-0104: salida a 0.0.0.0/0 solo por 443, 80 y 27017 (las IPs de Atlas, Let's Encrypt y repositorios cambian).
- Deuda: la salida no abre SMTP (587/465). Al elegir proveedor de correo, se agrega ese puerto a `egress_ports` en `main.tf`; hasta entonces el correo no sale desde la EC2.
- Lección: `terraform plan` solo lee EC2 y no detecta permisos de IAM, Scheduler, Budgets o SSM atados a otra cuenta; se prueban con lecturas de nombres inexistentes antes del `apply`.
- Lección: la descripción de una regla de Security Group solo acepta `a-zA-Z0-9. _-:/()#,@[]+=&;{}!$*` (sin apóstrofo ni acentos); `plan` no lo valida y el `apply` falló a la mitad en dos reglas.
- Lección: en Windows la CLI de AWS con `--output text` termina en CRLF; `verificar.sh` lo quita con `tr -d '\r'`.
- Entorno local para demos (2026-11-04): el 27017 lo ocupa un `mongod.exe` (servicio de Windows, no es del proyecto) y Atlas rechaza a la API local cuando cambia la IP pública, que alterna entre dos. `.claude/launch.json` (`api-local`, sin commit) arranca la API con Mongo de Docker en 27018 (`MONGO_HOST_PORT=27018 docker compose ... --profile dev up -d --wait`) y Mailpit como SMTP, sin editar `.env`. Esa base local trae índices y 5 ciudades de ejemplo.
- Diagnóstico del 429 del front (2026-11-04): ningún intento llegó a crear cuenta; el registro no mandaba `version_terminos` (422) y el login no mandaba `dispositivo` o enviaba JSON ilegible (400). Cada intento fallido cuenta para el límite.
- Excepción de desarrollo (2026-11-03): la imagen desplegada en la EC2 no salió del `Dockerfile`; es el binario compilado en local desde `d2dc808` (código Go de `main` tras nv-06; nv-07 no toca Go) con la caché de módulos local, sobre `distroless/static-debian12:nonroot`. No es reproducible; el siguiente despliegue vuelve al `Dockerfile` (CI lo construye bien).
- Decisión pendiente del usuario: usuario de Atlas propio del servidor (`wherever-dev-ec2`, `readWrite` solo en `wherever`) y `MONGO_URI` del servidor con él; hoy el servidor usa la misma cadena que el `.env` local, cuya contraseña se mostró en el chat (rotarla también).
- Cuenta `816101201001` creada el 2026-11-02 (plan gratuito nuevo): `t3.small` es elegible (`describe-instance-types --filters free-tier-eligible=true`), sale de los créditos como lo demás.
- Estado de Terraform respaldado fuera del repo en `%USERPROFILE%/wherever-dev-terraform-respaldo/` (con `terraform.tfvars`); repetir tras cada `apply`.
- Lección: `docker build` en esta máquina se colgó dos veces en `go mod download` (más de una hora, `unexpected EOF` del proxy) aunque `curl` al proxy respondía. Alternativa usada: `CGO_ENABLED=0 GOOS=linux go build` en local con la caché de módulos y una imagen de una sola etapa sobre la misma base distroless. Si se repite, conviene una opción en `desplegar.sh`.
- Lección: `MSYS_NO_PATHCONV=1` rompe las rutas `/d/...` que se pasan a programas de Windows (`git -C`); úsalo solo en el comando `aws ssm`.
- Memoria de la `t3.micro` con todo arriba: ~96 MB libres y swap en uso; si la API crece, pasar a `t3.small`.
- Lección: en Git Bash, `aws ssm ... --name /wherever/dev/X` se convierte en ruta de Windows (`parameter/C`). Usar `MSYS_NO_PATHCONV=1`.
- Si cambia la IP de casa se pierde SSH (solo `ssh_cidr`); queda Systems Manager. Se actualiza `ssh_cidr` y se vuelve a aplicar.
- Agent Toolkit de AWS configurado: 25 skills en `~/.claude/skills` y `aws-mcp` en `~/.claude.json` y OpenCode con `AWS_MCP_PROXY_PROFILES=wherever-dev`. Reglas de AWS fuera de CLAUDE.md (decisión del usuario).

## Spec nv-08 (2026-11-04)
- Estado (2026-11-05): nv-08 y nv-09 fusionados (PR #12, #13, #15). `cd-dev` publica en GHCR: run 41988428645 en verde con aviso de sin conexión; `dev` = `7433d30`; se baja con el PAT. El servidor sigue en `d2dc808` porque el timer no está instalado. Lo que sigue en esta entrada es previo. Antes: rama `nv-08-cd`, implementación local sin desplegar. Boundary y política recortados activos, y boundary aplicado a los dos roles (2026-11-04). Falta: ver el ciclo real de 22:00 y 08:00 con el boundary, PAT en `/wherever/dev/GHCR_TOKEN`, variable `API_URL`, PR, `instalar-actualizador.sh` y pruebas reales.
- Decisión: se cancela OIDC + ECR + Systems Manager. Una SCP de la organización (`o-97o0ojcjt7`, cuenta `988573432780`, política `p-d16tlddp`) niega `iam:GetOpenIDConnectProvider` y Organizations no está disponible para el proyecto. Diseño por sondeo: GHCR y timer de systemd en la EC2. GitHub queda sin ningún acceso a AWS.
- Decisión: `deploy-env.sh` excluye `GHCR_TOKEN`; vuelca toda la ruta al `.env` y si no el token llegaría a la API.
- Decisión: antes de actualizar se exige `/ready` 200 de la versión actual, y un digest se registra como fallido solo si la anterior queda sana. Porqué: al arrancar, Neo4j tarda más que `OnBootSec=1min`, y sin esto una imagen buena quedaría marcada para siempre.
- Lección: `persist-credentials: false` impide cualquier `git fetch` posterior en un repo privado; con `fetch-depth: 0` no hace falta. Las dos primeras corridas de `cd-dev` fallaron por eso. `cd-dev` solo se puede probar desde `main`: `workflow_run` usa el workflow de la rama por defecto.
- Límite: `actualizar.sh`, las unidades de systemd y `deploy-env.sh` viven en el servidor y su mantenimiento en `infra/` es manual (`instalar-actualizador.sh`, por SSH desde la IP vigente).
- Límite: `main` no se puede proteger en este plan de GitHub (la API pide Pro o repositorio público); riesgo aceptado solo para desarrollo. El PAT caduca: al vencer, el servidor deja de actualizarse y el workflow termina en rojo.
- Límite: GitHub no distingue una instancia apagada de una caída; ambas dan verde con aviso.
- Pruebas intermitentes sin causa confirmada: en una corrida del usuario fallaron `TestMailer_RegisterSendsVerification`, `TestExport_NoticeWindowNeverPasses72h` y `TestMailerSecurity_TemplatesEscapeHTML`, sin guardar el mensaje; no se reprodujo en otras 3 corridas completas ni repitiendo las dos primeras 15 veces. Con carga, `TestMailer_SlowOrDownServerDoesNotChangeResponses` excede su límite de 500 ms (547–806 ms). Si CI las hace fallar, el CD no publica.
- PR #11 de nv-07 ya fusionado; su firma sigue pendiente (falta `destroy` y retirar `wherever-sin-limites`).

## Ejecución nv-09 (2026-11-05)
- Estado: rama `nv-09-ci-seguridad`, sale de `nv-08-cd`. CI de seguridad en jobs paralelos con gate, y ZAP nocturno. Probado en Actions: PR #13 en verde en unos 5 min, PR #14 con hallazgos plantados en rojo (cerrado sin fusionar), ZAP con 0 altas. Falta ver la tabla en Summary y, tras fusionar nv-08 y nv-09, el PR solo de `docs/`.
- Línea base sin hallazgos: `specs/nv-09/checklists/gates.md`.
- Decisión: se movieron a jobs propios lint, govulncheck, semgrep y `docker build`, en lugar de repetirlos. `critic`, `endpoints` y `sdd` van en `guardrails` porque aplican también a documentos.
- Decisión: ZAP con `.zap/plan.yaml` y el OpenAPI, no `zap-baseline.py`: la API no tiene páginas y el baseline solo vería la raíz. Vio 33 rutas.
- Lección: `critic B3` revisa el orden de los middlewares HTTP, no CI; no detecta cambios del workflow.
- Lección: `ci-pr` solo corre en PR hacia `main`; un PR apilado sobre otra rama no corre CI.
- Lección: el proxy de ZAP usa el 8080 por defecto; con `--network host` choca con la API.
- Lección: un `.semgrepignore` reemplaza las exclusiones por defecto de Semgrep.
- Límite: ZAP no ve respuestas autenticadas. Las reglas `p/` de Semgrep no tienen versión fija.

## Ejecución nv-10 (2026-11-05)
- Estado: rama `nv-10-fuzzing`, PR #16. 11 objetivos de fuzz y 7 pruebas de bordes. Actions en verde: cobertura 83,4 %, job `fuzz` en 15 min 6 s sin fallos. Falta la firma.
- Límite: en Actions, con 2 CPU, `FuzzHandlers` da unas 6 000 ejecuciones por noche; cubre poco comparado con los demás.
- Encendido con el boundary comprobado el 2026-11-05 a las 08:00:47 (nv-08). Timer instalado el mismo día: el servidor pasó solo a `7433d30` en 11 s. Falta probar el regreso automático con una imagen rota y un arranque con el timer activo.
- Lección: `actualizar.sh` corre como root y `deploy-env.sh` dejaba `.env` a su nombre, lo que rompía `docker compose` manual como ec2-user. Ahora hace `chown`.
- Hallazgo corregido: `verify` leía `m`, `t` y `p` del hash sin topes. `t=0` y `p=0` causaban pánico y una `m` enorme mataba el proceso (exit 137, probado con 512 MB). Solo se dispara con un hash alterado en la base. `parseHash` lo valida; los hashes actuales siguen verificando.
- Hallazgo corregido por el fuzz: `NormalizePhone` solo recortaba espacios en los extremos antes de quitar separadores; `"0\n("` dejaba el salto. Sin riesgo: E.164 lo rechazaba después.
- Decisión: sin repositorios simulados, que la spec pedía: no hay interfaces y `AGENTS.md` limita los mocks. `FuzzHandlers` usa la app real con las bases caídas.
- Decisión pendiente del usuario: con `APP_ENV=staging`, `detalle` trae el texto del driver; ante una caída de Atlas, el servidor público mostraría nombres de host. Por diseño (constitución §2), sin cambiar.
- Lección: `app.Test` no reproduce el rechazo por `BodyLimit`; hace falta un servidor real.
- Lección: `go test` con Docker limitado a 512 MB mata al compilador; se compila con `-c` y se ejecuta con el límite.

## Estado de CI/CD (2026-11-05)
- Firmas: nv-07 a nv-10 aprobadas por Osmar Reséndiz el 2026-11-05, con pendientes aceptados en cada `spec.md`. La de nv-07 se dio sin el `destroy`, que antes era condición.
- `wherever-sin-limites` retirado el 2026-11-05: límites y bloqueo de login vuelven a aplicar en staging.
- CD funciona: del merge a `/health` en unos 9 min. Regreso automático probado con una imagen rota: 2 min de caída, vuelve sola y no reintenta. Evidencia en `specs/nv-08/checklists/gates.md`.
- Hallazgo: cada publicación crea 2 versiones en GHCR (`imagetools create` envuelve la imagen en un índice), así que `min-versions-to-keep: 5` guardaba unos 2 o 3 despliegues. Subido a 10.
- En GHCR queda la etiqueta `prueba-rota` hasta que la limpieza la borre; su digest sigue en `failed_digest` y no estorba.

## Ejecución nv-15 (2026-11-05)
- Corrige tres hallazgos de la auditoría: trabajo nocturno que nunca corría en AWS (`JOB_HOUR=21`), alergias sin consentimiento (`privacidad.datos_sensibles`, 422 en gustos) y `detalle` y sondas públicos (`HIDE_INTERNALS=true`). Parámetros en Parameter Store; los toma `deploy-env.sh` al instalar la imagen.
- Se numeró nv-15 porque el usuario agregó nv-11 a nv-14 (Aura y Upstash, balanceador, CloudWatch, infraestructura en el pipeline), sin ejecutar.
- Cambio para la app: pedir `datos_sensibles` antes de mandar alergias.
- Prueba intermitente con dato nuevo: `TestMailer_RegisterSendsVerification` sin correo en 10 s en el primer envío de la suite; 1 de 4 corridas locales.
- Lección: la IP pública de casa alterna y cierra el SSH; lo que se pueda configurar por Parameter Store no depende de ella.

## NV-11 — Datos gestionados externos
- Estado (2026-11-05): el servidor ya usa Upstash y Aura; Redis y Neo4j salieron de la instancia, con sus volúmenes. `verificar.sh` OK y `terraform plan` sin cambios. El servidor corre `f1a28f8` con la reducción de comandos: 5 `/health` no mueven `rate:global`, y un `/ready` lo sube en 1. Falta firmar y contrastar el 40 % con la consola de Upstash.
- Latencia desde el servidor: `/ready` con las tres bases 88 ms en caliente y 352 ms en frío, bajo el límite de 1 s; el 503 del arranque que se vio desde la máquina local no se repitió ahí.
- Medición con `scripts/medir-redis.sh` (comandos que Upstash cobra), antes → después: `/health` 5 → 0; `/ready` 5 → 3; lectura autenticada 6 → 4; escritura autenticada 11 → 7; registro 15 → 9; login correcto 17 → 11; login fallido 18 → 12; refresh 16 → 10; logout 12 → 8.
- Estimación: 2000 peticiones por día laborable (22 días, supuesto, sin tráfico real medido) y 4.6 comandos de promedio dan 202 000 al mes, el 40 % de la cuota. El tope del 60 % equivale a unas 65 000 peticiones al mes. Dos APIs no suben el costo por petición.
- Decisión: `Pipeline` en vez de `TxPipeline` en el limitador. Porqué: Upstash cobra `MULTI` y `EXEC`; el TTL se repara solo porque cada golpe vuelve a mandar `ExpireNX`.
- Decisión: `/health` fuera del límite global. Porqué: el chequeo del balanceador de nv-12 agotaría la cuota por sí solo. **nv-12 debe chequear `/health`, no `/ready`**: serían 887 000 comandos al mes, y una pausa de Aura sacaría a las dos instancias.
- Decisión: `REDIS_ADDR` y `NEO4J_URI` en vez de las cuatro claves de la spec original. Porqué: la API ya las lee y acepta TLS; no hace falta código.
- Aura (2026-11-05): `make siembra` idempotente, 9 nodos y 9 relaciones. Latencia desde la máquina local: 164 ms de mediana y 1 s en la primera conexión, justo en el límite de `/ready`; falta medirla desde el servidor.
- API local contra Upstash y Aura (2026-11-05): registro 201, login 200, perfil 200, refresh 200, logout 204 y token revocado 401; `/ready` 200 en 235-351 ms. Sin credenciales en los logs. Neo4j con clave errónea o inalcanzable: `/ready` 503, `/health` 200.
- Redis desde la máquina local: 85 ms de mediana y 545 ms en la primera conexión. Upstash quedó en `us-east-2`, según su IP.
- Lección: Upstash rechazó con `WRONGPASS` varias claves hasta copiar la cadena de Connect → TCP; no se aclaró la causa. No armes la URL a mano.
- Lección: con una clave mala, `go-redis` muestra `i/o timeout` y no `WRONGPASS`, porque Upstash deja de responder tras el error de `AUTH`. Para diagnosticar, usa `redis-cli`.
- `main` falló en `govulncheck` tras fusionar el PR 21, con el del PR en verde minutos antes: GO-2026-6888 (`brotli`) y GO-2026-6865 (`klauspost/compress`), ambas indirectas. Se subieron a v1.2.7 y v1.20.2. Sin CI verde en `main` no se publica imagen.
- Lección: el grupo de seguridad limita la salida; los puertos de un servicio externo nuevo se abren en `egress_ports` o la API no llega.
- Riesgo aceptado hasta decidir otra cosa: una sola IP dentro del límite global agota la cuota en menos de 3 horas.

## NV-12 — Dos APIs, balanceador y CloudFront (en curso)
- Estado (2026-11-06): todo recreado con los scripts de NV-14 y probado: despliegue escalonado, regreso, compresión, petición larga y límite por cliente con `TRUSTED_PROXY_HOPS=2`. URL final en `cloudfront_url` y en la variable `API_URL`. Faltan que la app compile con ella, `cd-dev` con todo apagado y el encendido de las 08:00.
- Lección: en Git Bash, `export MSYS_NO_PATHCONV=1` también rompe el `curl -o` a `/tmp`: da cuerpos vacíos y parece un fallo de la API. Úsalo solo por comando.
- Decisión: recrear todo y cambiar la URL en una sola ventana. Porqué: la URL de CloudFront cambia al recrear, y la app tendría que cambiarla dos veces.
- Lección: una prueba de regreso debe durar más que el retraso de B; en la primera corrida se restauró `dev` antes de que B llegara a su comprobación.
- Lección: `tls: internal error` al conectar con Atlas suele ser una IP no permitida. Una instancia sin Mongo sigue sana para el balanceador, porque `/health` no consulta bases: revisa `/ready` en cada instancia tras tocar Atlas.
- Decisión: CloudFront da el HTTPS, sin dominio. Porqué: ACM no valida `sslip.io` y no hay dominio propio.
- Decisión: puerto 22 cerrado e instalación por Systems Manager. Porqué: la IP del operador cambia con frecuencia. Exige `ssm:SendCommand` en la política del deployer.
- Decisión: la IP del cliente sale de `X-Forwarded-For` a `TRUSTED_PROXY_HOPS` del final, y no de la primera entrada. Porqué: Fiber sin `EnableIPValidation` devuelve la cabecera tal cual; hoy no se explota porque Caddy la limpia, pero el balanceador la conservaría y un cliente evadiría el límite de login.
- Prueba (T03, 2026-11-05): la cuenta permite crear balanceador y CloudFront; se borraron y quedan 0. La política necesitó además `ec2:GetSecurityGroupsForVpc`.
- Decisión: la compresión tampoco toca `POST /usuarios`. Porqué: el registro también devuelve tokens, no solo `/auth`.
- Pendiente de nv-15: el trabajo de las 21:00 del 2026-11-05 quedó sin revisar: la sesión se reinició antes y la instancia se apagó a las 22:00. Sus logs viven en el contenedor: se leen después de las 08:00 y **antes de fusionar otro PR**, porque instalar una imagen recrea el contenedor y los borra.
- Lección: `critic-guardrails.sh` guarda su propia lista del pipeline y `check_endpoints` exige fila hasta para las sondas: al cambiar el pipeline o una ruta hay que tocarlos.
- Decisión: varias cabeceras `X-Forwarded-For` cuentan como una lista. Porqué: la primera la puede escribir el cliente.

## NV-13 — Observabilidad en CloudWatch (en curso)
- Estado (2026-11-06): logs en CloudWatch funcionando en el servidor. Las alarmas `errores`, `respuestas` y `dependencia` sonaron a los 50 s con un contenedor aparte; Insights devuelve resultados; 0 datos sensibles en 31 líneas reales. Correo de alarma recibido el 2026-11-06. Faltan ver el evento dentro de una instalación real con la siguiente imagen y contrastar el volumen estimado (unos 14 MB al mes).
- NV-15: el trabajo de las 21:00 corrió el 2026-11-05 sin fallos y sin pendientes.
- Decisión: el logger también oculta correos y credenciales de URI dentro de cualquier texto. Porqué: solo miraba el nombre del campo, y el texto de un error de MongoDB puede traer un correo; ahora esos logs salen de la instancia.
- Decisión: timer `wherever-sonda` que consulta `/ready` cada 5 minutos. Porqué: nadie más lo consulta con frecuencia, y la alarma nunca sonaría. Cuesta el 2 % de la cuota de Redis por instancia.
- Decisión: controlador `awslogs` en modo `non-blocking`. Porqué: una caída de CloudWatch no debe impedir que la API arranque.
- Lección: `log_event` tragaba su error con `|| true` y los eventos no se registraban, así que la alarma de regreso no podía sonar. Lo que no debe detener un flujo igual debe avisar: ahora escribe el fallo en el journal.
- Lección: cambiar el controlador o instalar una imagen recrea el contenedor y borra sus logs locales.
- Lección: al adjuntar una política, IAM tarda unos minutos en propagar y la misma llamada pasa y falla alternadamente. Antes de un `apply`, repite una lectura hasta verla pasar varias veces seguidas.
- Lección: una política administrada no pasa de 6144 caracteres; la del deployer ya no admite más, y lo nuevo va en políticas aparte.

## NV-14 — Crear y eliminar la infraestructura (en curso)
- Estado (2026-11-06): el docente aceptó scripts versionados, según Osmar Reséndiz. Ciclo real hecho: 55 recursos borrados y 53 creados, y la API instalada sola en las dos instancias. Falta firmar.
- Decisión: scripts y no workflow. Porqué: el docente lo acepta y evita claves de AWS de larga duración en GitHub, lo que respeta la decisión de NV-08.
- Decisión: el estado de Terraform sigue local, con respaldo automático. Porqué: el bucket de S3 solo hacía falta para que corriera en GitHub; un solo operador no lo necesita. Si se pierde esa máquina, se pierde el estado: copia el respaldo a otro lado.
- Lección: una instancia recreada no se instalaba sola: no tenía archivos, y `actualizar.sh` exigía `/ready` 200 de una versión que aún no existe.

## Ruta hacia la evaluación (nv-16 a nv-53)
- Estado (2026-11-08): 38 specs en borrador, revisadas contra el código. 19 en la ruta prioritaria y 19 pospuestas hasta después del 2 de diciembre. Ninguna ejecutada.
- Decisión (2026-11-10, Osmar Reséndiz): se ejecutan **todas** las specs, no solo la ruta prioritaria. Las olas 1 a 3 siguen primero porque responden a la auditoría; las olas 4 a 7 siguen después, en orden de dependencias. Riesgo: son unas 240 tareas y quedan unos 22 días; nv-11 a nv-14 tomaron cerca de dos días cada una. Si el tiempo no alcanza, lo que quede sin hacer el 2 de diciembre es de las olas 4 a 7.
  - Ola 1, catálogo y recomendaciones: nv-20, 21, 23, 24.
  - Ola 2, planes con IA (hallazgo C1): nv-26 a nv-33, con Gemini (ver nv-26).
  - Ola 3, amistades, ML y grafo: nv-34, 35, 36, 50, 51, 52, 53. nv-34 a 36 entran porque el grafo de nv-52 y 53 necesita amistades.
  - Ola 4, plataforma y catálogo completo: nv-16 → 17 → 18 → 19, y nv-22 y 25. Va antes que las demás porque nv-42 y nv-46 dependen de la caché de nv-18, y nv-19 publica el aviso con el proveedor de IA.
  - Ola 5, grupos y notificaciones: nv-37 → 38 → 39, nv-40 → 41.
  - Ola 6, imágenes y moderación: nv-42 → 43, nv-44 → 45.
  - Ola 7, sin conexión y cifrado: nv-46 → 47, nv-48 → 49. nv-48 y 49 solo dependen de nv-05: si se adelantan, se cifran menos datos ya guardados.
- Costos nuevos fuera de la ruta prioritaria: S3 y la distribución de imágenes (nv-44) y Firebase (nv-41, gratis en su capa básica). Revisar el presupuesto de US$50 antes de la ola 6.
- Falta en la ruta: el correo (C4) sigue sin proveedor y ninguna spec lo resuelve.
- Estimación de Redis con la ruta prioritaria: la base sigue en unos 40 % de la cuota. Generar planes suma unos 11 comandos por petición (límite 3, revocación 1, límite de IA 3, caché 2, gasto 2); con 50 al día, menos del 2 %. Las demás rutas nuevas no usan Redis fuera del limitador. Total estimado: unos 42 %. Con todas las specs hay que rehacerla: el cierre de votaciones de nv-39 por sí solo suma cerca del 7 % (unos 49 %) y el tope diario de IA lleno otro 16 % (unos 65 %). La caché de nv-18 (medida el 2026-11-12) suma 1 comando por acierto y 2 por fallo en fichas y categorías: cerca del 3 % más (ver nv-18). Con todas las specs la estimación ya pasa del tope del 60 %: revisar plan B de nv-11 antes de la ola 5.
- Hallazgos de la revisión de las olas 4 a 7 (aplicarlos al ejecutar cada una):
  - nv-17: ya existe `internal/shared/pagination`; lo que falta es firmar el cursor y reutilizar `internal/shared/etag` de nv-16.
  - nv-19: `version_terminos` y la fecha de aceptación ya viven en la privacidad del usuario (nv-05).
  - nv-22: el índice de texto de Mongo no tolera errores de escritura; hace falta Atlas Search u otra técnica.
  - nv-37: sus pruebas incluyen unirse por enlace, que es de nv-38.
  - nv-38: los enlaces de la app dependen de la URL de CloudFront, que cambia al recrear.
  - nv-39: el cierre de votaciones cada minuto con dos instancias gasta cerca del 7 % de Redis.
  - nv-41: el JSON de Firebase tiene varias líneas y `deploy-env.sh` escribe una variable por línea; el nombre `fcm-service-account` tampoco es válido como variable.
  - nv-44: `destruir.sh` falla con un bucket con objetos si Terraform no lo vacía (`force_destroy`).
  - nv-45: la API tiene 192 MB y una foto de 4000x4000 decodificada ocupa unos 64 MB; la biblioteca estándar de Go no lee ni escribe WebP.

## NV-26 — Cliente de IA con Gemini (en curso)
- Estado (2026-11-09): rama `nv-26`. Interfaz `ia.Modelo`, adaptador de Gemini (`generateContent` con `responseJsonSchema`), validación estricta con un reintento, anonimización de la frase y configuración (`GEMINI_API_KEY`, `IA_MODELO_ID`, `IA_TIMEOUT`). Unit verde. Prueba en vivo con `gemini-3.5-flash-lite`: 20 de 20 válidas, 0 429, p50 870 ms y p95 1169 ms, unos 150 tokens de entrada por frase. Falta la firma.
- Hallazgo de la prueba en vivo: cabe de sobra en el plazo de 8 s de nv-33 con dos llamadas. Calidad mejorable: «con la banda» salió sin compañía; se afina en las instrucciones de nv-31, no en el adaptador.
- Operación: la llave vive en SSM (`/wherever/dev/GEMINI_API_KEY`). La prueba en vivo la toma de ahí al entorno del contenedor sin imprimirla; no hace falta copiarla a `.env`.
- Decisión (revisor): Gemini, capa gratuita, en lugar de Bedrock. Porqué: la cuenta de AWS tiene cuota cero para los modelos de Bedrock. El adaptador de Bedrock queda como opción futura detrás de la misma interfaz; no se agregaron permisos de Bedrock a IAM.
- Decisión: un 429 de Gemini es `ErrLimiteProveedor`, no se reintenta y responde el motor de reglas. Nuestros límites (nv-28) son el 80 % de los que AI Studio muestra para el proyecto con `gemini-3.5-flash-lite` (2026-11-09: 15 por minuto, 500 por día, 250 000 tokens por minuto): 12 llamadas por minuto y 400 por día, con el día en hora del Pacífico como el del proveedor. La documentación pública ya no publica cifras de la capa gratuita; si cambia el modelo, se vuelven a leer en AI Studio.
- Redis: con el tope diario de IA lleno (200 generaciones) la estimación sube de unos 42 % a unos 58 % de la cuota de Upstash.
- Decisión: la llave va en el encabezado `x-goog-api-key`, nunca en la URL, para que no salga en errores de `net/http`; el logger oculta además cualquier `AIza…` en texto libre.
- Privacidad: la capa gratuita usa lo enviado para mejorar los productos de Google y permite revisión humana. Solo viaja texto anonimizado y datos públicos de negocios; el aviso lo dice en `docs/aviso-privacidad.md`. Sus términos exigen 18 años o más (el registro ya lo exige) y prohíben la capa gratuita para personas del EEE, Suiza y Reino Unido.
- Red: sin cambios; las instancias ya salen por 443 a cualquier destino.
- A evitar: en Windows, Control de aplicaciones bloquea `gofmt`, `vet` y los `*.test.exe`; correr todo en `golang:1.27.3` con Docker.

## NV-27 — Tope de gasto y caché de la IA (en curso)
- Estado (2026-11-11): rama `nv-27` desde `main`. `ia.Guardia` envuelve el modelo con el tope mensual y la caché; `usos_ia` registra cada llamada. Unit, lint, critic, SDD y endpoints en verde; Integration en el CI del PR. Falta la firma. Sin cableado: lo arma quien llame a la IA (nv-31, nv-33).
- Decisión: la guardia es a su vez un `ia.Modelo`, así el reintento de `ia.GenerarValidado` también pasa por el tope. La caché va en `Guardia.GenerarValidado` y solo guarda salidas ya validadas; si guardara antes de validar, el reintento leería la misma salida inválida.
- Decisión: colección `usos_ia` (la spec decía `ia_uso`; la regla pide plural en español). Llaves `cuota:ia_gasto:{AAAA-MM}` (micro-USD, mes en UTC) y `cache:ia:{huella}` (1 h).
- Decisión: sin la llave del mes se reconstruye desde `usos_ia` con `SET NX`; con Redis caído se lee `usos_ia`; sin los dos se cierra (`ErrGastoDesconocido`). La caché no cierra.
- Privacidad: ARCO quita `usuario_id` de `usos_ia` en lugar de borrar, para no bajar el gasto del mes; la exportación lista los usos sin ids. TTL de 400 días.
- Configuración: `IA_TOPE_USD_MES` (5, máximo 50), `IA_PRECIO_ENTRADA_USD_MTOK` e `IA_PRECIO_SALIDA_USD_MTOK` (0 en la capa gratuita). Con costo cero el gasto cuesta un solo `GET` por llamada.
- A evitar: escribir en los logs campos `dependencia` o `evento` fuera de su uso: alimentan alarmas de CloudWatch. La guardia usa `parte`.

## NV-28 — Límites y protección de datos en la IA (en curso)
- Estado (2026-11-11): rama `nv-28` desde `nv-27`, PR contra `nv-27`. Límite por usuario y global dentro de `ia.Guardia` (`internal/ia/limite.go`), `ia.SoloDeLaLista` para los ids y `IA_LIMITE_HORA/MIN/DIA`. Build, vet, Unit, lint, critic, SDD y endpoints en verde; Integration (`ia_limite_test.go`) y Security (`ia_security_test.go`) en el CI del PR. Falta la firma. Sin cableado: lo arma nv-31/nv-33.
- Corrección de drift: la spec decía `ia_uso` (es `usos_ia`) y la tarea 10 por hora (son 5 generaciones, hasta 10 llamadas); los límites no eran una pieza aparte sino parte de la guardia.
- Decisión: el global va en `Guardia.Generar` (cuenta cada llamada, también el reintento) y el del usuario en `GenerarValidado` después de la caché (cuenta generaciones; un acierto no cuenta). Sin usuario en el contexto se usa la cubeta `rate:ia_usuario:sin_usuario`: olvidar `ia.ConUsuario` no quita el límite.
- Decisión: ventanas fijas con `SET NX` + `INCR` + `PTTL` en un Pipeline (3 comandos por ventana, `TestPresupuestoRedis_LimitesIA`). La hora del usuario empieza con su primera generación y `Regreso` sale del TTL real. Las llamadas rechazadas también cuentan. Sin Redis se cierra (`ErrLimiteDesconocido`).
- Decisión: el día global es el de `America/Los_Angeles`, como la cuota del proveedor; `cmd/api` ya importa `time/tzdata`. Los máximos de configuración (15 por minuto, 500 por día) son los de la capa gratuita.
- Privacidad: `Security/IA` prueba con el adaptador real contra un servidor local que la frase solo va en el turno de usuario, que un id ajeno se descarta, que ni correo, teléfono, coordenadas, enlaces ni el id del usuario viajan, y que ni `usos_ia` ni la caché guardan la frase.
- A evitar: `resultadoDe` con un `switch` por error superaba el gocyclo de 10; ahora es una tabla. Agregar un error nuevo de la guardia es una fila.

## Spec nv-16 — Versión de la app y mantenimiento (2026-11-09)
- Estado (2026-11-12): aprobada por Osmar Reséndiz con la enmienda 1.7.0 e implementada. Local: build, vet, Unit, lint 0, critic, `check_endpoints` y `check_sdd`; el resto lo corre el CI del PR. Falta cargar las cinco claves en `/wherever/dev/` y probar 426, 304 y 503 por CloudFront. Define `GET /api/v1/configuracion` (cinco campos, ETag/304), `X-App-Version` con 426 y `MODO_MANTENIMIENTO` con 503.
- Decisión: la etapa `version` entra entre `rate_limit_writes` y `jwt`, y el 426 se agrega a `apperr`. Solo actúa sobre `/api/v1/`, para que una ruta inexistente siga dando 404. Exige enmienda de la constitución §4/§5 (1.7.0; la 1.6.0 ya la usó nv-12), actualizar `critic B3` y `TestPipeline_ConstitutionalOrder`. Sin la enmienda, nv-16 no se fusiona.
- Decisión propuesta: cabecera ausente o ilegible no bloquea; solo un semver numérico válido y menor da 426. Es aviso de compatibilidad, no control de acceso.
- Decisión propuesta: auth queda exenta del 426 para poder cerrar sesión, refrescar y recuperar la cuenta durante la actualización; `configuracion` queda exenta para que la app sepa qué instalar. En mantenimiento, la configuración sigue en 200/304 y el resto no exento da 503 con `Retry-After: 60`.
- Decisión propuesta: los valores viven en `APP_VERSION_MINIMA`, `APP_VERSION_ACTUAL`, `TERMINOS_VERSION`, `AVISO_VERSION` y `MODO_MANTENIMIENTO` (Parameter Store en el servidor); se leen al arrancar. El actualizador no reinicia por un cambio de parámetro: encender el mantenimiento es un paso manual por Systems Manager en cada instancia.
- Decisión propuesta: ETag débil (`W/`), porque la compresión puede mandar el cuerpo en gzip y un ETag fuerte debería cambiar con la codificación.
- Corrección de drift: la lista del pipeline en la constitución §4 omitía `request_timeout`; la enmienda de nv-16 la deja igual al código real.
- A evitar: comparar versiones como texto (`1.10.0` quedaría antes que `1.9.0`); crear otro tipo de error con estado 503 para mantenimiento (`KindFromStatus` recorre un mapa y el resultado no sería determinista).
- Lección: `configuracion.NewService` no devuelve error (la respuesta solo tiene textos y un booleano): con un `if err` más, `buildModules` pasaba el gocyclo de 10.
- Lección: los scripts de Python en Windows escriben CRLF si no se abre con `newline=''`; un `.sh` con CRLF rompe bash en el CI. Los gates que usan `git` (`critic`, `check_sdd`) no corren dentro de Docker en un worktree: correrlos en el host y `check_endpoints` (necesita Go) en Docker.

## Spec nv-20 — Negocios aprobados, categorías y carga semilla (2026-11-10)
- Estado (2026-11-10): implementada en la rama `nv-20`, con las cinco suites verdes, lint, gosec y Semgrep en 0. Falta la firma y cargar el CSV real de 20 a 30 negocios del piloto (T21): todavía no existe. Crea `negocios` (A2/A5), `POST /api/v1/admin/negocios/importar` y `GET /api/v1/categorias`; corre antes que nv-17 y nv-18 (ola 4).
- Corrección de drift: el stub hablaba de 15 gustos y estados `pendiente/suspendido`; el Excel A2/A5 define 6 giros (`categoria` singular), estados `borrador/en_revision/aprobado/rechazado/pausado`, `slug` único, `nombre_normalizado`, `nivel_precio` y `calificacion` como objeto. Los gustos de A1 son texto libre (3–10) y no se tocan.
- Decisión propuesta: no hay colección ni paquete `categorias`; el catálogo de 6 giros es una constante en `internal/negocios` y los conteos salen de `negocios` aprobados. `GET /categorias` devuelve giros, etiquetas/servicios con conteo y filtros estáticos; no ETag/304 y `no-store` hasta nv-18.
- Decisión propuesta: semilla idempotente por `slug` (CSV o JSON, 1–100 filas), valida fila por fila, éxito parcial y deja `aprobado`. `propietario_correo` opcional; si falta, el admin que importa es el dueño provisional. `qr_checkin` se genera al crear y no cambia; reimportar no pisa calificación, cupones ni sello.
- Decisión propuesta: extensiones al modelo A2: `version` (futuro If-Match de A5), `horario_min[]` (filtro de nv-21) y `alergenos[]` (filtro duro de nv-23). Los 9 índices salen de A2/A5 y solo los crea `scripts/indexes`.
- A evitar: usar `categorias[]`/`precio_nivel`/`nombre_norm` del stub; contar negocios no aprobados; crear `internal/categorias` o `scripts/indices_negocios`; duplicar al reimportar; resetear campos de control; agregar ETag sin nv-18.
- Lección: la validación por fila supera el gocyclo de 10 si va en una sola función. Se parte en ayudantes (`csvRow`, `checkHorario`, `validateIdentity`, `activeAdmin`, `owner`, `newBusiness`); correr `golangci-lint` v2.15.0 en Docker antes de abrir el PR.
- Lección: `version` va solo en `$inc` (MongoDB rechaza el mismo campo en `$setOnInsert` e `$inc`); en un alta queda en 1.
- Pendiente para nv-23: `alergenos[]` lista lo que el negocio contiene y una lista vacía no distingue «sin alérgenos» de «sin dato». Antes del filtro duro, definir cómo se marca un negocio sin dato para no recomendarlo a alguien con alergias.
- Proceso: PR 36 se fusionó en `specs-nv-16` después de que esa rama entró a `main`, así que su commit llega a `main` con el PR de nv-20. Revisar la base de un PR apilado antes de fusionarlo.

## Spec nv-17 — Paginación firmada y validadores HTTP (2026-11-10)
- Estado (2026-11-12): aprobada e implementada en la rama `claude/nv-17-af35a1`. Local verde (build, vet, Unit, lint, critic, sdd, endpoints); Integration, Security, Database y Contract en el CI del PR. Pendiente del operador: cargar `/wherever/dev/CURSOR_HMAC_KEY` (SecureString, 32+ bytes) antes de desplegar y probar 200/304 y `no-store` por CloudFront.
- Corrección de drift: la spec suponía que no había lista que migrar, pero `/lugares` (nv-21) y `/planes` (nv-30) ya paginaban sin firma. El usuario aprobó migrarlas aquí, así que `CURSOR_HMAC_KEY` entra ya como obligatoria (config, `.env.example`, `deploy-env.sh`, `nightly.yml`, `testutil.CursorKey`).
- Decisión: cursor `base64url(JSON{_id,orden,ambito}).base64url(HMAC-SHA-256)`; `hmac.Equal` antes de leer el JSON. `Signer.Scope(nombre, partes…)` usa un HMAC truncado con llave, así el ámbito no deja leer la ubicación ni el id. Lugares: orden, categoría, precio, abierto, radio y lat/lng. Planes: dueño y pestaña.
- Decisión: un solo `Signer` en `buildBusinesses` (`cmd/api`), inyectado con `WithCursor` en negocios y planes; un service sin `Signer` falla cerrado. `validation.Position(signer, scope, raw)` es el único camino a una posición y da 422 `cursor`; la regla `cursor` del validador solo mira la forma (`pagination.Valid`).
- Decisión: ETag/304 en `GET /ciudades/autocompletar` con `public, max-age=60` (una sola serialización con el `JSONEncoder` de Fiber); `no-store` en `/usuarios/yo` y `/auth/sesiones`, sin 304.
- A evitar: probar una ruta pública con `sendWithHeaders` (manda `Bearer` vacío = 401); `max=200` en el `cursor` de un DTO (el firmado mide ~220; se subió a 300); poner datos legibles en el ámbito; agregar otro `if err` en `buildModules` (gocyclo 10) o un tercer chequeo de llave en `Config.validate` (se movieron a `validateKeys`).
- Efecto: los cursores de `/lugares` y `/planes` emitidos antes del despliegue dan 422; la app reinicia en la primera página. Rotar la llave hace lo mismo.

## Spec nv-18 — Caché en Redis (2026-11-12)
- Estado (2026-11-12): ejecutada en la rama `claude/nice-almeida-3fcaaa`, firma de Osmar Reséndiz pendiente. Local verde (build, vet, Unit, lint 0, critic, sdd, endpoints); Integration, Security, Database y Contract en el CI del PR.
- Corrección de drift: la spec pedía cachear la configuración, pero nv-16 ya la lee en memoria al arrancar; en Redis solo gastaría comandos. Se cachean categorías (1 h) y fichas de negocio (5 min). Listas, mapa y autocompletar no: dependen de la consulta.
- Decisión: paquete `internal/platform/cache`, `cache.Obtener(ctx, c, clave, ttl, fn)` genérico con `singleflight` (una consulta por clave e instancia) y llaves `cache:categorias:todas` y `cache:negocio:{id}`. La carga compartida usa `context.WithoutCancel` con plazo de 10 s, para que cancelar la primera petición no tumbe a las demás.
- Decisión: cualquier error de Redis (caído o cuota de Upstash agotada) apaga la caché 30 s y responde MongoDB, con un solo aviso por pausa. Así se cumple «desactivar la caché antes de que falle la API» sin otra variable de configuración.
- Decisión: la ficha guarda las ventanas de horario y «abierto ahora» se recalcula en cada petición. `Upsert` pasó a `FindOneAndUpdate` (documento anterior, solo `_id`) para borrar la ficha del negocio actualizado; la importación hace un solo `DEL`.
- Presupuesto medido (`TestPresupuestoRedis_CacheDeFicha`): fallo = limitador + 2 (`GET` + `SET`), acierto = limitador + 1. Las cifras de las operaciones de nv-11 no cambian. Estimación: si una de cada cuatro peticiones (11 000 al mes) es ficha o categorías, con 70 % de aciertos, suma unos 14 300 comandos, cerca del 3 % de la cuota (base ruta prioritaria ~43 %; con todas las specs ~68 %). Peor caso, todas las peticiones fallando la caché: +88 000, el 18 %.
- A evitar: guardar «abierto ahora» en la caché (se congela 5 min); usar la llave en el aviso del log (puede llevar un id); modificar el valor que devuelve `Obtener` (lo comparten las peticiones simultáneas).
## Spec nv-21 — Lista, ficha y mapa de lugares (2026-11-10)
- Estado (2026-11-10): implementada sobre `main` (ya trae nv-20); falta la firma. Crea `GET /api/v1/lugares`, `/lugares/mapa` y `/lugares/{id}` dentro de `internal/negocios` (sin paquete nuevo ni índices nuevos).
- Corrección de drift: la spec decía «minutos de la semana»; nv-20 guarda `horario_min[]` como `{dia, desde, hasta}` por día con `hasta` > 1440 al cruzar medianoche. Abierto = ventana de hoy con `desde ≤ m < hasta` o la de ayer con `hasta > m + 1440`, en `America/Mexico_City`. Misma regla en Go (`OpenAt`) y en Mongo (`openAtFilter`, `$elemMatch`).
- Decisión: todos los filtros van en `$geoNear.query` o `$match` antes del `$limit`, unidos en `$and` para que los dos `$or` (abierto ahora y cursor) no choquen. Por distancia, la página siguiente usa `minDistance` y un `$match` quita los empates ya entregados por `_id`.
- Decisión: el cursor compartido guarda `orden:valor` en `orden`; un cursor de otro orden es 422. Radio 5 km por defecto y 20 km máx.; mapa con 100 pines y luego celdas de `360/2^zoom/4` grados (máx. 400).
- Privacidad: el error de `List` no lleva el texto de MongoDB (podría repetir la ubicación); un test revisa que `lat`/`lng` no lleguen a los logs.
- A evitar: escribir `` `lat`/`lng` `` en `docs/endpoints.md`: `check_endpoints` lee `` `/` `` como la ruta `GET /`. Los scripts con `git rev-parse` fallan en Docker desde un worktree; montar el `.git` principal y usar `GIT_DIR=/gitmain/worktrees/<nombre>` con `GIT_WORK_TREE=/src`.
- A evitar: editar con Python en Windows sin `newline=''`: deja CRLF y `gofmt -l` marca el archivo entero.

## Spec nv-23 — Filtros duros y puntuación de recomendaciones (2026-11-10)
- Estado (2026-11-10): implementada en la rama `nv-23` sobre `main` (ya trae nv-21); falta la firma. Paquete `internal/recomendador` sin endpoints: `Recomendar(ctx, fuente, pesos, contexto, n)` para nv-24 y nv-31.
- Corrección de drift: el plan creaba `internal/clima` (es nv-25) e `internal/inicio` (es nv-24) y tocaba `cmd/api`, `.env.example` y `docs/endpoints.md`; no hacen falta. Los pesos van embebidos en `internal/recomendador/pesos_recomendador.json` (la imagen no copia `configs/`) y se validan al llamar `Recomendar` (`ErrPesos`); nv-24 los valida al arrancar cuando haya consumidor.
- Decisión (cierra el pendiente de nv-20): `alergenos: ["ninguno"]` (`negocios.AllergenNone`, va solo) = declaró que no contiene ninguno; lista vacía = sin dato. Con alergias pasa solo quien tiene dato y no contiene ninguna; si `gustos.alergias` (texto libre) trae algo fuera del catálogo, pasa solo `["ninguno"]`. Los negocios ya cargados con lista vacía dejan de recomendarse a quien tiene alergias hasta que declaren.
- Decisión: filtros duros en `$geoNear.query` vía `negocios.Repository.Candidates` (reusa `List` de nv-21 por distancia, sin índices nuevos) y otra vez en Go (`Filtro.Cumple`) antes de puntuar. Dieta: solo las `restricciones` que están en el catálogo. «No me interesa» llega como ids: aún no hay colección.
- Decisión: pesos presupuesto 0,20, distancia 0,20, horario 0,10, clima 0,10 (fijo 0,5 hasta nv-25), gustos 0,25, calificación 0,15; total a un decimal para que el orden no dependa del redondeo; empates por calificación y luego id.
- A evitar: tratar una lista vacía de `alergenos` como «sin alérgenos»; poner cifras, alergias o dieta en `por_que`.

## Spec nv-29 — Modelo de plan, paradas y traslados (2026-11-11)
- Estado: implementada en la rama `nv-29` sobre `main`; falta la firma y el CI del PR (Integration, Security, Database, Contract). Paquete `internal/planes` sin endpoints (llegan con nv-30): modelo, `Recalcular`, `Calculadora`, repositorio con `UpdateIfVersion` y ARCO.
- Corrección de drift: movilidades con el catálogo de nv-05 (`a_pie`, `bicicleta`, `auto`, `transporte_publico`), no «bici/transporte». Velocidades en `planes.DefaultVelocidades()` por constructor, no en `.env.example` (sin consumidor que las ajuste). `Contract/Planes 3` pasa a `Unit/Plan_FormaJSON`: sin rutas no hay contrato HTTP. Sin cambios en `docs/endpoints.md` ni `scripts/routes`.
- Decisión: `Recalcular(plan, lugares, velocidades)` es pura y es la única que escribe `traslados` y costos; si falla no deja cálculos a medias. `Calculadora.Aplicar` carga los negocios con `negocios.Repository.FindVisibleMany` (aprobados y no eliminados, solo ubicación y horario). Abierto = `OpenAt` al llegar y en el último minuto de la estancia.
- Decisión propuesta: `precio` de la parada es por persona; `costo_total` = suma × `personas`. Km a 2 decimales y minutos hacia arriba.
- Decisión: versión vieja = `ErrVersionConflict` (409) y plan ajeno o borrado = `ErrNotFound` (404), como nv-05. Ojo nv-30: su tabla dice 412/428; usar 409/400 como el perfil.
- Decisión: ARCO registra `planes.Privacy` antes de `usuarios` (el usuario se borra al final). «Borrar mi historial» no borra planes (contenido, no historial).
- A evitar: guardar un plan sin pasar por `Recalcular`; `type assertion` sin comprobar en pruebas (errcheck de golangci-lint): decodificar a un struct.

## Spec nv-30 — Guardar, leer, editar y repetir planes (2026-11-11)
- Estado: implementada en la rama `nv-30` sobre `nv-29` (PR contra `nv-29`); falta el CI del PR y la firma. DTO, service y handler en `internal/planes`, 10 rutas bajo `/api/v1/planes`, todas con JWT.
- Corrección de drift: la tabla decía 412/428 y 403; se usa 400 sin `If-Match`, 409 con versión vieja y 404 para plan ajeno (no revela que existe), como nv-05. `If-Match` también en las rutas de paradas: cada una cambia la versión del plan.
- Decisión: toda edición pasa por `Service.edit` (carga del dueño, compara versión, cambia, `Calculadora.Aplicar`, `UpdateIfVersion`). «Reordenar» reparte las mismas horas de llegada en el orden pedido, porque el plan siempre va en orden de llegada (nv-29).
- Decisión: `fecha` es un día de `America/Mexico_City` (00:00 local guardado en UTC, `negocios.MexicoCity()`); cambiarla o clonar mueve cada parada los mismos días. Clonar crea ids de parada nuevos y no copia reservas ni integrantes.
- Decisión: pestañas `proximos` (desde hoy, ascendente, por defecto), `pasados` (antes de hoy, descendente) y `guardados` (todos los activos, descendente) con cursor `pestana:fecha` + id; cursor de otra pestaña = 422. Firmado desde nv-17 (ámbito: dueño y pestaña).
- Decisión: las escrituras pasan por `usuarios.RequireActive` (cuenta en eliminación pendiente = 403); los errores de MongoDB salen como 503 sin texto (podría repetir nombre o notas).
- A evitar: devolver 403 para un plan ajeno; usar `apperr` como variable de paquete (se crea en cada llamada).

## Spec nv-31 — Interpretar la frase y armar candidatos (2026-11-11)
- Estado: implementada en la rama `nv-31` sobre `nv-29` (PR contra `nv-29`); falta la firma y el CI del PR. Paquete `internal/asistente` con `POST /api/v1/planes/generar`; doble de IA en `internal/testutil/iatest` y en `authtest.Env.IA`.
- Corrección de drift: el flujo de la spec incluía `armarItinerario` con IA y verificar, que son de nv-32; nv-31 arma por reglas (hasta 3 paradas de los 15 candidatos, giros distintos primero, abierta al llegar y al salir, dentro del presupuesto) y `Recalcular`. No existe `docs/ia.md` y `Recomendar` ya era pública. Sin colección ni índices nuevos.
- Decisión: depende solo de `ia.Modelo`; sin llave la IA queda apagada y la ruta da 503 hasta el respaldo de nv-33. Proveedor sin cupo = 429 con `Retry-After`; lento, bloqueado o inválido tras el reintento = 503; sin candidatos = 422.
- Decisión: al modelo van las instrucciones fijas (`prompts/interpretar.txt`, embebido), el día y la hora y la frase anonimizada (el asistente también llama `ia.Anonimizar`, no solo el adaptador). Nada del perfil, ni ids ni ubicación. Alergias y dieta del perfil son filtro duro siempre; el ánimo se devuelve solo con `privacidad.estado_animo`.
- Decisión propuesta: estancias por giro (restaurante 90, cafetería 60, bar 90, entretenimiento 120, servicios 60, comercio 45); `presupuesto` del plan = por persona × personas; `pareja` = 2 personas.
- Riesgo: la ruta no tiene límite propio (los de IA viven en `ia.Guardia`, nv-28). No fusionar a `main` sin nv-33 o un límite equivalente.
- A evitar: el anonimizador también tapa cifras largas (un ObjectId en la frase sale como `[teléfono]`); en pruebas comparar contra `ia.Anonimizar(frase)`. `staticcheck` S1016 pide convertir structs con los mismos campos (`Parametros(in)`).

## Spec nv-32 — Itinerario con IA y verificación contra el catálogo (2026-11-11)
- Estado: implementada en la rama `nv-32` sobre `nv-31` (PR contra `nv-31`); falta la firma y el CI del PR. Local: build, vet, Unit y `golangci-lint` verdes.
- Corrección de drift: la spec no decía el flujo, los motivos, los campos de `ia_descartes` ni qué viaja al modelo; ahora sí. `Unit/Verificar 10` ya existe con nombre real (`verificar_test.go`).
- Decisión: segundo paso de IA (`GenerarItinerario`, `prompts/itinerario.txt`) con 2 a 4 paradas `{id, llega, minutos}`. `Validar` revisa solo la forma (se reintenta una vez); ids, horas y presupuesto los revisa `Verificar`, que reemplaza en lugar de reintentar para poder medir la alucinación.
- Decisión: `Armar` y `Verificar` comparten `armado` (cabe, agregar, completar). Motivos: `fuera_de_candidatos` (incluye negocios filtrados por alergia: nunca están en la lista), `repetido`, `cerrado`, `presupuesto`, `orden_horas` (antes de poder llegar o más de 60 min de espera). El reemplazo va al final del plan.
- Decisión: `ia_descartes` (`motivo`, `negocio_id`, `modelo`, `creado_en`, `expira_en`), TTL con `expira_en` y `ExpireAfterSeconds(0)` como el resto del proyecto (la prueba de índices lo exige). Sin id ni texto de la persona: fuera de ARCO. Si falla la escritura, el plan sale igual.
- Privacidad: al paso 2 van nombre, giro, precio y horario del día de los candidatos, inicio y presupuesto; en el turno de usuario solo compañía, ánimo (con consentimiento) y palabras clave. Nunca la frase, ubicación ni perfil.
- A evitar: heredocs con comillas y acentos en Bash fallan aunque el delimitador vaya entre comillas; escribir el script de Python en el scratchpad. Las pruebas de integración fijan `fecha` (ahora + 2 h) para poder escribir las horas de la IA con el reloj real.
## Spec nv-24 — Recomendaciones y «No me interesa» (2026-11-11)
- Estado (2026-11-11): implementada en la rama `nv-24` sobre `nv-23` (PR apilado; nv-23 aún sin fusionar). Local: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` en verde; Integration, Security y Database las corre el CI. Falta la firma.
- Corrección de drift: el plan decía «ver Diseño» sin archivos; el paquete es `internal/recomendaciones` (no `internal/inicio`). Contratos con 401/403/503 además de 200/422 y 204/404.
- Decisión: `cmd/api` valida los pesos al arrancar (`recomendaciones.NewService`): cierra el pendiente de nv-23. `lat` y `lng` son obligatorios; `hora` HH:MM de hoy en `America/Mexico_City`; la compañía suma términos a los gustos, no filtra.
- Decisión propuesta (privacidad): alergias solo con `datos_sensibles` (regla de nv-05) y solo como filtro duro; dietas siempre filtro duro; gustos y presupuesto guardados solo con `aprendizaje_personalizado`. El ánimo todavía no entra al motor.
- Decisión: `descartes_usuario` con índice único `ux_usuario_negocio`; POST idempotente (404 si el negocio no es público); DELETE de un descarte inexistente o ajeno = 404. Se excluyen los 1000 más recientes en `$geoNear.query`. Entra en ARCO (exportar, borrar historial y cuenta).
- A evitar: olvidar `scripts/routes/main.go` al agregar un módulo (`check_endpoints` no ve sus rutas); leer el cuerpo con `readAll` dentro de los argumentos de `require` y luego decodificarlo (ya se consumió).
- Pendiente: sin prueba Contract propia (el golden se genera con `CONTRACT_CAPTURE=1` y contenedores).

## Spec nv-22 — Búsqueda y autocompletar (2026-11-12)
- Estado (2026-11-12): implementada en la rama `nv-22` sobre `main`; local en verde (build, vet, Unit, lint, critic, `check_sdd`, `check_endpoints`); Integration, Security, Database y Contract las corre el CI. Falta la firma. Paquete `internal/busquedas`: `GET /lugares/autocompletar`, `GET /lugares/buscar` (auth opcional) y `GET/DELETE /busquedas/recientes`.
- Corrección del hallazgo: el índice de texto de MongoDB no tolera errores y Atlas Search no corre en Testcontainers. Primero `$text` en español; si no llena la página, se compara en Go contra nombre, etiquetas y giro de hasta 1000 aprobados (Damerau: 1 letra de 4 a 7, 2 de 8 o más; prefijos con error; todas las palabras) y se marca `aproximada: true`. Con mucho más catálogo: trigramas o Atlas Search.
- Decisión: `q` se reduce a letras y dígitos (`busquedas.Palabras`) antes de `$text`; el autocompletar escapa con `regexp.QuoteMeta`. Así ningún operador ni comodín llega a MongoDB.
- Decisión propuesta (privacidad): `busquedas_recientes` se guarda al buscar con sesión sin pedir `aprendizaje_personalizado` (historial visible y borrable); 10 por usuario, 90 días (TTL), en ARCO. Sin comandos nuevos de Redis.
- Lección (CI del PR 60): `$text` en español no encontró «pizzeria» en «Pizzería Nápoles» (la raíz se calcula con el acento). La comparación en Go lo encuentra, así que `aproximada` solo es `true` si alguna palabra necesitó un error, no por venir de Go.
- A evitar: registrar `busquedas` después de `negocios` (`/lugares/:id` atiende «buscar»); devolver o registrar el error de MongoDB (puede repetir lo escrito).

## Spec nv-25 — Clima e Inicio (2026-11-12)
- Estado: implementada desde `main`, PR contra `main`. Local: build, vet, Unit, `golangci-lint`, critic, `check_sdd` y `check_endpoints` en verde; Integration (`tests/integration/inicio_test.go`) en el CI. Falta la firma.
- Corrección de drift: el plan decía «ver Diseño» sin archivos; ahora nombra `internal/clima`, `internal/inicio` y lo que cambia en `internal/recomendador` y `internal/recomendaciones`. Contratos con 401/422/503 en Inicio y `ciudad_id` en clima.
- Decisión: caché del clima **en memoria por instancia** (30 min por celda de 0,01°, fallo recordado 1 min), no en Redis: el clima no depende del usuario y así no suma comandos de Upstash (`TestPresupuestoRedis_*` sin cambios). A Open-Meteo solo sale la coordenada redondeada.
- Decisión: factor clima con `Contexto.ClimaAdverso` (nil = neutro). Mal clima = lluvia, llovizna, nieve, tormenta, ≥ 0,2 mm, ≥ 32 °C o ≤ 8 °C; aire libre = servicio o etiqueta `terraza`, `jardin`, `patio`, `aire libre`. Solo Inicio pasa el clima; `GET /recomendaciones` sigue sin él.
- Decisión: Inicio con sesión opcional; sin sesión o con cuenta no activa, recomendaciones generales (sin gustos, alergias ni descartes). La franja sale del momento de las recomendaciones (`hora` o el reloj de `recomendaciones.Service`).
- A evitar: un handler no puede importar `bson` (test de arquitectura): la resolución de `ciudad_id` va en `internal/clima/ubicacion.go`. `gocyclo` > 10 con un `switch` de rangos WMO: usar tabla.

## NV-33 — Respaldo, cancelación y «otra idea» (2026-11-11)
- Estado: rama `nv-33` desde `origin/nv-32` con `origin/nv-28` fusionada (trae nv-27 y nv-28); PR contra `nv-32`, se reduce al fusionar #44 y #46. Build, vet, Unit, lint y las cuatro suites con contenedor en verde en local. Falta la medición con IA real (20 frases) y la firma.
- Decisión: toda falla de la IA (tiempo, 429, falla, inválida, bloqueada, tope, gasto o límites desconocidos, límite global o del usuario, IA apagada) responde el motor de reglas con `fuente: reglas` y aviso. Ya no hay 429 ni 503 por la IA. El respaldo no llama al modelo: no cuenta contra el tope ni los límites.
- Decisión: plazo de 7 s para las dos llamadas + 1 s de reserva = 8 s. Respaldo secuencial, no en paralelo como decía la spec: reutiliza la interpretación si el paso 1 respondió y no duplica la consulta al catálogo. `authtest.PlazoIA` = 2 s para las pruebas.
- Decisión: `cmd/api` y `authtest` arman `ia.Guardia` (Redis + `usos_ia`); el asistente usa `Guardia.GenerarValidado` (caché y límite del usuario) con `ia.ConUsuario`. Un plan son 2 generaciones: `IA_LIMITE_HORA` pasa de 5 a 10.
- Decisión: `POST /planes/generar/otra-idea` = cuerpo de generar + `excluir` (1 a 30 ids) sobre `recomendador.Contexto.Excluidos`.
- Límite: Fiber (fasthttp) no avisa cuando el cliente corta; la cancelación llega por el contexto de la petición (60 s o apagado) y el plazo de 7 s acota el gasto.
- Corrección de la pila: `ia.Decodificar` deja el destino en cero si falla (un id inyectado quedaba en la salida; fallaba `Security/IA` de nv-28). En `asistente_test.go` `require.Equal(..., readAll(t, resp))` consumía el cuerpo antes de decodificar (fallaba en nv-32): usar `exigirEstado`.
- A evitar: el CI solo corre en PRs a `main`; los PRs de la pila no prueban Integration. Se pueden correr en local con `docker run --network host -v //var/run/docker.sock:/var/run/docker.sock` (las suites usan `127.0.0.1` con puerto fijo). En PowerShell 5.1 las comillas dobles dentro de `sh -c` se pierden: escribir el script en el scratchpad y montarlo. `Set-Content -Encoding utf8` mete BOM: usar `UTF8Encoding $false`.

## NV-50 — Embeddings de negocios (2026-11-11)
- Estado: rama `claude/friendly-mahavira-0a9451` desde `main`, PR contra `main`. Build, vet, Unit, lint, critic, SDD y endpoints en verde; Integration (`embeddings_test.go`) en el CI. Falta la prueba en vivo con los 30 negocios y la firma.
- Corrección de drift: vectores en la colección `vectores_negocios` (`_id` = negocio), no en un campo de `negocios`: las listas y fichas leen el documento completo. El comando va en `scripts/recalcular-embeddings` (`make embeddings`, `TODOS=1`), como `scripts/indexes`. Los límites no son los de nv-28: el modelo de embeddings tiene su propia cuota en Gemini.
- Decisión: `ia.Vectorizador` (`Documentos`, `Consulta`, `Nombre`) con `ia.GeminiVectores` (`batchEmbedContents`, lotes de hasta 50, 768 dimensiones, renormaliza). `gemini-embedding-2` no acepta `task_type`: documento `title: … | text: …` y consulta `task: search result | query: …` con la frase anonimizada. `Gemini` y `GeminiVectores` comparten `postGemini` (llave en `x-goog-api-key`).
- Decisión: `embedding_version` = plantilla + modelo + huella del texto; el recálculo solo manda los que cambiaron y borra los de negocios no visibles. Si falla a la mitad, lo guardado queda y el siguiente sigue.
- Decisión: `IA_EMB_LIMITE_MIN` 80 (máx. 100) e `IA_EMB_LIMITE_DIA` 800 (máx. 1000), `rate:ia_emb_min/dia`, cada texto cuenta uno (`LimitadorRedis.Sumar` con `INCRBY`, mismos 3 comandos). AI Studio no publica la cuota gratuita de `gemini-embedding-2`: se tomó la de `gemini-embedding-001`; confirmarla en AI Studio.
- Decisión: la importación llama `Refrescar` con plazo propio de 30 s y sin la cancelación de la petición; si falla solo se registra. `IA_EMBEDDINGS_ID` sin valor por defecto: sin él no hay vectores.
- Operación pendiente: crear `/wherever/dev/IA_EMBEDDINGS_ID` (`gemini-embedding-2`) en SSM antes de usarlo en AWS.
- A evitar: asignar un `*Recalculador` nil a la interfaz `negocios.Embeddings` (queda no nil): `cmd/api` lo revisa antes. `ia.Normalizar` ya existía (texto): el de vectores es `ia.NormalizarVector`.

## NV-51 — Búsqueda semántica y evaluación (2026-11-11)
- Estado: rama `nv-51` desde `main` (ya trae nv-50, #53), PR contra `main`. Local: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` en verde. Integration (`semantica_test.go` y los puntajes nuevos de `recomendador_test.go`) en el CI. Falta la medición con IA real y la firma.
- Corrección de drift: el plan decía «ver Diseño» y el Diseño solo hablaba de la caché. La consulta no cuenta contra el tope de gasto de nv-27 (ese es del modelo de texto), sino contra `IA_EMB_LIMITE_MIN/DIA` de nv-50.
- Decisión: `internal/semantica`, producto punto en la API detrás de `semantica.Indice` (el MongoDB local no tiene `$vectorSearch`). La afinidad va de 0 a 1 entre el menos y el más parecido (mín–máx), porque los cosenos caen en una franja angosta. El vector de la frase se guarda 24 h en `cache:ia:emb_{huella}` (reusa `ia.CacheRedis`; la huella no lleva usuario ni frase).
- Decisión: `afinidad_semantica` pesa 0,20 y los seis pesos de nv-23 se multiplicaron por 0,8. Sin semántica el factor es 0,5 para todos y el orden queda igual. Los puntajes absolutos bajan: `0,8 × antes + 10`.
- Decisión: el respaldo de la búsqueda puntúa con los factores del motor sin sus filtros duros y sin ubicación, con las palabras de la frase como gustos. `recomendador.Ordenar` filtra los cerrados: de noche la lista quedaba vacía.
- Decisión: el asistente pide la afinidad con `WithSemantica` dentro del plazo de la IA. Por defecto usa un `sinSemantica` (no nil), así `generar` no suma ramas (gocyclo). `embeddings.Vectorizador` arma el vectorizador limitado para el recálculo y la búsqueda (mismos contadores).
- Ruta: `semantica.NewHandler` va antes que `negocios` en `cmd/api`, `authtest` y `scripts/routes`. Si va después, `/lugares/:id` atiende «semantica» con 404.
- Evaluación: `scripts/evaluar-semantica` con 30 negocios ficticios y 30 frases (el CSV del piloto aún no existe). Mide top-5 y top-1 de reglas, semántica y reglas + afinidad. Pendiente: el perfil `wherever-dev` no tiene `ssm:GetParameter` sobre la llave. Hay que correrlo con un perfil que sí lo tenga (comando en `docs/ml-evaluacion.md`).
- A evitar: heredocs de Bash con acentos y comillas fallan; usar Write o un script de Python en `$TEMP`. Docker Desktop está en `%LOCALAPPDATA%\Programs\DockerDesktop`.
## NV-34 — Nombre de usuario y privacidad de búsqueda (2026-11-11)
- Estado: implementada desde `main`; local build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` en verde. Las suites con contenedor las corre el CI del PR. Falta la firma.
- Drift corregido: el plan creaba `internal/amistades` y `internal/personas` (son de nv-35/36) y tocaba el purger y la matriz de límites (no hay colección nueva).
- Decisión: `nombre_usuario` solo minúsculas, números y guion bajo (3 a 20); las mayúsculas son 422, no se convierten, y así `ux_nombre_usuario` (único parcial) ya es único sin importar mayúsculas. Lista corta de reservados en la regla `username`.
- Decisión: `privacidad.buscable_por_usuario` es `*bool` con `omitempty`; ausente = encendido (`Privacy.SearchableByUsername`). Para buscar en Mongo (nv-35) usa `{$ne: false}`, nunca `true`.
- Contract: `nombre_usuario` y `buscable_por_usuario` entran en `yo_200`, `yo_patch_200` (el PATCH del contrato ahora manda `nombre_usuario`), `privacidad_200`, `cancelar_eliminacion_200` y `exportacion_descargar_200`.

## NV-35 — Buscar personas (2026-11-11)
- Estado: rama `nv-35` desde `main`, PR contra `main`. Local: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` en verde; Integration (`personas_test.go`) y Security (`personas_security_test.go`) las corre el CI.
- Drift corregido: el límite de 20 solicitudes por hora, ocultar por bloqueo entre personas y "no aceptar solicitud ajena" pasan a nv-36 (no existe `amistades` todavía). nv-36 debe filtrar `GET /personas/buscar` con las relaciones `bloqueada`.
- Decisión: `internal/personas` con consultas en `internal/usuarios/search.go`; `usuarios.HashPhone` es el único HMAC del teléfono (account lo usa también). `q` = teléfono si empieza con `+` o trae ≥10 dígitos (10 = +52); si no, prefijo de usuario (minúsculas, `@` opcional). Solo `activo`, nunca quien busca, sin correo ni teléfono en la respuesta.
- Decisión: `Limiter.WindowUser` cuenta por `sub` del token (`rate:personas_buscar:{usuario}`, 30/h); va después de `RequireAuth`. nv-36 lo reutiliza para las solicitudes.
- A evitar: escribir archivos con Python en Windows sin `newline=''` los deja en CRLF y gofmt los marca.

## NV-36 — Amistades (2026-11-11)
- Estado: rama desde `main`, PR contra `main`. Local: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` en verde; Integration (`amistades_test.go`), Security, Database (índices) y Contract (`amistades: []` en la exportación) las corre el CI.
- Decisión: un documento por par (`par` = ids ordenados, `ux_par`); la solicitud cruzada que pierde la carrera relee y acepta. En `bloqueada`, `de` es quien bloqueó. Rechazar borra el documento sin avisar.
- Decisión: quien fue bloqueado ve 404 en todo (como si no existiera); quien envió recibe 404 al intentar aceptar su propia solicitud. Orden de la lista por `actualizada_en` de la relación: no hay campo de actividad del usuario.
- Decisión: `personas.NewService(users, blocks, llave, log)` recibe `personas.Blocks` (lo cumple `amistades.Repository`); las consultas de `usuarios/search.go` reciben `exclude []bson.ObjectID` con `$nin`. El bloqueo oculta en ambos sentidos.
- A evitar: en `cmd/api/main.go` `buildModules` está al límite de gocyclo (10): los módulos nuevos se arman en una función aparte (`buildSocial`).

## NV-52 — Proyección de amistades y planes a Neo4j (2026-11-12)
- Estado: rama desde `main`, PR contra `main`. Local: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` en verde; Integration (`grafo_test.go`), Security, Database (`grafo_pendiente`) y Contract las corre el CI.
- Decisión: la cola `grafo_pendiente` guarda a quién recalcular (un documento por usuario), no eventos; el trabajador lee Mongo y deja `AMIGO_DE`/`FUE_A` iguales. Porqué: idempotente, sin problemas de orden ni eventos perdidos; recalcular a quien actuó basta porque `AMIGO_DE` es una por par (se consulta sin dirección).
- Decisión: el trabajador corre dentro de la API (`startGraph` en `cmd/api/main.go`), no en `cmd/worker`, porque no hay hosting de trabajadores. La cola reparte entre instancias con `lease` de 1 min.
- Decisión: `make reconstruir-grafo` va en `scripts/`, como `make siembra`. Tras fusionar, correr `make siembra` o `make reconstruir-grafo` contra Aura para crear la restricción `negocio_id`.
- Para nv-53: `(:Usuario {id})-[:AMIGO_DE]-(:Usuario)` sin dirección y `(:Usuario)-[:FUE_A]->(:Negocio {id})`, ids en hex. Los nodos de demostración de nv-11 (`Lugar`, `Categoria`, ids `demo-*`) siguen ahí.
- A evitar: `Touch` nunca cambia la respuesta (`_ =`); las operaciones de la cola no usan el plazo de Neo4j, o un reintento vencido no se reagenda.

## NV-53 — Sugerencias y señal social (2026-11-12)
- Estado: rama desde `main`, PR contra `main`. Local: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` en verde; Integration (`sugerencias_test.go`), Security (`sugerencias_security_test.go`, ahora con Neo4j) y Contract las corre el CI.
- Decisión: `internal/sugerencias` (service + handler) lee Neo4j; Mongo manda en relaciones (`ListByUser`: toda relación se excluye de sugerencias; solo `aceptada` cuenta como amigo en la señal social) y en `buscable_por_usuario` (`usuarios.FindSuggestableByIDs`). El grafo da hasta 100 candidatos y Mongo filtra hasta 20.
- Decisión: sin la caché de 10 min de la spec. Porqué: nv-18 es de la ola 4 y la caché mostraría hasta 10 min a alguien recién bloqueado; además añadiría una clave de Redis fuera de la constitución §6.
- Decisión: Neo4j caído o lento (3 s) responde 200 con `degradado: true` en las dos rutas. El módulo va antes que amistades: el grupo `/amistades` ya pide JWT.
- A evitar: `buildModules` sigue en el límite de gocyclo; lo social se arma en `buildSocial(socialDeps)` y devuelve sus módulos.

## Spec nv-19 — Aceptación de términos y aviso (2026-11-12)
- Estado (2026-11-12): implementada, pendiente de la firma del revisor. Local verde (build, vet, Unit, lint, critic, sdd, endpoints); Integration, Security, Database y Contract en el CI del PR.
- Decisión: se aplica el hallazgo de la revisión. `version_terminos`, `fecha_aceptacion` y `promociones_correo` ya vivían en `usuarios.privacidad` (nv-05); solo se agrega `privacidad.version_aviso` y el historial va aparte en `consentimientos` (solo agregar, `ix_usuario_fecha`). Repositorio y ARCO en `internal/usuarios/consentimientos.go`; service y handler en `internal/usuarios/account/consents.go`.
- Decisión: `POST /usuarios/yo/consentimientos` solo acepta las versiones vigentes de `config.VersionApp` (las mismas de `GET /configuracion`); otra da 422. `privacidad.consentimiento_vigente` sale en el perfil y en `PATCH /privacidad`, no en la exportación.
- Decisión: "Borrar mi historial" conserva los consentimientos (prueba del consentimiento); el borrado de la cuenta los elimina.
- Efecto: las cuentas previas y las nuevas nacen sin `version_aviso` y con `consentimiento_vigente` falso: la app debe pedir la aceptación en el primer inicio tras el despliegue. El registro y `PATCH /privacidad` siguen aceptando `version_terminos` sin dejar fila en el historial.
- Sin Redis: no cambia `TestPresupuestoRedis_*`. La dependencia con nv-18 no era real.
- A evitar: correr `gofmt -w` sobre todo `internal/` con Go 1.27.3 reformatea `internal/shared/apperr/apperr.go` (alineación de un mapa); limitarlo a los archivos tocados.

## NV-37 — Grupos e integrantes (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #69) con el CI completo. Local: build, vet, Unit, lint 0, critic, `check_sdd` y `check_endpoints` (83 rutas) en verde. Falta la firma.
- Corrección de drift: unirse por enlace es de nv-38, votaciones y su cierre de nv-39 y notificaciones de nv-40/41; la spec y el plan ya no los piden aquí.
- Decisión: un grupo por plan (`ux_plan`); el organizador va en `integrantes` (`organizador`/`confirmado`) y cuenta en los 12. `ocupados` = integrantes que no declinaron y solo cambia con un `$inc` en la misma operación que cambia `integrantes`, con `ocupados < 12` en el filtro. Probado con 20 invitaciones simultáneas al repositorio.
- Decisión: solo amigos `aceptada` con cuenta activa; un solo 422 para no amigo, inactivo o uno mismo (no revela cuál). Quien declina libera su lugar, sigue viendo el grupo y puede volver a confirmar si hay cupo; los demás integrantes no lo ven.
- Decisión: `planes.Service.WithMembers(grupos.Repository)`: `GET /planes/{id}` lo leen invitados y confirmados; ediciones, borrado y clonado pasan por `getOwned` (dueño). `planes` no importa `grupos`.
- Decisión: `grupos` va antes que `planes` en la lista de módulos (`cmd/api`, `authtest`, `scripts/routes`): atiende `POST /planes/{id}/invitaciones` sin pasar por el grupo `/planes`.
- Límite nuevo: 30 invitaciones por hora por usuario (`rate:grupos_invitacion:{usuario}`), +3 comandos de Redis por invitación (limitador).
- A evitar: probar la concurrencia del tope por HTTP con un solo organizador; el límite de 10 escrituras simultáneas da 429 antes.

## NV-38 — Enlace de invitación y vista pública (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #70). Local: build, vet, Unit, critic, `check_sdd` y `check_endpoints` (87 rutas). Falta la firma.
- Corrección de drift: el código iba en la ruta (`/planes/compartidos/{codigo}`, `/grupos/unirse/{codigo}`), pero `Errors` registra `ruta` en cada línea de acceso (y CloudFront también). Ahora va en el cuerpo (`POST {codigo}`) y en el fragmento del enlace (`{APP_LINK_BASE}/plan#codigo=…`), como los tokens de correo de nv-06. Se agregó `DELETE /planes/{id}/compartir` para revocar.
- Decisión: un código por grupo en `grupos.codigo_hash` (SHA-256, `ux_codigo_hash` único parcial) y `codigo_vence`; crear otro reemplaza al anterior. Compartir crea el grupo si falta.
- Decisión: unirse no pide amistad (el enlace es la invitación) pero sí cuenta activa y que no haya bloqueo con el organizador (404). Entra o vuelve confirmado con `ocupados < 12` en la misma operación. Vencido: vista 404, unirse 410.
- Decisión: `POST /planes/{id}/compartir` va en `carriesTokens` (sin compresión): responde el código.
- Límites nuevos: vista pública 30/min por IP y unirse 30/h por usuario; +3 comandos de Redis por petición (limitador).
- Para la app: leer `codigo` de `location.hash` y mandarlo por `POST`; no ponerlo en la URL. `APP_LINK_BASE` cambia si se recrea CloudFront.

## NV-39 — Votaciones (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #71). Local: build, vet, Unit, critic, `check_sdd` y `check_endpoints` (91 rutas). Falta la firma.
- Decisión (cierra el hallazgo de Redis): el vencimiento lo cierra un `Closer` por instancia cada minuto que solo consulta MongoDB (`ix_estado_cierra`). No hace falta `lock:` porque cerrar es un `UpdateOne` condicionado a `estado = abierta` y `votos_version`: 0 comandos de Redis en lugar del ~7 % estimado. Listar o votar una vencida también la cierra.
- Decisión: `votos` es un mapa `{usuario_hex: negocio_id}` con `votos_version` que sube en cada voto. No condicionar el cierre al mapa: Go codifica los mapas en orden aleatorio y la igualdad de documentos en MongoDB depende del orden.
- Decisión: la ganadora se aplica con `planes.Service.ReplaceBusiness` (lee la versión y reintenta una vez si otra edición gana). Si el plan o la parada no existen o la ganadora no abre a esa hora, `aplicada: false` con `motivo`; si falla la base, `aplicada` queda sin valor y el `Closer` lo reintenta.
- Decisión: `votaciones` va antes que `grupos` en la lista de módulos (`/grupos/:id/votaciones`).
- A evitar: votar quien declinó (403); decir quién votó qué en la respuesta.
- Lección: la prueba de dos instancias encontró que cerrar era único pero aplicar no: las dos veían «cerrada sin aplicar» y cambiaban el plan. `ClaimApply` reserva la aplicación (`aplicando_hasta`, 1 min) con un `UpdateOne` condicionado.

## NV-40 — Dispositivos y centro de notificaciones (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #72). Local: build, vet, Unit, critic, `check_sdd` y `check_endpoints` (98 rutas). Falta la firma.
- Corrección de drift: el token de FCM iba en la ruta (`/dispositivos/{fcm_token}`); ahora `PUT/DELETE /dispositivos` con `{token}` en el cuerpo, por el log de acceso.
- Decisión: `notificaciones.Notifier` (`Emit`) lo reciben amistades, grupos y votaciones con `WithNotifier` (por defecto `Noop`). `Emit` guarda y, si falla, solo registra el tipo: nunca cambia la respuesta de la acción.
- Decisión: `datos` solo lleva ids; la app arma el texto. TTL de 90 días (`expira_en`).
- Decisión: el token se guarda (nv-41 lo necesita) y se busca por SHA-256 (`ux_token_hash`). Si era de otra cuenta, pasa a la nueva. El sexto teléfono es 422.
- Para nv-41: el push sale del mismo `Emit` (envolverlo, no llamar a FCM desde los módulos); falta `RemoveDeviceByHash` para los tokens `UNREGISTERED`.
- A evitar: heredocs largos de Python con comillas y acentos en Bash (fallan); escribir el script en el scratchpad y correrlo con `python -I archivo.py "$(pwd -W)"`.

## NV-41 — Push con Firebase (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #73). Implementada y probada contra `internal/testutil/fcmtest` (servidor local con llave propia). Falta la prueba en vivo: el equipo crea el proyecto de Firebase y carga las credenciales (nunca por el chat). Falta la firma.
- Decisión: cliente propio de FCM HTTP v1 (`internal/platform/push`) que firma el JWT RS256 con `golang-jwt` y cambia el token en `token_uri`; sin librerías de Google. Token de acceso en memoria hasta 1 min antes de vencer (`Reset()` con mutex).
- Decisión: credenciales en `FCM_CREDENCIALES_B64` (JSON en base64, una línea) con `FCM_PROJECT_ID`; van juntas o ninguna, y sin ellas no hay push. Corrige el hallazgo de la revisión (`fcm-service-account` no era nombre de variable y el JSON tenía varias líneas). `FCM_URL` solo fuera de prod.
- Decisión: el push sale del mismo `Emit` que el centro y solo si el aviso se guardó. Cola de 500 y 4 trabajadores; 3 intentos solo en fallos temporales; `UNREGISTERED` borra el token.
- Decisión: los tipos de grupo siguen `preferencias.notificaciones.grupos`; los de amistad no tienen interruptor en nv-05 y siempre suenan fuera del horario silencioso (hora de México).
- Operación: PowerShell `[Convert]::ToBase64String([IO.File]::ReadAllBytes("llave.json"))`; en AWS, `/wherever/dev/FCM_PROJECT_ID` (String) y `/wherever/dev/FCM_CREDENCIALES_B64` (SecureString); la siguiente instalación de imagen los toma.

## NV-46 — Descarga de cambios (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #74). Local: build, vet, Unit, critic, `check_sdd` y `check_endpoints` (99 rutas). Falta la firma.
- Decisión: contador `sync_estado.seq` por usuario con `$inc` atómico; `planes.Service.WithSync` numera alta, edición y borrado (`planes.sync_seq`, `ix_dueno_sync`). `startVotes` también lo usa: la ganadora de una votación cambia el plan.
- Decisión: los ajustes no se numeran; viajan cuando cambia `usuarios.version` (todas las ediciones del perfil pasan por `apply`, que la sube). `account.SettingsOf` da la misma forma que `GET /usuarios/yo`.
- Decisión: cursor `desde` firmado (nv-17) con `seq:version:emitido_unix` (hora del servidor). Más de 30 días = 410 con `campos[{desde: requiere_completa}]`.
- Límite aceptado: dos ediciones del mismo usuario en el mismo milisegundo pueden confirmarse fuera de orden; quien sincroniza en medio puede saltarse una hasta la siguiente edición.
- Para nv-47: aplicar acciones con los mismos `planes.Service` (ya numeran) y `account` (ya sube la versión).

## NV-47 — Acciones sin conexión (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #75). Local: build, vet, Unit, lint 0, critic, `check_sdd`, `check_endpoints` (100 rutas) e Integration de sincronización en verde. Falta la firma.
- Decisión: cada acción se reclama insertando en `sync_acciones` (`ux_usuario_cliente`, TTL 7 días) antes de aplicarla; repetir responde `duplicada` con `resultado_original`. Se aplica con los mismos `planes.Service` y `account.Service` de la API.
- Decisión: si la base falla a la mitad, lo aplicado queda y la acción que falló se suelta (`Release`): 503 y reintentar es seguro.
- Corrección de drift: 101 acciones = 422 (no 413); conflicto de ajustes por `usuarios.version` (sus PATCH no llevan If-Match).

## NV-48 — Capa de cifrado de campos (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #76). Paquete `internal/platform/cifrado` y `DATA_KEYS` en la configuración; lo usa nv-49 (PR #77, abierto). Falta la firma.
- Decisión: `DATA_KEYS` = `id:base64,…` (32 bytes cada una); la primera cifra y todas descifran. Dato asociado de GCM = colección, campo e id del documento. Formato `enc:v1:<id>:<nonce>:<cifrado>` en base64url.
- Decisión: obligatoria en prod (no arranca); en dev y staging puede faltar y nv-49 guarda en claro con aviso. El servidor de AWS es staging: cargar `/wherever/dev/DATA_KEYS` (SecureString) para que cifre allá.
- Corrección de drift: el ánimo no se guarda (solo el consentimiento `estado_animo`); se cifran alergias y fecha de nacimiento.
- Medido: ~1,4 µs por cifrar y descifrar un valor.
- A evitar: varios heredocs `<<'EOF'` en un mismo comando de Bash con acentos y comillas; fallan con «unexpected EOF». Usar Write para los documentos.

## NV-49 — Cifrar datos sensibles (2026-11-12)
- Estado (2026-11-13): fusionada en `main` (PR #77). Falta la firma, cargar `DATA_KEYS` en `/wherever/dev/` y correr la migración en ese entorno.
- Decisión: la capa vive en `usuarios.Repository` (`WithCipher`): `Create` y `apply` cifran, `findOne` y `apply` descifran. `account`, `recomendaciones`, `asistente` y la exportación no cambian.
- Decisión: `User.BirthDate` (`bson:"-"`) queda en claro para el código y `BirthDateStored` (`any`) va a la base: texto cifrado o la fecha de antes. `mayor_de_edad: true` al registrar.
- Decisión: un valor que no abre = `ErrCipher` (503); nunca se devuelve el texto cifrado como dato. Un valor copiado de otra cuenta no abre (dato asociado con el id).
- Migración: `make migrar-cifrado` (cuenta) y `make migrar-cifrado APLICAR=1`; idempotente, también rota, y no sube `version`.
- A evitar: construir un `usuarios.Repository` de producción sin `WithCipher` (leería el texto cifrado como alergias y el filtro de nv-23 dejaría solo `["ninguno"]`); hoy son `cmd/api` (`users` y `startVotes`) y `authtest`.

## Estado de las olas (2026-11-13)
- Olas 5 (nv-37 a nv-41) y 7 (nv-46 a nv-49) completas en `main` (PRs #69 a #77). Las nueve siguen sin firma.
- Ola 6: nv-42, 43 y 44 en `main`; nv-45 en PR (2026-11-13). Antes: ola 6 (nv-42 → 43 y nv-44 → 45; nv-42 primero porque las otras tres dependen de ella; revisar antes el presupuesto de US$50 por Rekognition, S3 y CloudFront).
- Olas nuevas (2026-11-13, Osmar Reséndiz) para las specs que no entraban en las 7, ordenadas por dependencias:
  - Ola 8, sin bloqueos (ya tienen lo que necesitan en `main`): nv-54 (favoritos), nv-58 (La Vaca), nv-64 (errores de la app y código de amigo), nv-57 (chat de grupo). Corre en paralelo con la ola 6.
  - Ola 9, negocios aliados (hoja A5): escribir y ejecutar nv-55 (alta por pasos, INE, datos fiscales, CLABE, revisión del admin) → nv-56 (panel del negocio). Es la que más bloquea: de ella dependen nv-59, 60, 61 y 62. Escribir las specs puede ir en paralelo con las olas 6 y 8. **Specs escritas (2026-11-13, Borrador sin firma).** nv-55 en `main` (PR #88); nv-56 implementada (2026-11-13, PR contra `main`, E1–E9 aplicadas sin firma).
  - Ola 10, después de las olas 6 y 9: nv-59 → 60 (reservas y Stripe), nv-61 (cupones, necesita nv-56), nv-62 (check-in y reseñas, necesita nv-56 y la ola 6 completa) y nv-63 (postales, necesita nv-42, 43 y 45). **nv-59 a nv-62 en `main` (PRs #94, #96, #97 y #98); nv-63 implementada (2026-11-14, PR contra `main`, sin firma): con ella la ola 10 queda completa al fusionar.**
  - Si el tiempo no alcanza el 2 de diciembre, lo que quede es de la ola 10.
- WIP sin fusionar, salidos de una base vieja (nv-37): `origin/nv-54`, `origin/nv-64` y `claude/nv-58-vaca` (solo local; nv-58 ya se trajo a `main` en su PR). Traerles `main` antes de seguir.
- WIP sin fusionar, salidos de una base vieja (nv-37): `origin/nv-54` y `claude/nv-58-vaca` (solo local); `origin/nv-64` ya trae `main` (2026-11-13). Traerles `main` antes de seguir.
- Pendiente del operador antes de desplegar: `/wherever/dev/DATA_KEYS` (nv-48/49) y después `make migrar-cifrado APLICAR=1` en ese entorno; `/wherever/dev/FCM_PROJECT_ID` y `FCM_CREDENCIALES_B64` (nv-41, van juntas o ninguna). Ninguna es obligatoria en staging: sin ellas la API arranca, guarda en claro y no manda push. `deploy-env.sh` lee todo `/wherever/dev/`, así que basta con instalar la siguiente imagen.
- A evitar: fiarse del `main` local; el 2026-11-13 iba 21 commits atrás de `origin/main`. Hacer `git fetch` antes de revisar el estado.

## NV-42 — Evaluación de imágenes y texto (2026-11-13)
- Estado: rama `nv-42` desde `main`, PR contra `main`. Paquete `internal/moderacion` (`Moderador.Evaluar`, `Rekognition`, `TextoIA`, reglas) y doble `internal/testutil/rekognitiontest`. Local: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints`. Falta la firma y la prueba en vivo (`MODERACION_LIVE=1`), que espera el permiso del deployer.
- Decisión: `Evaluar` no devuelve error; cualquier falla (adaptador, reglas, contenido vacío, imagen > 5 MB, texto > 4000) deja `cuarentena` con `Falla`. Si otra parte rechaza, gana el rechazo.
- Decisión: sin Comprehend. Los datos personales salen de los patrones de `ia.Anonimizar` (puntaje 60, cuarentena); una palabra bloqueada rechaza sin gastar llamada al modelo.
- Decisión: AWS SDK v2 para Rekognition (firma, IMDSv2, un reintento) en lugar de un cliente propio. Solo cuentan desnudez, violencia, drogas y odio; alcohol y traje de baño no, por bares y balnearios. Se sube cada etiqueta a su raíz por `ParentName`.
- Decisión: sin cableado ni variables nuevas; lo arma nv-45 con la `ia.Guardia` para el texto. Umbrales fijos (`Fijas`) hasta que nv-43 los lea de `moderacion_reglas`. Pruebas en Unit: el paquete no usa bases.
- Costo: US$0.001 por imagen; con unas 300 fotos al mes, US$0.30 sobre unos US$41 de infraestructura. nv-45 modera una vez por original y pone límite de subidas.
- Operación (antes de nv-45 en AWS, no bloquea este PR): un administrador sube versiones nuevas de `wherever-dev-boundary` y `wherever-dev-deployer-policy` (el deployer no puede cambiar el boundary) y luego `terraform apply`. Recomendado: exclusión de servicios de IA de AWS Organizations.
- A evitar: bajar el umbral de cuarentena por debajo de 40 sin bajar `confianzaMinima` (Rekognition no devuelve etiquetas menores). Publicar contenido de usuarios con moderación sin antes agregarla al aviso y subir `AVISO_VERSION` (nv-45).

## NV-43 — Cola de revisión y reglas de moderación (2026-11-13)
- Estado: rama `nv-43` desde `origin/nv-42` (PR #79), PR contra `main`; si nv-42 se fusiona antes, el diff se reduce solo. Colecciones `moderacion_cola` y `moderacion_reglas`, seis rutas `/api/v1/admin/moderacion…` con la política `admin`, `Service.Encolar` y `Destino` para nv-45. Local: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` (los dos últimos en Docker). Integration y Security en el CI. Falta la firma.
- Decisión: un solo documento de reglas (`_id: "vigentes"`): GET da las por defecto con `version: 0` si no hay, POST crea (409 si ya hay) y PATCH ajusta con `If-Match`. `Service` cumple `FuenteReglas` y se lee en cada evaluación: un ajuste vale en la siguiente sin reiniciar y sin caché que se desincronice entre las dos instancias.
- Decisión: `Reglas.Validar` exige cuarentena ≥ 40 (`CuarentenaMinima = confianzaMinima`): abajo de eso Rekognition no devuelve etiquetas y el umbral sería engañoso.
- Decisión: decidir es un `findOneAndUpdate` condicionado a `pendiente` y la versión, así la segunda decisión es 409. Solo entra cuarentena; un recurso no entra dos veces mientras espera (índice único parcial). La imagen va por llave de S3, nunca en bytes.
- Decisión: el módulo HTTP se arma en `cmd/api` sin variables nuevas; el `Moderador` y los destinos los arma nv-45. Si el destino falla, la decisión queda y el recurso sigue sin publicarse. ARCO borra y exporta lo del autor; el id del administrador en la decisión se conserva.
- Operador: nada antes de fusionar. Sin variables ni Terraform; los índices los crea `actualizar.sh` con `/indexes` al instalar la imagen.
- A evitar: olvidar el contrato de la exportación ARCO (`tests/contract/testdata/usuarios/exportacion_descargar_200.json`) al registrar un Exporter nuevo. Editar con Python en Windows sin modo binario: deja CRLF y `gofmt -l` en Docker marca el archivo completo. Correr `critic` fuera de Docker: B4 falla porque Control de aplicaciones bloquea `go run`.

## NV-64 — Errores de la app y código de amigo (2026-11-13)
- Estado: rama `nv-64` desde el WIP `232c253` (base nv-37) con `origin/main` fusionado; PR contra `main`. Local en `golang:1.27.3`: build, vet, Unit, lint, critic, `check_sdd` y `check_endpoints` en verde. Integration (`errores_test.go`, `personas_codigo_test.go`, `TestPresupuestoRedis_VentanasPorUsuarioNV64`), Security (`errores_security_test.go`), Database (índices y TTL de `errores_app`) y Contract (`errores/`, `personas/codigo_*`, capturas escritas a mano) las corre el CI.
- Decisión: `errores_app` sin `usuario_id` (nada que purgar ni exportar en ARCO); el mensaje se filtra antes de guardar (`errores.Scrub`: JWT, luego `logger.RedactText`, luego 7 o más dígitos) y la huella se calcula sobre el texto filtrado. Porqué: dos reportes con datos personales distintos caen en el mismo grupo y nada personal llega a la base.
- Decisión: `GET /admin/errores` usa la política `admin` (200/min por IP) como moderación e importación; el reporte y la búsqueda por código usan ventanas por usuario de 30/h (`errores_reporte`, `personas_codigo`).
- Decisión: `personas.Blocks.Relation` (cumple `amistades.Repository`) da la relación en una consulta; un bloqueo en cualquier sentido, cuenta no activa y el propio código dan el mismo 404.
- Logs: no se agregan campos; los filtros de CloudWatch (`level`, `estado`, `duracion_ms`, `dependencia`, `evento`) no cambian. Sin variables nuevas.
- A evitar: el `TestPresupuestoRedis` de una política nueva se mide relativo a una ruta igual (no con un número fijo) cuando no se pueden correr contenedores en local.

## NV-57 — Chat de grupo (2026-11-13)
- Estado: rama `nv-57` desde `origin/main`, PR contra `main`. `internal/chat` (4 rutas REST, `PublicarSistema`, ARCO), `grupos.ultimo_mensaje`, aviso `mensaje_grupo`. Local: build, vet, Unit, lint, `check_sdd` y `check_endpoints` (110 rutas). `critic` no corrió en local (límite de uso): lo corre el CI. Falta la firma.
- Decisión: canal en vivo diferido (sin WebSocket ni pub/sub de Redis): sin decisión del revisor, con dos instancias pide change streams o pub/sub medido. La app se pone al día con `despues_de` al abrir el chat, al recibir el push y al deslizar; nada de consultas periódicas (cada una cuesta 4 comandos de Redis).
- Decisión: el límite de 30 mensajes por minuto se cuenta en MongoDB (`ix_autor`), no en Redis: enviar cuesta 7 comandos y leer 4 (`TestPresupuestoRedis_Chat`).
- Decisión: sin moderación previa del texto (costo y latencia del modelo en cada mensaje); reportar mensajes queda fuera.
- Decisión: push genérico, uno por grupo y persona cada 5 min con candado en `mensajes_avisos` (TTL); sigue el interruptor «grupos». `ultimo_mensaje` solo lo ven los confirmados.
- Decisión: historial hacia atrás con cursor firmado (`cursor`) en vez del `antes_de` crudo; el bloqueo no saca a nadie del grupo. ARCO: el Purger del chat va antes que el de grupos y borra el chat de los grupos que organizaba.
- Variables: ninguna. Índices nuevos en `mensajes` y `mensajes_avisos` (los crea `/indexes` al instalar).

## NV-54 — Favoritos de negocios y planes (2026-11-13)
- Estado: rama `nv-54` (WIP de base nv-37 + `origin/main`), PR contra `main`. Paquete `internal/favoritos`, colección `favoritos`, cinco rutas `/api/v1/favoritos…` solo para `consumidor` con `RequireActive`. Local: build, vet, Unit, lint 0, critic, `check_sdd` y `check_endpoints` (111 rutas, en Docker). Integration, Security, Database y Contract en el CI. Falta la firma.
- Corrección de drift: `FindCards` ya existía en `negocios` (nv-38, tarjetas visibles); la de favoritos es `FindFavoriteCards` (sin filtrar estado, para limpiar borrados). Con grupos (nv-37) sigue marcando un plan solo su dueño; favoritos de planes de grupo quedan fuera. Sin paquete `favoritostest`: se arma en `authtest`.
- Decisión: PUT responde 200 siempre (idempotente, sin `If-Match`); plan ajeno, negocio no aprobado e id inexistente dan el mismo 404. Tope 500 por tipo contado antes del `upsert` (dos marcas simultáneas pueden dejar 501).
- Decisión: al listar, un negocio pausado se oculta sin borrar el favorito; uno con `eliminado_en` o un plan borrado se limpia ahí mismo. El resumen de negocios se refresca en cada lectura; el nombre del plan es el del momento de marcar.
- ARCO: `Purger` borra con la cuenta y no con «borrar historial»; la exportación lleva `favoritos` (contrato actualizado).
- Operador: nada. Sin variables ni Terraform ni comandos de Redis; los índices los crea `actualizar.sh` con `/indexes`.
- A evitar: al fusionar `main` en un WIP viejo, buscar métodos con el mismo nombre en el receptor (`FindCards`): el conflicto no sale en git sino al compilar.

## NV-44 — Bucket de imágenes y CloudFront (2026-11-13)
- Estado: rama `claude/nv-44-0bfc9a` desde `origin/main`, PR contra `main`. `infra/aws-dev/imagenes.tf` (bucket privado, OAC, caché de un año, segunda distribución), política en línea `imagenes` en el rol, `ImagenesDelProyecto` en el boundary y política nueva `wherever-dev-deployer-imagenes`. Local: `fmt`, `validate`, Trivy en 0, critic, `check_sdd`, `check_endpoints`. Sin Go. Falta la firma y que el operador aplique.
- Decisión: `force_destroy` en el bucket. Porqué: `destruir.sh` fallaba con un bucket con objetos; las imágenes del entorno de desarrollo no se respaldan.
- Decisión: CloudFront solo lee `i/*` (política del bucket con `AWS:SourceArn`); `cuarentena/` se vence a 1 día. Sin `s3:ListBucket` en el rol: una clave inexistente da 403.
- Decisión: SSE-S3 y no KMS, sin versiones ni registros de acceso (costo; excepciones de Trivy con motivo). Política de caché propia con TTL mínimo de un año: los nombres son inmutables.
- Decisión: los permisos de CloudFront y S3 del deployer van en `iam/wherever-dev-deployer-imagenes.json`, porque la del deployer ya no admite más (6144). Drift: los permisos de balanceador y CloudFront que crearon nv-12 no están en el repo; esta política solo agrega lo de imágenes.
- Costo: CloudFront en capa gratuita; S3 unos US$0.05 al mes. Total estimado unos US$41.35 de US$50 (infraestructura US$41 + Rekognition US$0.30).
- Operación, en orden (antes de nv-45 en AWS, no bloquea este PR): 1) administrador: versión nueva de `wherever-dev-boundary` (JSON del repo) y política nueva `wherever-dev-deployer-imagenes` adjunta a `wherever-deployer`; esperar a que IAM propague. 2) `crear.sh --solo-plan`: solo recursos nuevos, sin reemplazar instancias. 3) `crear.sh`. 4) `verificar.sh` (salida `verificar`, ya con `--imagenes`). 5) Al fusionar nv-45: `/wherever/dev/IMAGENES_BUCKET` e `IMAGENES_URL` (salidas de Terraform) e `instalar-actualizador.sh` en las dos instancias.
- A evitar: guardar algo que no se pueda perder en el bucket de desarrollo (`destruir.sh` lo vacía). Publicar en otra ruta que no sea `i/`: CloudFront no la sirve.

## NV-45 — Subida, validación y publicación de imágenes (2026-11-13)
- Estado: rama `nv-45-imagenes` (retoma `origin/nv-45` con `main` fusionado), PR contra `main`. Paquete `internal/imagenes`, doble `internal/testutil/imagenestest`, tres rutas `/api/v1/imagenes…`. Local: build, vet, Unit, lint, critic, `check_sdd`, `check_endpoints`. Integration, Security, Database y Contract en el CI. Falta la firma y la prueba en vivo.
- Decisión: formulario POST firmado (no PUT) porque solo la política de POST fija `content-length-range`; clave, tipo y 1..5 MB exactos, 5 minutos.
- Decisión: 6000 px por lado y 64 MB decodificada (la spec decía 4000), revisados con la cabecera antes de decodificar; una decodificación a la vez por instancia. Se modera una vez por original; solo una falla del proveedor permite volver a moderar.
- Decisión: los umbrales salen de `moderacion_reglas` (el `moderacion.Service` es la `FuenteReglas`); lo dudoso entra a la cola de nv-43 después de guardar el estado y `imagenes.Destino` aplica la decisión (aprobada se recodifica y publica, rechazada se borra). Una falla del proveedor no se encola: la persona vuelve a confirmar.
- Decisión: 20 por hora y 50 por día: el tope diario acota Rekognition a US$1.50 al mes por persona en el peor caso. `hop_limit` de IMDSv2 a 2 para que el contenedor tome el rol.
- Decisión: aviso de privacidad con S3, CloudFront y Rekognition como encargados, sin subir `AVISO_VERSION` (indicación del revisor). Subirla cuando se publique a usuarios reales.
- Operación, en orden (antes de desplegar nv-45): 1) administrador: versión nueva de `wherever-dev-boundary` y política `wherever-dev-deployer-imagenes` adjunta a `wherever-deployer` (nv-42/44); esperar a IAM. 2) `crear.sh --solo-plan` y `crear.sh` (nv-44, incluye `hop_limit` 2) y `verificar.sh --imagenes`. 3) `/wherever/dev/IMAGENES_BUCKET` e `IMAGENES_URL` (salidas de Terraform; `IMAGENES_REGION` opcional). 4) `instalar-actualizador.sh` en las dos instancias.
- A evitar: que el administrador tarde más de un día en decidir: el original vence en `cuarentena/` y la foto queda en revisión sin publicarse. Si `APP_ENV=prod`, la API no arranca sin `IMAGENES_*`: crear las variables antes de instalar la imagen. Las imágenes de negocios esperan a nv-55/56.

## Specs nv-55 y nv-56 — Negocios aliados (2026-11-13)
- Estado: specs en Borrador (sin código) desde la hoja A5 del Excel v3, leída con `openpyxl` en solo lectura. `SDD-OK` y `check_endpoints` OK.
- Decisión propuesta: el expediente (INE, comprobante, fiscales, CLABE) va en `negocios_documentos`, no en `negocios`, cifrado con `DATA_KEYS`; los archivos pasan por la API y van cifrados a `privado/` del bucket de nv-44, fuera de CloudFront. Cada lectura del admin exige `motivo` y queda en `accesos_expediente` (fail-closed).
- Decisión propuesta: el panel junta reservas (nv-59), cupones (nv-61, P-49) y reseñas (nv-62, P-50) por interfaces `PanelFuente`; la pausa avisa por `negocios.Observador`. `reservas_config` lleva `confirmacion` y `permite_cambios` que pidió nv-59.
- Choque abierto con nv-60: nv-60 reclama `PUT /cuenta-deposito`; nv-55 propone guardarla cifrada y que nv-60 la mande a Stripe y la borre (D3/D11).
- A evitar: correr Python con `-I` en esta máquina: desactiva el `site` del usuario y `openpyxl` no carga; usar `-E -P` y `sys.stdout.reconfigure(encoding="utf-8")` (con `-E` se ignora `PYTHONIOENCODING`). Poner filas de rutas sin código en la tabla viva rompe `check_endpoints`: van como viñetas en «Diferidos».

## nv-55 — Alta de negocio por pasos y revisión del administrador (2026-11-13)
- Estado: implementada en `internal/negocios/alta` y `internal/negocios/expediente` (15 rutas en la tabla viva). Local: build, vet, Unit y `golangci-lint` v2.15.0 en 0; `check_endpoints` OK en Docker; Integration, Security, Database y Contract los corre el CI del PR. D1–D11 aplicadas como se proponían, sin firma.
- Decisión: el expediente vive en `negocios_documentos`, cifrado con la capa de nv-48 (archivo atado a colección, tipo y negocio); `negocios` solo guarda banderas y la CLABE enmascarada. Porqué: `/lugares`, la caché y la exportación de favoritos leen `negocios`.
- Decisión: sin `DATA_KEYS` el expediente responde 503 (a diferencia de nv-49, nunca en claro). La lectura del administrador escribe `accesos_expediente` antes de descifrar; si falla, 503.
- Decisión: `expediente.Almacen` es el subconjunto `Leer/Guardar/Borrar` del almacén S3 de nv-45 y las fotos van por `alta.Imagenes` (imagen publicada de la persona). Porqué: nv-45 no estaba en `main`; así el adaptador de S3 sirve sin cambios.
- Decisión: el consentimiento es un campo `datos_negocio` en `POST /usuarios/yo/consentimientos` (la colección no tiene `tipo`); mandar `false` borra el expediente antes de guardar el retiro (oposición).
- Decisión: la baja por ARCO solo toca negocios con `origen: alta`. Porqué: la semilla tiene al administrador como dueño provisional.
- Decisión: la retención corre como `privacidad.Tarea` dentro del trabajo nocturno, con su candado.
- Pendiente: conectar el S3 de nv-45 a `expediente.NewService` (hoy nil: documentos dan 503). `alta.Imagenes` ya está conectada en nv-56 (`fotosPublicadas` en `cmd/api/alta.go`). El aviso con estos datos y `AVISO_VERSION` nueva antes de desplegar. Avisar a nv-60 de D3 (la CLABE cifrada es la única copia hasta Stripe).
- A evitar: un `bson.D` con `ubicacion` vacía en `negocios` rompe el índice 2dsphere: el borrador se inserta sin ese campo. En Go 1.26 no se puede poner `Subject` en el literal de `middleware.Claims` (campo promovido): usar `authtest.ClaimsDe`. En Windows, Python en modo texto escribe CRLF: abrir con `newline=""`. En Windows la política de aplicaciones bloquea el binario de `go run ./scripts/routes`: correr `check_endpoints` en Docker con un `GIT_DIR` temporal.

## nv-56 — Panel del negocio (2026-11-13)
- Estado: implementada en `internal/negocios/panel` (panel, perfil, pausa, «Horas y cupo», QR, baja, Sello, exportación y tarea nocturna) y `internal/negocios/menu` (colección `menu_items`, `ix_menu`, `ix_menu_texto`); modelo e interfaces en `internal/negocios/panel.go`. 11 rutas en la tabla viva. Local: build, vet, Unit, `golangci-lint` v2.15.0, critic, `check_sdd` y `check_endpoints` (Docker). Integration, Security, Database y Contract en el CI; las capturas de contrato (`panel_200`, `reservas_config_200`, `menu_200`) se escribieron a mano: si el CI difiere, regenerar con `CONTRACT_CAPTURE=1`.
- Decisión: E3 sin PNG: `GET /negocios/{id}/qr` da `{contenido}` y la app dibuja. Porqué: evita la excepción de stack y una dependencia nueva.
- Decisión: reservas, cupones y reseñas entran por `negocios.PanelFuente` (cada una con 1 s; caída o sin registrar = null); la pausa y la baja avisan por `negocios.Observadores` (la variable `observadores` de `cmd/api/alta.go`); la baja pregunta a `negocios.ReservasFuturas`. nv-59, nv-61 y nv-62 se registran ahí sin tocar el panel. Un aviso que falla queda en `avisos_pendientes` y lo reintenta la tarea `negocios_pausas`, que también reanuda las pausas vencidas.
- Decisión: los rechazos de moderación del Sello los da la fuente de reseñas (nv-62), no `moderacion_cola`: la cola no guarda el negocio.
- Decisión: `cambios_pendientes` reutiliza la cola y la decisión de nv-55 (`?estado=cambios_pendientes` y `PATCH …/revision`); aprobar aplica nombre (con `nombre_normalizado`), dirección y ubicación; descartar exige motivo. `revision.revisado_en` no cambia: cuenta los días del Sello.
- Decisión: `imagenes.Service.Publicada` alimenta la galería del alta y las fotos del menú; la baja borra con `imagenes.Service.Eliminar` las de la galería y el menú. La baja cancela el expediente de ese negocio (`expediente.CancelarNegocio`).
- Operador: nada. Sin variables ni Terraform; `ix_menu` e `ix_menu_texto` los crea `/indexes` al instalar la imagen (sin ellos `/ready` da 503).
- A evitar: escribir una ruta entre comillas invertidas en el texto de una fila de `docs/endpoints.md` (`` `/lugares` ``): `check_endpoints` la cuenta como ruta. Olvidar `scripts/routes/main.go` al agregar un módulo HTTP: `check_endpoints` no ve sus rutas.

## NV-58 — La Vaca (2026-11-13)
- Estado: rama `claude/heuristic-diffie-a733bc` (WIP `ef2d91e` + `origin/main`), PR contra `main`. Paquete `internal/vaca` (corte puro, repositorio, service, handler, Privacy), colecciones `gastos` y `deudas_vaca`, siete rutas. Local: build, vet, Unit (en Docker), lint, critic, `check_sdd`, `check_endpoints`. Integration, Security, Database y Contract en el CI. Falta la firma.
- Decisión: el corte se recalcula entero en cada escritura dentro de `lock:vaca:{grupo}` (SET NX + EVALSHA, 2 comandos); las deudas `pendiente` se reemplazan con `version_corte + 1` y las `pagada` cuentan como transferencias hechas. Porqué: un solo juego vigente aunque lleguen altas a la vez, sin contador en Mongo.
- Decisión: residuo de la división igual a quien pagó si participa; si no, al primero por id. Empates por id: el corte es determinista y todos ven el mismo.
- Decisión: borrar la cuenta conserva gastos y deudas (son del grupo); el nombre sale «Cuenta eliminada» porque se resuelve en cada respuesta. Exporta `gastos` y `deudas_vaca` sin ids de los demás.
- Operador: nada. Sin variables ni Terraform; los índices los crea `/indexes` al instalar la imagen.
- A evitar: escribir `?query` dentro de la ruta en `docs/endpoints.md` (`check_endpoints` la toma como parte del path). Correr Unit fuera de Docker: Control de aplicaciones bloquea los `.test.exe`.

## nv-59 — Reservas y disponibilidad (2026-11-13)
- Estado: paquete `internal/reservas` (disponibilidad y reembolso puros, código, candado e idempotencia en `redis.go`, service, handler, barrido, panel, ARCO), colecciones `reservas` y `bloqueos_horario`, 12 rutas y política `reservas` (10/h por usuario). Local: build, vet, Unit, `golangci-lint` v2.15.0, critic, `check_sdd`, `check_endpoints`; además, en Docker con el socket, Integration y Security de reservas, Database y Contract completas en verde. El resto de las suites en el CI.
- Decisión: el anticipo va detrás de `reservas.Anticipos` (`Habilitado`) y el reembolso de `reservas.Refunder`; nv-60 los conecta con `WithAnticipos`/`WithRefunder` y confirma el pago con `Service.ConfirmarPago(id, pago_id)`. Porqué: nv-59 no depende de Stripe y sin puerto el anticipo > 0 da 422 `anticipo_no_disponible`.
- Decisión: idempotencia con `SET NX` (y `GET` solo al repetir) en vez de `SET NX GET`. Porqué: Redis 6 y Upstash no aceptan NX con GET. El candado `lock:reserva:{negocio}:{hora unix}` solo cuenta e inserta; el apartado de 10 min vive en Mongo.
- Decisión: la agenda resuelve nombres al responder y filtra `q` en memoria (tope 500 por día). Porqué: no se copia el nombre a la reserva y la cuenta borrada sale «Cuenta eliminada» sin reescribir.
- Decisión: `observadores` dejó de ser variable global de `cmd/api/alta.go`; ahora sale de `buildReservas` (`cmd/api/reservas.go`) y se pasa a `buildAlta` y `buildPanel`. Porqué: el slice se copiaba al armar y lo que se agregara después no llegaba. nv-61 agrega su observador ahí.
- Operador: nada. Sin variables; `ux_codigo`, `ix_mis_reservas`, `ix_agenda_negocio`, `ix_bloqueos`, `ix_recordatorios` e `ix_bloqueo_negocio` los crea `/indexes` al instalar la imagen.
- A evitar: INFO commandstats cuenta los comandos de dentro de un script (`EVALSHA` + su `GET` y `DEL` = 3); Upstash cobra el `EVALSHA` como 1. Una `|` dentro de una celda de `docs/endpoints.md` parte la tabla: escribir "o". Las suites con contenedor sí corren en Windows con `docker run --network host -v /var/run/docker.sock:/var/run/docker.sock -e TESTCONTAINERS_RYUK_DISABLED=true` (útil para no esperar al CI).

## /ready: verificador de índices más rápido (2026-11-13)
- Hallazgo: con más de 20 colecciones, `IndexVerifier` listaba los índices una por una y desde una red lenta (Wi-Fi de la universidad) pasaba el segundo de `/ready`: 503 por tiempo aunque no faltara nada.
- Decisión: lista las colecciones en paralelo (hasta 8) y recuerda un resultado correcto 5 minutos (`Reset()` con mutex); un error nunca se recuerda. Un índice borrado a mano se nota hasta 5 minutos después (o tras `Reset`).
- Medido en local contra Atlas: la primera llamada tras arrancar ~1,2 s (abre las conexiones TLS); las siguientes 0,3–0,7 s y luego 0,28 s.
- Operación: `scripts/indexes` hay que volver a correrlo contra Atlas cada vez que `main` trae colecciones nuevas; el 2026-11-13 faltaban los de `reservas` y `bloqueos_horario` (nv-59).
- Entorno local de esta máquina: MongoDB en Atlas (agregar la IP pública a Network Access, cambia según la red) y Redis y Neo4j en Docker (`docker compose -f deployments/docker-compose.yml up -d --wait redis neo4j`).

## NV-60 — Pagos con Stripe (2026-11-14)
- Estado: paquete `internal/pagos` (modelo, `StripeAPI` con `stripe-go` v86.4.2, repositorio, service, webhook, corte semanal, handler, ARCO), colecciones `pagos` y `liquidaciones`, 7 rutas nuevas y política `pagos` (10/h por usuario). Doble `internal/testutil/stripetest` y armado `pagostest`. Local: build, vet, Unit, `golangci-lint`, critic, `check_sdd` y `check_endpoints` (Docker); además, en Docker con el socket, Integration y Security de pagos y reservas, Database y Contract completas en verde. El resto en el CI. Spec en Borrador con evidencia, sin firma.
- Decisiones del revisor (Osmar Reséndiz, 2026-11-14): enmienda §3 de la constitución 1.8.0 (Stripe con `stripe-go`) aprobada y aplicada en `.specify/memory/constitution.md` (el espejo solo enlaza); Connect Express con transferencia semanal (confirmar con Stripe México en la cuenta real queda del operador); `comision_pct` inicial 10 %, por negocio; cobros, cuenta de depósito, saldo y liquidaciones en nv-60; pago tardío sin cupo = reembolso completo; comisión proporcional al reembolso; TTL de 5 años.
- Decisión: `PUT /negocios/{id}/cuenta-deposito` sigue siendo de nv-55; nv-60 entra por `alta.Deposito` (registra la CLABE si ya hay cuenta de Connect; si no, al conectar la lee del expediente). Porqué: no duplicar la ruta ni la validación de la CLABE.
- Decisión: sin `reverse_transfer`. Porqué: con cargos y transferencias separados no aplica, y solo se cancelan reservas futuras, antes del corte. El reembolso se anota al pedirlo; `charge.refunded` lo concilia.
- Decisión: el `client_secret` no se guarda (se lee de Stripe al reutilizar); un pago rechazado se reintenta con el mismo PaymentIntent. El pago tardío lo decide `reservas.ConfirmarPago` con el candado del horario (`ErrCupoPerdido`).
- Decisión: el corte semanal es una `privacidad.Tarea` (solo lunes, dentro del candado del trabajo nocturno): 0 comandos propios de Redis. Upstash: 2 por cobro y 1 por evento del webhook.
- Decisión: el webhook verifica la firma con `webhook.ValidatePayloadWithTolerance` y lee su propio JSON mínimo (no `ConstructEvent`). Porqué: no depender de que la versión de la API del endpoint coincida con la de `stripe-go`.
- Operador antes de probar en vivo: cuenta de Stripe en modo de prueba con Connect habilitado (y preguntar a Stripe México por Express + transferencias en la cuenta real); `/wherever/dev/STRIPE_SECRET_KEY` (`sk_test_…`) y `/wherever/dev/STRIPE_WEBHOOK_SECRET` (`whsec_…`) como SecureString; endpoint del webhook en el panel de Stripe con `https://<dominio de CloudFront>/api/v1/webhooks/stripe` y los eventos `payment_intent.succeeded`, `payment_intent.processing`, `payment_intent.payment_failed`, `charge.refunded` y `account.updated` (eventos de cuentas conectadas incluidos); `APP_LINK_BASE` para el regreso del registro; subir `AVISO_VERSION` al publicar el texto de pagos del aviso; `instalar-actualizador.sh` en las dos instancias y `/indexes` (sin `ux_payment_intent`, `ttl_conservar_hasta`, `ux_liquidacion` y demás, `/ready` da 503). Ninguna variable es obligatoria: sin llaves, las rutas de pago dan 503.
- Pendiente: reintentar un reembolso que falló al cancelar (hoy queda en el log `reserva_reembolso_fallo`); borrar la copia cifrada de la CLABE del expediente tras registrarla (decisión de nv-55); en Express, Stripe puede no aceptar `external_accounts` por API: si falla en vivo, la cuenta bancaria se captura en el registro de Stripe.
- A evitar: `gocyclo` > 10 en los services: dividir antes de correr el lint. `reverse_transfer` en reembolsos de cargos separados. Probar con la API real en el CI. `webhook.ConstructEvent` sin `IgnoreAPIVersionMismatch` cuando el endpoint tiene otra versión de API.

## NV-61 — Cupones, cartera y canje con código de un solo uso (2026-11-14)
- Estado: paquete `internal/cupones` (reglas puras, repositorio, service, editar, cartera, validar, estadísticas e IA, trabajo y observador, ARCO, handler), colecciones `cupones`, `cupones_usuario` y `cupones_metricas`, 13 rutas y 4 políticas (`cupones_crear` 20/día, `cupones_guardar` 30/h, `cupones_canjear` 10/h, `cupones_validar` 60/10 min). Local: build, vet, Unit, `golangci-lint` v2.15.0 (0), critic, `check_sdd` y `check_endpoints` (Docker). Integration, Security, Database y Contract en el CI del PR. Spec en Borrador con evidencia, sin firma.
- Decisiones del revisor (Osmar Reséndiz, 2026-11-14), aceptadas tal como las proponía la spec: `monto` en centavos; reintento idempotente por documento, sin `idem:` en Redis; lecturas por fechas y trabajo cada 5 min sin candado; vistas solo en el detalle; `costo_puntos` fuera; colección nueva `cupones_metricas`.
- Decisión (drift): la pausa y la baja llegan por `cupones.Observador` en `buildReservas`; la tarjeta de P-49 es `PanelFuente.Cupones` en `buildPanel`; la ficha en caché (nv-18) no muestra `cupones_activos`, así que nadie borra la caché; zona fija `negocios.MexicoCity()`; `If-Match` como el resto (falta 400, vieja 409). Porqué: así estaba el código de nv-56, nv-18 y nv-59.
- Decisión: validar marca primero la cartera (`FindOneAndUpdate` condicional) y después toma el uso con un `updateOne` de pipeline que también pasa a `agotado`; si no cabe, la cartera vuelve a `en_canje`. Porqué: con el orden de la spec, un escaneo repetido del mismo código podía dar `agotado` mientras el primero ganaba.
- Decisión: `buildGuardia` arma una sola `ia.Guardia` para el asistente y los títulos de cupones (mismo tope y `rate:ia_usuario`). `cerca` confirma el negocio con `FindVisibleMany` además del observador.
- Upstash: 0 comandos propios fuera de los 4 límites (3 comandos por petición limitada); canje, reintento, métricas y trabajo van en MongoDB.
- Operador: nada de variables. Correr `/indexes` (o `scripts/indexes` contra Atlas) al instalar: sin `ix_cupones_cerca`, `ux_cartera`, `ux_codigo_canje`, `ix_codigo_usado`, `ux_cupon_dia` y demás, `/ready` da 503.
- Pendiente: la copia de `ubicacion`, `categoria` y `negocio_nombre` en el cupón no se actualiza si el administrador aplica un cambio de dirección del negocio (nv-56); la captura `cupones/validar_409` se escribió a mano.
- A evitar: un `python - <<'EOF'` con muchas comillas triples en Bash de Windows puede romperse en silencio: escribir el script en un archivo. Un alfabeto «sin ambiguos» de 31 símbolos con `byte & 31` se sale del arreglo: contar que sean 32.

## NV-62 — Check-in y reseñas verificadas por aspecto (2026-11-14)
- Estado: paquete `internal/resenas` (reglas puras, repositorio, check-ins, crear, editar/borrar/útil/reportes, lista pública, respuesta, IA, resumen, P-50, destino de la cola, ARCO, handler), colecciones `checkins`, `resenas` y `resenas_utiles`, 13 rutas y 4 políticas (`checkins` 10/h, `resenas_crear` 10/día, `resenas_util` 60/h, `resenas_reporte` 20/día). Doble `internal/testutil/resenastest` (moderador de texto y adaptador de fotos). Local: build, vet, Unit, `golangci-lint` v2.15.0 (0), critic, `check_sdd` y `check_endpoints` (Docker). Integration, Security, Database y Contract en el CI del PR. Spec en Borrador con evidencia, sin firma.
- Decisiones del revisor (Osmar Reséndiz, 2026-11-14), aceptadas como las proponía la spec: un check-in válido por negocio y día; una reseña por negocio cada 30 días (`ix_mis_resenas`); sin ubicación guardada; `calificacion_suma` nueva en `negocios` e inicializada desde la semilla; 5 aspectos fijos; 3 reportes ocultan; reseñas anonimizadas al eliminar la cuenta; reservas y puntos fuera.
- Decisión: la calificación se mueve con `negocios.Repository.AplicarSuma`, un `updateOne` de pipeline (suma con `$ifNull` desde la semilla, `$max: 0` y `$round` a 1 decimal). La bandera `contada` cambia antes en la reseña (`FindOneAndUpdate` condicional que devuelve el documento de antes); si el negocio no se actualiza, la reseña vuelve a su versión anterior y responde 503. Porqué: dos reseñas simultáneas no pierden la suma y un reintento no cuenta dos veces.
- Decisión: el moderador de texto se arma con la `ia.Guardia` compartida (`iaClientes.conectar` en `buildAsistente`); sin IA todo comentario queda en revisión. Rechazo inmediato = 422 sin guardar; rechazo de la cola = estado nuevo `rechazada` (cuenta para el Sello). No se edita una reseña en moderación (409), para que la cola no decida sobre texto viejo. Una anonimizada que llega a 3 reportes queda oculta sin entrar a la cola (exige autor).
- Decisión: el dueño no reseña su negocio (403); P-50 y la regla del Sello salen de `Service.ResumenResenas` registrado en `PanelFuente.Resenas`; cada cambio de calificación llama `InvalidarFicha` (nv-18). Fotos con `imagenes.Service.Publicada` (sin `IMAGENES_*` = 503).
- Upstash: 0 comandos propios fuera de los 4 límites (3 por petición limitada) y el borrado de la ficha de la caché al cambiar la calificación; `sugerir-respuesta` usa `rate:ia_usuario`.
- Operador: nada de variables. Correr `/indexes` al instalar: sin `ux_checkin_dia`, `ux_resena_checkin`, `ix_resenas_texto`, `ux_util` y demás, `/ready` da 503.
- Pendiente: recálculo completo de mantenimiento si algún día se desalinea; las reseñas de un negocio dado de baja no se ocultan; carrera de dos reseñas del mismo negocio con visitas de días distintos en el mismo instante (la regla de 30 días es por consulta, no por índice).
- A evitar: un `python - <<'EOF'` largo con comillas y backticks en Bash de Windows se corta («unexpected EOF»): escribir el script en un archivo del scratchpad. Registrar la fuente de reseñas en `authtest` por defecto rompe el contrato `panel_200` (espera null): cada prueba la registra con `env.Panel.WithFuentes`.
- Corrección (2026-11-14): «Por reseñar» devolvía `negocio_nombre` vacío porque `FindVisibleMany` solo proyectaba `ubicacion` y `horario_min`. Ahora proyecta también `nombre` (sigue filtrando por `VisibleFilter`) y `TestResenas_CrearPublicarYCache` lo afirma. A evitar: al reutilizar un `Find*` con proyección, revisar que traiga los campos que se leen; Unit no lo detecta.

## NV-63 — Postales, recuerdos y momentos (2026-11-14)
- Estado: paquete `internal/postales` (reglas puras, repositorio, postales, recuerdos, momentos, feed, panel del negocio, destinos de la cola, ARCO, handler), colecciones `postales`, `recuerdos` y `momentos`, 17 rutas y la política `momentos` (30/h). Local: build, vet, Unit, `golangci-lint` v2.15.0 (0), critic, `check_sdd`, `check_endpoints`; además con contenedores `TestPostales_*`, `TestRecuerdos_*`, `TestMomentos_*`, `TestPostalesSecurity_*`, `TestIndexes_*`, `TestContract_Usuarios` y la cola de imágenes. El resto de las suites en el CI. Spec en Borrador con evidencia; las seis decisiones aplicadas como se proponían, sin firma.
- Decisión: la app dibuja postal y tarjeta y las sube por nv-45; el servidor guarda `estilo`. Cambiar el estilo = `PATCH` con otro `imagen_id`. Porqué: sin fuentes, CPU ni cola en el servidor.
- Decisión: un solo paquete. Porqué: borrar una postal borra su momento y el momento valida su postal; dos paquetes harían un ciclo.
- Decisión: el estado de la postal se calcula de `imagen_estado` y `texto_estado`. La decisión del administrador sobre la foto llega por `DestinoImagen`, que envuelve el destino de nv-45 (se registra encima con el mismo tipo `imagen`) y luego copia estado y URL a las postales. Los textos dudosos de postales y momentos entran a la cola con tipos `postal` y `momento`.
- Decisión: postales y momentos se borran de verdad. Porqué: `ux_postal_imagen` y `ux_momento_postal` no pueden ser parciales «sin `eliminado_en`» (MongoDB no acepta `$exists: false` en un filtro parcial).
- Decisión: `POST /postales` = 202 sin cuerpo con `Location` (regla de 202 y 204). Ajeno, sin permiso o bloqueado = 404. Un momento no es más abierto que su postal; una postal privada toma la del momento.
- Decisión: el recuerdo copia nombres y portadas con `negocios.FindFavoriteCards`. Porqué: `FindVisibleMany` solo proyecta ubicación y horario (nombre vacío) y además oculta lugares que cerraron después del plan.
- Privacidad: logs solo con ids, estilo, visibilidad y estado. Exportación: postales y recuerdos propios; momentos propios (`rol: autor`) y solo el id de los ajenos donde la etiquetaron (`rol: etiquetado`). Borrar la cuenta borra las tres colecciones y la quita de `etiquetados` ajenos; `PurgeHistory` no toca nada.
- Upstash: solo los 3 comandos del límite `momentos`; lo demás va en MongoDB.
- Operador: nada de variables ni Terraform. Correr `/indexes` al instalar: sin `ux_postal_imagen`, `ux_recuerdo`, `ux_momento_postal` y demás, `/ready` da 503.
- Pendiente: firma de la spec; el texto del momento no se revisa si la postal se edita después; borrar una imagen con `DELETE /imagenes/{id}` deja la postal sin foto; los `postales_ids` de un recuerdo no se limpian al borrar una postal.
- A evitar: `negocios.Repository.FindVisibleMany` no trae `nombre`; nv-62 lo usa para `negocio_nombre` en «Por reseñar» (`internal/resenas/checkins.go`), que sale vacío (pendiente fuera de nv-63). En pruebas, `sendWithHeaders` manda `Bearer ` aunque el token esté vacío (401): sin cabeceras usar `sendJSON`. Un plan de prueba con parada en el negocio de `reservastest` puede caer cerrado: usar `placeDoc` (abierto toda la semana).

## NV-68 — Extras de planes (2026-11-14)
- Estado: rama `nv-68` desde `main` (`96cc43d`), PR contra `main`. Ola 11 (nv-65 a nv-72), en el orden 68 → 69 → 71 → 70 → 65 → 66 → 67 y nv-72 al final (D-1). Falta la firma.
- Decisión: `visibilidad` (`privado` por omisión, también para los planes de antes vía `normalize`), `veces_clonado`, `plan_origen_id` y `zona` (primera parada, la fija `Calculadora.Aplicar`). `GET /planes/{id}` de un plan público ajeno sin bloqueo devuelve la vista sin notas (el dueño nunca sale en el JSON); copiarlo suma `veces_clonado` con un `$inc`.
- Decisión: populares por `$geoNear` sobre `ix_populares` (2dsphere + visibilidad + veces_clonado), punto redondeado a 2 decimales y `Cache-Control: public, max-age=300` en vez de caché en Redis.
- Decisión: alternativas con `negocios.Candidates` (3 km, mismo giro, precio ±1, abierto a la llegada en Mongo y al final de la estancia en Go); con `q`, regex sobre `nombre_normalizado`. `minutos_extra` con `Tramo` hacia las paradas vecinas.
- Decisión: el paquete usa `getMember` (dueño o integrante; un plan público ajeno no basta), ventana hoy o mañana en México, `ETag` `"{version}-{sync_seq}"` y `no-store`; incluye las reservas activas de quien lo pide (`reservas.Repository.DelPlan`).
- A evitar: registrar una ruta pública bajo `/planes` después de `v1.Group("/planes", RequireAuth())`: va antes del grupo, como `/planes/populares`.

## NV-69 — Extras de grupos (2026-11-14)
- Estado: rama `nv-69` desde `nv-68`, PR contra `main` después de fusionar nv-68. Falta la firma.
- Decisión: disolver es borrado lógico (`eliminado_en`, filtro `alive()` en todas las lecturas); volver a crear o invitar al mismo plan borra el disuelto y crea otro con otro id (`ux_plan` sigue resolviendo la carrera). El chat del disuelto lo borra `chat.DissolvedTask` en el trabajo nocturno.
- Decisión: la ubicación compartida se guarda a 3 decimales por 6 h y nunca sale (solo `comparte_ubicacion`); el sugerido usa el promedio ajustado a 0.01° y responde sin centro ni distancias.
- Decisión: la sorpresa se calcula al leer (`Surprise.HidesFrom`) en `planes.getMember` (plan y paquete) y en votaciones; no hay temporizador.
- Lección: el runner de GitHub pasó a Python 3.14 y `pip install semgrep==1.95.0` dejó de arrancar (protobuf 4.x). Desde el PR #102 Semgrep corre en su imagen fijada por digest.
- A evitar: mirar solo el último `ocupados` al unirse; `repo.Join` ya condiciona el cupo en la misma operación.

## NV-71 — Dispositivos por id y reglas por filtro (2026-11-14)
- Estado: rama `nv-71` desde `main`, PR contra `main`. Falta la firma.
- Decisión: `{id}` del teléfono es el `_id`, que llega en `Location` de `PUT /dispositivos` (sigue en 204); el token nunca va en la ruta. `canales_activos` filtra el push por teléfono; hoy solo los avisos de grupo tienen canal.
- Decisión: las reglas por filtro viven en el mismo documento `moderacion_reglas` (`filtros`), con un solo `If-Match`; `DELETE` desactiva; `datos_personales` no se apaga. `Reglas.Decidir` reemplaza a `Clasificar(maximo)` en el Moderador.
- A evitar: convertir `ReglasRequest` a `Reglas` con un cast: dejó de compilar al agregar `Filtros`; arma el struct campo por campo.

## NV-70 — Perfil de persona, silencio y contactos (2026-11-15)
- Estado: rama `nv-70` desde `main`, PR contra `main`. Falta la firma.
- Decisión: `GET /personas/{id}` da lo de la búsqueda a cualquiera y, solo entre amigos, nivel, amigos en común (Neo4j, degradado en 3 s), grupos en común y mi silencio; propio, inactivo o bloqueo = el mismo 404.
- Decisión: silenciar es mi marca en `silenciado_por` (`$addToSet`/`$pull`, sin `If-Match`); bloquear la vacía. Contactos: teléfonos en claro por TLS, HMAC en memoria, una consulta `$in`, respuesta por `indice`; nada se guarda ni se registra.
- Lección: Docker Desktop se cierra al reiniciar la máquina y Testcontainers falla con «rootless Docker is not supported on Windows»; arráncalo antes de las suites.
- A evitar: comparar respuestas de error completas entre peticiones: `traza_id` cambia en cada una.
## NV-65 — Eventos, ferias y tianguis (2026-11-15)
- Estado: rama `nv-65` desde `main`, PR contra `main`. Falta la firma. Colección nueva `eventos` con 4 índices: hay que correr `scripts/indexes` en Atlas (con permiso) antes de desplegar.
- Decisión: lista pública con `$geoNear` (`ix_eventos_cerca`), día de México y cursor firmado `inicio|distancia` + id. Publica el administrador o el comerciante con negocio propio aprobado, sin pausa ni baja; edita quien lo creó, el dueño del negocio o un administrador.
- Decisión: texto dudoso = `en_revision` y cola de nv-43 (en prod siempre, sin modelo de texto); solo el rechazo es 422. `If-Match` con 400/409 como el resto de la API.
- A evitar: en `docs/endpoints.md`, una barra entre comillas invertidas (`` `a`/`b` ``) se lee como ruta `/` y rompe `check_endpoints`.

## NV-66 — Conteo, afluencia y vistos recientemente (2026-11-15)
- Estado: rama `nv-66` desde `main`, PR contra `main`. Falta la firma. Colección nueva `historial_vistas` (`ux_vista`, `ix_recientes`, `ttl_vistas`): correr `scripts/indexes` en Atlas (con permiso) antes de desplegar.
- Decisión: el conteo usa los mismos filtros que la lista con `$geoWithin` (CountDocuments no admite `$near`), tope 1000 y 2 s, sin caché. La afluencia lee `afluencia` directo (sin caché de fichas).
- Decisión: la vista es un `upsert` condicionado a 10 min; una reciente choca con `ux_vista` y no escribe. Tope de 60 lugares por hora contado en MongoDB, sin Redis (429 con `Retry-After: 3600`).
- A evitar: probar `hora_actual` con un día fijo en un contrato: cambia de forma el día que coincide con hoy.

## NV-67 — Reportes de información incorrecta (2026-11-15)
- Estado: rama `nv-67` desde `main`, PR contra `main`. Falta la firma. Colección nueva `reportes_negocio` con 4 índices: correr `scripts/indexes` en Atlas (con permiso) antes de desplegar.
- Decisión: un abierto por persona y negocio lo garantiza `ux_reporte_abierto` (único parcial con `estado = abierto`); 10 al día contados en MongoDB, sin Redis. El dueño no reporta su negocio (403). Cola admin agregada con cursor firmado; resolver solo desde `abierto` y no toca el negocio.
- Lección: cada colección nueva con `Exporter` cambia la exportación ARCO; hay que recapturar `TestContract_Usuarios` en el mismo PR (le pasó a nv-65).

## NV-73 — Mensajes de reserva y recordatorio de 2 h (2026-11-16)
- Estado: rama `claude/nv-73-87ba71` desde `main`, PR contra `main`. Falta la firma. Colección nueva `mensajes_reserva` (`ix_mensajes_reserva`, `ix_mensajes_usuario`, `ttl_mensajes_reserva`): correr `scripts/indexes` en Atlas (con permiso) antes de desplegar. Sin variables nuevas.
- Decisión (las que proponía la spec): mensajes solo del negocio al cliente, guardados 90 días y leídos en `GET /reservas/{id}` (solo el cliente; el negocio no); 5 por reserva en 24 h contados en MongoDB; sin moderación con IA; recordatorio dentro de `reservas.Barrer` con `UpdateOne` condicional sobre `recordatorio_en`, sin Redis ni candado. Las reservas hechas con menos de 2 h sí reciben aviso en el siguiente barrido.
- Decisión: `mensajes` del detalle es `*[]MensajeItem` con `omitempty`: sale `[]` en el detalle del cliente y no aparece en las demás respuestas de reserva (crear, lista, cambiar, agenda), así no cambian sus contratos.
- Decisión: marcar el recordatorio no sube `version` (no es un cambio del cliente ni del negocio; un `If-Match` vigente sigue sirviendo). Cambiar la hora con `PATCH /reservas/{id}` borra `recordatorio_en`; cambiar solo personas no.
- Decisión: `backgroundNotifier` en `cmd/api/main.go` arma un solo centro de avisos con push para los trabajos en segundo plano (votaciones y barrido de reservas). Los avisos de reservas van por el canal `reservas` (`ChannelOf`), que el teléfono no apaga.
- Decisión: la exportación ARCO anida `mensajes[{texto, negocio, creado_en}]` dentro de cada reserva (no es colección nueva en el JSON); `TestContract_Usuarios` no cambia porque esa persona no tiene reservas.

## NV-74 — Estadísticas y reporte mensual del negocio (2026-11-16)
- Estado: rama `claude/laughing-khorana-71fa8b` desde `main`, PR contra `main`. Falta la firma. Colecciones nuevas `estadisticas_diarias` (`ux_negocio_fecha`) y `estadisticas_categoria` (`ux_categoria_mes`): correr `scripts/indexes` en Atlas (con permiso) antes de desplegar, o `/ready` da 503. Sin variables nuevas ni dependencias.
- Decisión (las que proponía la spec): vistas contadas en vivo con `$inc` cuando `historial_vistas` escribe (`vistas.Contador`); el resto por un trabajo cada hora en cada instancia, solo MongoDB y con `$set` idempotente sobre hoy y ayer; días anteriores congelados y anónimos; avanzadas solo premium (si no, `avanzadas: null` y 200); categoría solo con ≥ 5 negocios con reseñas en el mes de `hasta`; frase por reglas; PDF con escritor propio (`internal/estadisticas/pdf`).
- Decisión: `cupones_canjeados` sale de `cupones_usuario.canjeado_en` en el día local, no de `cupones_metricas` (su `dia` es UTC). El top 3 del reporte sí usa `cupones_metricas`.
- Decisión: el día guarda `aspectos_suma` y `categoria` para promediar rangos y categorías sin releer `resenas`; `estadisticas_relleno` marca qué negocio ya tiene sus 90 días (50 por hora). La tarea nocturna `estadisticas_negocio` resume categorías y borra días de más de 400.
- Decisión: el repositorio lee reservas, check-ins, reseñas, cupones y favoritos por nombre de colección; `fuentes_test.go` avisa si un módulo cambia nombres o estados.
- A evitar: `int(constante_float)` no compila si la constante no es entera; usa una constante entera aparte. gosec G115 marca `byte(r)` aunque el `case` limite el rango: va con `#nosec` y su razón.

## NV-75 — Consejo del día y descripción con IA (2026-11-16)
- Estado: rama `claude/nv-75-a587c9` desde `main` (con nv-74 fusionada), PR contra `main`. Falta la firma. Colección nueva `consejos_negocio` (`ux_consejo_dia`, `ttl_consejos`): correr `scripts/indexes` en Atlas antes de desplegar. Variable nueva `IA_CONSEJO_DIA` con valor por omisión (60): no hace falta en Parameter Store.
- Decisión (las que proponía la spec): las reglas eligen el hecho y la IA solo lo redacta; consejo al pedirlo, uno por negocio y día en MongoDB con `ux_consejo_dia` como candado (sin Redis); el consejo nunca da 429 ni 503 por la IA; la descripción no se guarda, da 429 en el límite del usuario y plantilla en lo demás; respuestas con `fuente`.
- Decisión: las colecciones de nv-61, nv-62 y nv-74 se leen por nombre (como nv-74). Una franja floja solo compite si ese bloque tuvo llegadas otro día y ese día tuvo llegadas: así no compara contra horas cerradas. Si el modelo cambia la `accion`, se usa la plantilla.
- Decisión: el cupo diario se cuenta en `consejos_negocio` (`fuente: ia` de hoy); dos negocios a la vez pueden pasarlo por uno, aceptable frente a 400 llamadas.
- Upstash: consejo leído 4, generado 4 + 12 (guardia: caché 1, usuario 3, gasto 1, globales 6, guardar 1), descripción 7 + 12. La spec estimaba 14: los límites globales son 6, no 3. `TestPresupuestoRedis_ConsejoNV75` vive en `consejos_test.go` para no chocar con `presupuesto_redis_test.go`.
- A evitar: en Windows, `python` en modo texto escribe CRLF y `
` dentro de un heredoc puede volverse salto real; abrir con `newline=''` y revisar el diff. gocyclo marca > 10: partir las reglas en funciones chicas desde el inicio.

## Infra de imágenes aplicada en AWS (2026-11-17)
- Estado: bucket `wherever-dev-imagenes-816101201001` y su CloudFront creados con `crear.sh`, sin destruir nada; actualizador reinstalado en las dos instancias.
- Decisión: `wherever-dev-deployer-imagenes.json` suma `ssm:SendCommand` (solo instancias de `us-east-2` y `AWS-RunShellScript`), `ssm:GetCommandInvocation`/`ListCommandInvocations` y la lectura de la lista de prefijos de CloudFront. Porqué: esos permisos vivían solo en la consola y no en el JSON del repo; al pegar el JSON del repo encima se perdieron.
- A evitar: nunca pegues un JSON de IAM del repo sobre una política viva sin compararlos antes; si se pierde algo, IAM → *Policy versions* → *Set as default* devuelve la versión anterior.

## Correo por Gmail (2026-11-18) — reemplazado por Brevo, ver «Fallas semanales»
- Decisión: correo saliente por SMTP de Gmail con contraseña de aplicación (587, STARTTLS). Porqué: no hay dominio propio para SES y alcanza para el piloto (unos 500 al día). `egress_ports.smtp` abre el 587.
- Estado: Stripe (entorno de prueba propio, Connect Express en México), Gemini, imágenes y `DATA_KEYS` cargados en Parameter Store y leídos por las dos instancias. Faltan Firebase y el correo.

## NV-72 — Entrar con Google (2026-11-18)
- Estado: rama `claude/nv-72-2a46ed` desde `main`, PR contra `main`. Falta la firma y el visto bueno del responsable de A1 a D-1. Sin índices nuevos (`ux_google_id` ya existía). Variable nueva `GOOGLE_CLIENT_ID`, **opcional** fuera de prod: sin ella la API arranca, avisa una vez y `POST /auth/google` da 503. No está en las obligatorias de `deploy-env.sh`: cargarla en `/wherever/dev/` (String) y reiniciar la API cuando exista el cliente OAuth Web.
- Decisión D-1, camino B: la cuenta nueva no se crea sin `fecha_nacimiento` (18+), `acepta_terminos` y `version_terminos`; si faltan, 422 `registro_incompleto` sin guardar nada. Porqué: ninguna cuenta existe sin la regla de 18 años y no hay marca `perfil_completo` que cada módulo tenga que revisar.
- Decisión: `faltantes[]` va en `campos[]` del error uniforme (`mensaje: registro_incompleto`) y el 409 dice `cuenta_vinculada` en `mensaje`. Porqué: el cuerpo de error es uno solo (nv-01) y así lo hacen los 409 de cupones.
- Excepción de stack: `google.golang.org/api/idtoken` v0.316.0 (Apache-2.0, mantenida por Google; trae `cloud.google.com/go/auth`, `x/oauth2` y sube `grpc` a v1.85.0 como indirecta). `govulncheck` no suma avisos por ella, así que no se cambió a `go-oidc`.
- Decisión: vincular por correo; si el correo no estaba verificado se borra `password_hash` y se cierran sus sesiones (cuenta preparada por otra persona). `LinkGoogle` filtra `google_id` inexistente: dos peticiones a la vez no se pisan (la segunda = 409). Una cuenta bloqueada no se vincula (401).
- Decisión: las pruebas usan el verificador **real**; `internal/testutil/googletest` firma con un par RSA local y su cliente HTTP redirige la descarga de llaves a un servidor local. Porqué: así se prueban `idtoken` y las reglas propias (`iss`, `sub`, `email_verified`), no un doble.
- Decisión: `usuarios.NewConsumer` arma la cuenta inicial para el registro (nv-05) y para Google; el registro ya lo usa.
- A evitar: `idtoken` no pone plazo a la descarga de llaves ni revisa `iss`; el cliente lleva 5 s y `identityFromClaims` revisa `iss`. Su error de red llega como `*url.Error` (503); el resto es token malo (401). Una respuesta no 200 de Google la convierte en error `keysTransport`.
- A evitar: en Docker con un worktree, `git` no funciona dentro del contenedor (la ruta del `.git` es de Windows) y critic da un PASS falso (sin archivos que revisar). Correr `scripts/critic-guardrails.sh` en Git Bash. B2 marca cualquier identificador con «token» en un `errors.New` (p. ej. `ErrGoogleToken`): nómbralo sin esa palabra.

## Fallas semanales: fuzz y ZAP (2026-11-19)
- Corrección: `parseRows` (ciudades) en JSON devolvía filas junto con el error: `json.Decoder` sigue tras un error de tipo y `[0 ]` dejaba una `ImportRow` vacía. Ahora con error no devuelve filas. Caso versionado en `internal/ciudades/testdata/fuzz/FuzzParseRows/`.
- `FuzzNormalizePhone/9dfaa5d59ad6446b` ya estaba versionado desde nv-10 y pasa: el artefacto semanal lo trae porque `testdata/` viaja con el árbol, no porque fallara.
- Decisión: ZAP 90022 (Application Error Disclosure) en `/api/v1/probe/error` es falso positivo y se filtra en `.zap/plan.yaml` (`alertFilter`). Porqué: la sonda da 500 a propósito, solo fuera de prod, y la evidencia es solo la línea de estado.
- Correo: `infra/aws-dev/README.md` ya dice Brevo (`smtp-relay.brevo.com`, 587, STARTTLS). Porqué: Google bloqueaba el SMTP de Gmail desde AWS; con remitente gratuito puede ir a spam hasta tener dominio.
- A evitar: antes de borrar un `testdata/` de prueba, revisa `git ls-files`: puede haber casos ya versionados.

## Pruebas de seguridad faltantes (2026-11-19)
- Estado: solo pruebas, sin cambio de API. `tests/security/rutas_faltantes_security_test.go` cubre 12 rutas que no tenían prueba propia; `tests/integration/negocios_enviar_revision_test.go` prueba `POST /negocios/{id}/enviar-revision` por HTTP (200 y 422 con lo que falta).
- Decisión: qué se prueba sale de la columna Auth de `docs/endpoints.md`. Con JWT: 401 (sin token, vencido, sin firma, alg none), 403 con la cuenta en eliminación pendiente salvo `logout-todos` y `sync/cambios` (sin guardia ni 403 en la tabla), y aislamiento entre dos personas. Públicas (conteo, afluencia, clima) y de sesión opcional (semántica): 429 con `Retry-After`, parámetros malos 400/404/422, sin datos personales y sin coordenadas en logs. Porqué: no inventar un 401 donde la ruta no lo declara.
- A evitar: para probar el 429 global no hagas 1000 peticiones: baja `cfg.RateLimitGlobal` y arma el entorno con `authtest.New`. Para un límite por sujeto, siembra `rate:{politica}:{sujeto}` en Redis.
- A evitar: para alterar un cursor firmado no cambies el último carácter de la firma. En Base64 sin relleno sus 2 bits bajos no cuentan y la firma puede quedar igual: el CI dio 200 con `…xw`→`…xx`. Cambia el primero o reescribe el contenido.

## CI: Terraform, secretos y Dependabot (2026-11-19)
- Estado: job `iac-scan` (`trivy config` de `infra/aws-dev`, HIGH/CRITICAL bloquean), gitleaks v8.30.0 en `guardrails` sobre los commits del PR y `.github/dependabot.yml` (semanal: `gomod`, `github-actions`, `docker`). Constitución 1.9.0 (§6 y §8), pendiente de firma.
- Resultado local: `trivy config` da 0 HIGH/CRITICAL; sin los 12 `#trivy:ignore` saldrían 12 (AWS-0011 ×2, 0053, 0054, 0095, 0104 ×6, 0132). gitleaks sobre toda la historia (158 commits) dio 6 falsos positivos, todos datos de prueba o marcadores; con `.gitleaks.toml`, 0.
- Decisión: Trivy en el `env` del workflow, una sola vez, para `image-scan` e `iac-scan`. Porqué: un solo digest que subir.
- Decisión: excepciones de gitleaks por valor exacto (`^…$`) y sin `paths`. Porqué: en una lista global, `paths` salta el archivo entero aunque diga `condition = "AND"` (probado: una llave nueva en `tests/security/errores_security_test.go` no salía).
- Decisión: menores y parches agrupados por ecosistema, mayores sueltas; tope de 5 PRs en Go y 3 en acciones y Docker. Porqué: no inundar de PRs; una mayor suele romper la API y conviene verla sola.
- A evitar: `--checks-bundle-repository` de Trivy acepta un solo valor (no una lista como `--db-repository`); se deja el de por defecto.
- Pendiente del usuario: activar *Dependabot alerts* y *security updates* en *Settings → Code security* (el archivo solo activa las actualizaciones de versión). Las imágenes fijadas por digest en los workflows no las sube Dependabot.

## CD: SBOM, provenance y firma con cosign (2026-11-19)
- Estado: `cd-dev.yml` en tres jobs: `publicar` (buildx con `--provenance=mode=max --sbom=true`, driver docker-container), `firmar` (cosign v3.1.4 sin llaves; único job con `id-token: write`) y `desplegar` (verifica la firma, mueve `dev` al mismo digest y lo comprueba, retención, sonda del servidor). `actualizar.sh` corre `cosign verify` con la identidad `cd-dev.yml@refs/heads/main` antes de instalar. cosign se instala en la instancia desde `instalar-actualizador.sh` con checksum fijado.
- Decisión: binario de cosign con checksum y no contenedor por digest. Porqué: un `curl` + `sha256sum -c` en AL2023; un contenedor necesitaría montar las credenciales de GHCR y la caché de TUF.
- Decisión: firmar y verificar el digest del **índice** OCI. Porqué: con atestaciones la etiqueta es un índice; `docker pull` por etiqueta guarda ese digest en `RepoDigests` y es el que usa el actualizador. `imagetools create` con un solo índice lo copia tal cual: `dev` queda en el mismo digest, y el job lo comprueba.
- Decisión: nada se firma a posteriori; un regreso a un SHA sin firma lo reconstruye. Porqué: la firma dice «esto lo construyó cd-dev desde main»; firmar lo que ya estaba en GHCR solo diría «esto estaba en GHCR».
- Decisión: firma inválida → `failed_digest`; error de red o de GHCR → reintento sin marcar. Probado en Docker con AL2023: sin firma da `no signatures found`; otra identidad, `no matching attestations` y `certificate identity`; un 401 de GHCR no coincide con ningún patrón. Si cosign cambia sus mensajes, el actualizador se queda reintentando (falla cerrado).
- Decisión: retención de 10 a 40 versiones. Porqué: cada despliegue deja de 4 a 5 (índice, imagen, atestación, firma) y `delete-package-versions` cuenta piezas sueltas; el motivo por el que nv-08 tenía `--provenance=false`.
- A evitar: instalar el actualizador nuevo y fusionar otra cosa antes de este PR: un `dev` sin firma quedaría en `failed_digest` (inofensivo, pero se pierde ese despliegue). Igual con `crear.sh` antes de fusionar: la instancia nueva no tendría imagen que instalar.
- Pendiente: la constitución §6 (1.9.0, sin firmar) aún dice que Cosign es deuda diferida; decidir si se corrige al firmarla.

## Respaldo semanal de MongoDB a S3 (PR F, 2026-11-19)
- Estado: `respaldos.tf` (bucket `wherever-dev-respaldos-<cuenta>`: privado, sin ACL, SSE-S3, versionado, 28 días, solo TLS), `respaldo-mongo.sh` + `wherever-respaldo.{service,timer}` (viernes 21:00 México, solo nodo a), filtro `RespaldosOk` y alarma `wherever-dev-respaldos`, restauración en `infra/aws-dev/README.md`. Prueba `probar-respaldo.sh` en el job `iac-scan`. Sin aplicar en AWS: falta IAM en consola, `crear.sh` y un respaldo a mano.
- Decisión: la instancia solo tiene `s3:PutObject` en `respaldos/*` (rol y boundary). Porqué: una instancia comprometida no puede leer ni borrar respaldos; el versionado cubre que sobrescriba uno.
- Decisión: alarma de 7 días y no de 8. Porqué: CloudWatch no admite más de 604 800 s (periodo × periodos). Con la corrida de los viernes a las 21:00 avisa si esa semana no llegó antes de las 22:00. `treat_missing_data = breaching`: recién creada está en ALARM hasta el primer respaldo.
- Decisión: la cadena de Atlas entra al contenedor por la entrada estándar y mongodump la lee con `--config`. Porqué: ni en la línea de comandos (visible en `ps`) ni en un archivo del host; sin montajes, la prueba corre igual en CI que en un contenedor.
- Decisión: SSE-S3 y no KMS. Porqué: una llave propia cuesta US$1 al mes, más que el bucket, y sumaría permisos de KMS.
- Decisión: el bucket lo crea el deployer con `wherever-dev-deployer-imagenes.json` (tres Sid nuevos, mismo patrón que el de imágenes). `wherever-dev-deployer-policy` ya no admite más caracteres.
- A evitar: probar `respaldo-mongo.sh` desde Git Bash, que convierte las rutas de los argumentos de `docker`. En Windows se corre en un contenedor Linux con el socket: `MSYS_NO_PATHCONV=1 docker run --rm -v /var/run/docker.sock:/var/run/docker.sock -v "$(pwd -W):/repo:ro" docker:29-cli sh -c 'apk add -q bash coreutils shellcheck tzdata && bash /repo/infra/aws-dev/scripts/probar-respaldo.sh'`.
- A evitar: una directiva `# shellcheck disable` de todo el archivo va antes del primer comando (`set -euo pipefail`); después solo cubre la línea siguiente.
- Nota: `terraform fmt -check` de Terraform 1.14 marca la alineación de `metadata_options` en `main.tf`, que ya venía de `main`; no se tocó aquí.

## crear.sh deja de esconder errores (2026-11-19)
- Lección: `crear.sh` filtraba `terraform plan` y `apply` con `grep … || true`. Un `AccessDenied` al crear el bucket de respaldos quedó oculto, el script siguió e imprimió «la infraestructura está lista» con 2 de 10 recursos creados.
- Decisión: el plan va a un archivo y solo se muestra el resumen; si falla, se muestra completo y se sale. El apply muestra toda su salida; si falla, respalda el estado (`despues-de-fallo`) y sale antes de tocar las instancias. `probar-respaldo.sh` pasa `crear.sh` por shellcheck en el CI.
- A evitar: un permiso IAM nuevo puede no quedar guardado en la consola. El error dice «no identity-based policy» (falta en la política del deployer) o «no permissions boundary» (falta en el boundary del rol de la instancia).

## Seguridad: estado y brecha fintech (Fase 3, 2026-11-19)
- Estado: `docs/seguridad.md` (solo documentación): rúbrica de 20 controles DevSecOps con evidencia, controles por capa mapeados a ASVS L2 y Top 10 2021, brecha frente a banca con esfuerzo y costo estimado, hoja de ruta en 3 horizontes y riesgos aceptados. Puntaje: **15,5/20 = 77,5 %** al cerrar la Fase 3; 82,5 % con el WAF (PR E) y 87,5 % si además el operador activa GitHub.
- Comprobado con `gh api` el 2026-11-19: `main` sin protección ni rulesets; alertas de Dependabot desactivadas; secret scanning no verificable sin `admin` (la cuenta del agente tiene `write`). Ninguno cuenta.
- Decisión: la rúbrica se rehízo porque el desglose de la auditoría del 2026-11-18 (≈75 %) no quedó en el repo; marca parciales el TLS de origen, la rotación, las alertas de seguridad y el respaldo dentro de la misma cuenta.
- A evitar: subir el puntaje sin evidencia; un ajuste de GitHub cuenta solo si `gh api` lo muestra activo.

### WAF en CloudFront y cabecera de origen (PR E, 2026-11-19)
- Estado: `infra/aws-dev/waf.tf`: web ACL en `us-east-1` (provider `aws.global`) con reputación de IP, límite por IP (5000/5 min → 429 uniforme), entradas maliciosas y OWASP general sin multipart y con `SizeRestrictions_BODY` en `count`. El balanceador responde 403 sin la cabecera `X-Origen-Wherever` (secreto `random_password`, provider `random` nuevo). Política nueva `iam/wherever-dev-deployer-waf.json`. Plan: 3 nuevos, 2 cambios, 0 destruidos. Puntaje 82,5 % (87,5 % con GitHub).
- Decisión: WAF solo en la API (imágenes son GET de archivos); sin registro completo (cuesta por GB), basta métricas y muestras. Límite del WAF arriba del global de la API: una red escolar comparte IP.
- A evitar: un `#trivy:ignore` debe ir justo encima del recurso (un comentario en medio lo anula). `trivy config` sobre el directorio local lee los `.tfplan` sueltos y no los `.tf`: escanear una copia con solo lo de Git.

### NV-80 — Regla del Sello: se queda la de nv-56 (2026-11-25)
- Decisión: el revisor mantiene la regla de nv-56 (20 reseñas en 90 días, sin vencimiento, 60 días aprobado, cero rechazos). nv-80 queda Descartada sin código; la maqueta es la que se ajusta.

### Expediente del alta conectado al bucket (2026-11-25)
- Estado: `POST /negocios/{id}/documentos` daba siempre 503 «el expediente no está disponible»: `buildAlta` pasaba el almacén como `nil` (DATA_KEYS sí estaba). Ahora `buildImagenes` entrega su adaptador de S3 y el expediente cifrado va a `privado/negocios/` del bucket de imágenes; sin bucket sigue en 503. El rol de la instancia y el boundary suman `privado/*`; CloudFront solo sirve `i/*`.
- A evitar: un rol nuevo en `imagenes.tf` sin subir el boundary (`iam/wherever-dev-boundary.json`, se pega a mano en la consola): sin los dos, S3 responde AccessDenied y el expediente da 503.

### NV-90 — Datos del negocio de la maqueta (2026-11-23)
- Estado: `negocios` ganó `experiencias` (1–4 de `desayuno`, `comida`, `cena`, `paseo`, `romantico`, `familia`, `amigos`), `anio_apertura`, `whatsapp` (+52 y 10 dígitos, normalizado) y `redes{instagram, sitio_web}`. Se capturan opcionales en `POST /negocios` (experiencias, año) y en el paso 2 (WhatsApp, redes); con el negocio publicado, `PATCH /negocios/{id}` los manda a `cambios_pendientes`. La ficha agrega `experiencias`, `anio_apertura`, `whatsapp_url` (`wa.me`) y `redes`, solo si existen; `GET /lugares` acepta `experiencia=`. 285 rutas (sin rutas nuevas). **Sin índices ni variables nuevas.**
- Decisión: el número de WhatsApp nunca sale en la ficha, solo el enlace; el dueño y el administrador sí lo ven. `sitio_web` solo `https`, sin usuario en la URL ni acortadores; Instagram y sitio pasan por las palabras bloqueadas (`moderacion.Service.Prohibido`, solo la regla local, 503 si no hay reglas).
- Decisión: sin factor nuevo en el recomendador (pesos de nv-23 intactos): `experiencias` suma al factor `gustos` (compañía como gusto y la comida de la hora). El asistente ahora agrega la experiencia de la compañía a los gustos.
- A evitar: la spec decía «mismo criterio que `descripcion`», pero `descripcion` se aplica al momento; manda la decisión (1) del revisor (revisión). Un campo nuevo de `cambios_pendientes` debe aplicarse también en `alta.decidirCambios` (`setDatosCambios`).

### NV-89 — Reservar todo el plan y permisos al compartir (2026-11-23)
- Estado: `POST /planes/{id}/reservas` (dueño o integrante con `editar`, `Idempotency-Key`) reserva cada parada por el camino de `POST /reservas` y responde el resultado por parada; `POST /planes/{id}/compartir` acepta `{permiso: ver|editar}` y quien entra por el enlace lo recibe en `integrantes[].permiso_plan`; `PATCH /grupos/{id}/integrantes/{usuario_id}` (organizador) lo cambia; con `editar` el integrante cambia el plan y sus paradas con `If-Match`; `GET /planes/{id}` trae `mi_permiso`. 285 rutas. **Sin índices ni variables nuevas.** Redis: mismas llaves (`idem:reserva:{usuario}:{llave}:{parada_id}`, `lock:reserva:…`); la ventana `reservas` se cobra una vez con `INCRBY` (`Limiter.Take`).
- Decisión: éxito parcial; solo un error del servicio corta la petición y el reintento con la misma llave recupera lo hecho. El límite cuenta una reserva por parada que se va a intentar, de una vez y antes de reservar (si no alcanza, 429 sin reservar nada). La hora es el turno que contiene la llegada (`TurnoDe`). Dentro del candado se vuelve a revisar la parada (`MismaParada`): dos «reservar todo» a la vez dejan una reserva por parada.
- Decisión: `planes.Members` pasó de `CanRead` a `PlanPermission` (`""`, `ver` o `editar`); un invitado sin confirmar solo ve. Integrante con `ver` = 403 al editar (antes 404); borrar, clonar y compartir siguen dando 404 al integrante. La sorpresa activa (nv-69) bloquea la edición (403). Cambiar el permiso no sube la `version` del grupo ni pide `If-Match`.
- A evitar: un plan insertado a mano con negocios de `reservastest` no pasa la calculadora (sin `horario_min`): las pruebas de reservar todo lo guardan con el repositorio y las de edición usan `newGrupos`. `ya_reservada` no muestra la reserva: puede ser de otro integrante y llevaría su código.

### NV-88 — Cupo por hora y día del negocio (2026-11-23)
- Estado: `GET` y `PUT /negocios/{id}/cupo` (dueño, `If-Match`, reemplaza la tabla; fuera de horario, repetida o sobre `max_personas` = 422) en el panel; `reservas_config` ganó `cupo_por_hora`, `mesas` y `max_personas`. La disponibilidad usa el cupo de cada hora y día (sin entrada, `capacidad_por_horario`; un turno en dos horas usa el menor) y agrega `afluencia` y `sugerida` con `hora=HH:MM` opcional. Crear, cambiar y el pago tardío usan el mismo cupo dentro del candado de siempre. 283 rutas. **Sin índices ni variables nuevas; sin comandos de Redis nuevos.**
- Decisión: `dia` es el día en que de verdad cae la hora (la madrugada de un tramo que cruza la medianoche cuenta en el día siguiente), igual en la tabla y en la disponibilidad. `PUT /reservas-config` conserva el cupo por hora y, si no vienen, `mesas` y `max_personas`: si no, guardar «Horas y cupo» borraba la tabla.
- Decisión: la sugerencia es la hora disponible con menor afluencia a ±2 h de la pedida (todo el día sin `hora`); sin curva de nv-66 no hay sugerencia ni nivel (null). Umbrales compartidos con Explorar (`negocios.CrowdAt`).
- A evitar: el handler del panel ya estaba registrado, así que una ruta nueva del panel no toca `main.go`, `authtest` ni `scripts/routes`. En `tests/integration` ya existe `versionDe` (panel): no redeclarar helpers con nombres comunes.

### NV-87 — Mensajes directos (2026-11-23)
- Estado: 7 rutas `/conversaciones` (abrir, lista con `no_leidos`, mensajes con cursor y `despues_de`, enviar con `id_cliente` y adjunto `plan`/`lugar`/`momento`, borrar, reacciones y leído), dentro de `internal/chat` (`DirectService`, `DirectHandler`, `DirectPrivacy`). Colección nueva `conversaciones`; los mensajes van en `mensajes` con `conversacion_id`. Aviso `mensaje_directo` agrupado por conversación (10 min) salvo silencio. Límite 120/h en MongoDB, sin Redis. ARCO exporta y borra (`conversaciones`). **Índices nuevos (4): `ux_conversacion_par`, `ix_conversacion_participante`, `ix_mensajes_conversacion`, `ux_id_cliente_conversacion`; crearlos en Atlas (`go run ./scripts/indexes`) antes del despliegue.** Sin variables nuevas.
- Decisión: leer pide participar sin bloqueo; escribir y reaccionar, además la amistad aceptada. Lo demás es 404 igual. Los permisos de cada adjunto los decide su módulo (`planes.Service.Visible`, `postales.Service.Visible`, `negocios.FindVisible`); lo que no veo es 422 `adjunto`. La tarjeta del plan calcula `invitacion` al leer, con el grupo del plan.
- Decisión: el repositorio de `mensajes` recibe un `thread` (`grupo_id` o `conversacion_id`); el límite y la exportación del chat de grupo ya no cuentan los directos. `grupo_id` es `omitempty` (ObjectID cero no se guarda).
- A evitar: el `ux_id_cliente` de nv-57 es por `grupo_id` y también indexa los directos con `grupo_id` nulo; por eso el índice aparte por conversación. En una celda de `docs/endpoints.md` no usar `|` (ni `a|b` ni `{…}|null`): parte la tabla.

### NV-86 — Notificaciones por categoría y avisos nuevos (2026-11-23)
- Estado: `GET /notificaciones?categoria=social|reservas|planes` (sin ella, todo) y cada aviso trae `categoria` (`null` = solo «todo»); `GET /notificaciones/no-leidas` agrega `por_categoria` con las tres. Avisos nuevos `resena_pendiente` (check-in válido sin reseña, 2–24 h), `cupon_por_vencer` (guardado, vence en 3 días, 10:00–21:59) y `hora_de_salir` (traslado + 5 min antes de la siguiente parada de un plan de hoy), uno por objeto, en una tarea cada 5 min (`cmd/api/avisos.go`). Preferencias `social` y `recordatorios_plan` (ausentes = encendidas). Sin rutas nuevas (274). **Índices nuevos `ix_notif_categoria` (notificaciones) e `ix_checkins_pendientes` (checkins); crearlos en Atlas (`go run ./scripts/indexes`) antes del despliegue.** Sin Redis.
- Decisión: la categoría no se guarda; se resuelve a tipos con `$in` (`KindsOf`), así los avisos de antes entran sin migrar. Un tipo con interruptor apagado no se guarda ni se envía: `notificaciones.Service.WithUsers` lee a la persona solo para esos tipos (`HasSwitch`).
- Decisión: los avisos únicos se reservan en `notificaciones_agrupadas` (`Agrupador.Once`, 30 días) como el agrupado de nv-83: sin candado ni Redis, las dos instancias no repiten. Las tareas viven en su módulo (`resenas`, `cupones`, `planes`) y reciben `notificaciones.Unico`; notificaciones no importa módulos de negocio.
- A evitar: `env.CreateUser` deja las preferencias en cero (`cupones` y `resenas` apagados): una prueba de esos avisos los enciende con `PATCH /usuarios/yo/preferencias`. El horario silencioso de `hora_de_salir` se mide con el reloj del centro, no con el `now` de la tarea. Un heredoc de Python en Git Bash lee la entrada en cp1252: un `assert` con «ñ» falla sin razón aparente; escribir el script en un archivo.

### NV-85 — Filtros y tarjetas de Explorar (2026-11-22)
- Estado: `GET /lugares`, `/lugares/conteo` y `/lugares/mapa` aceptan `categorias` (hasta 6), `precio` (lista 1–4), `con_sello`, `con_cupon` y `de_amigos` (sesión: 401 sin ella, 403 cuenta no activa). La tarjeta de `GET /lugares` (`ExploreItem`) agrega `sello_excelencia`, `afluencia_ahora` (`poco`/`moderado`/`pico`/`null`), `cupon{id, titulo}` y, con sesión, `amigos_fueron{total, iniciales[≤ 3]{id, iniciales}}`. Sin rutas nuevas (274). **Índice nuevo `ix_negocios_sello` en `negocios`; crearlo en Atlas (`go run ./scripts/indexes`) antes del despliegue.** Sin Redis.
- Decisión: negocios no importa amistades, reseñas ni cupones: interfaces `FriendIDs`, `Visits` y `Coupons` conectadas con `WithExplore` en `main.go`/`authtest`. `con_cupon` filtra por `cupones_activos > 0` (mismo filtro en lista, conteo y mapa); el cupón de la tarjeta se lee vigente en `cupones`.
- Decisión: la tarjeta nueva es un tipo aparte (`ExploreItem` envuelve `PlaceItem`) para no cambiar los contratos de búsquedas, recientes, grupos y planes, que reutilizan `PlaceItem`.
- Decisión: la cuenta de quien consulta se lee junto con las de sus amigos (`FindPublicByIDs`): si no vuelve, no está activa; así `de_amigos` = 403 sin otra consulta.
- A evitar: ya existía `negocios.Filters` (facetas de `/categorias`): buscar el nombre antes de crear un tipo. Fiber v2 sí lee un struct embebido en `QueryParser` (probado en Unit). Sello: se usa `sello_excelencia` tal cual; la regla nueva es de nv-80.

### NV-84 — Inicio social: planes de amigos, historias y votaciones pendientes (2026-11-22)
- Estado: 3 rutas (274): `GET /planes/amigos`, `GET /momentos/historias` y `GET /votaciones/pendientes`. Visibilidad nueva de planes `amigos` en `POST`/`PATCH /planes`; la ven las amistades aceptadas si el dueño comparte sus planes (detalle, clonar, me apunto, me gusta y comentarios). **Índice nuevo `ix_amigos_feed` en `planes`; crearlo en Atlas (`go run ./scripts/indexes`) antes del despliegue.** Sin Redis.
- Decisión: la regla de quién ve un plan ajeno está solo en `planes.Service.sharedPlan` (una consulta a `amistades` por `Relation` decide bloqueo y amistad). `amigos` no entra a populares ni al perfil ajeno: ahí sigue solo `publico`.
- Decisión: historias = momentos de 24 h, sin colección; «Verificado» = check-in válido del mismo negocio y día de México (`resenas.Repository.Validas`), porque el momento no guarda el check-in. Silenciados fuera en planes e historias (el feed de momentos de nv-63 no los quita).
- Decisión: planes no importa grupos ni reacciones (ciclo): `Going` y `Likes` son interfaces que se conectan en `main.go`/`authtest` con `WithFriendsFeed`; resenas sí puede importar postales.
- A evitar: el linter pide `obj`/`list` en lugar de aserciones de tipo sueltas en pruebas (errcheck); los nombres de constantes de `tests/integration` chocan entre archivos (`pendientesPath` ya existía).

### NV-83 — Me gusta y comentarios (2026-11-22)
- Estado: `internal/reacciones` con 11 rutas (271): `PUT/DELETE /{momentos,planes}/{id}/me-gusta`, `GET/POST /{momentos,planes}/{id}/comentarios`, `GET /{momentos,planes}/{id}/reacciones?pestana=todos|me_gusta|van` y `DELETE /comentarios/{id}`. Colecciones `me_gusta` y `comentarios` con `dueno_id`; contadores `reacciones_total`/`comentarios_total` (momentos) y `me_gusta_total`/`comentarios_total` (planes) con `$inc`. Comentarios moderados (cola tipo `comentario`), respuestas de un nivel, «Comentario eliminado». «Útil» avisa `resena_util`. Límite `social_escrituras` 60/h. ARCO exporta y borra. **Índices nuevos (9): `ux_me_gusta`, `ix_me_gusta_{objeto,usuario,dueno}`, `ix_comentarios_{objeto,autor,dueno}`, `ix_agrupada_usuario`, `ttl_agrupada`; crearlos en Atlas (`go run ./scripts/indexes`) antes del despliegue.**
- Decisión: los permisos los decide el módulo del objeto (`postales.Service.Visible`, `planes.Service.Visible`); reacciones solo pregunta. Así nv-84 (planes `amigos`) cambia la regla en un solo lugar.
- Decisión: avisos agrupados en MongoDB (`notificaciones.Agrupador`, `notificaciones_agrupadas` con TTL), no en Redis: no sube el costo de `TestPresupuestoRedis_*` ni gasta cuota de Upstash. El primer toque avisa; los demás del lapso de 10 min no.
- Decisión: `actividad: nadie` oculta a la persona en «quién reaccionó» y sus comentarios para terceros, pero no para la dueña del objeto. Amigos en común con una consulta a `amistades` (`CommonWith`), sin Neo4j.
- A evitar: un helper nuevo en `tests/integration` choca con los de otros archivos del paquete (`claimsDe` ya existía en consejos); buscar el nombre antes. Una página de comentarios puede traer menos que `limite`: el eliminado sin respuestas ocupa lugar y no sale.

### NV-81 — Perfil con contadores y pestañas (2026-11-21)
- Estado: `GET /personas/{id}/momentos`, `/planes` y `/resenas` (260 rutas), viven en `postales`, `planes` y `resenas` y piden permiso a `personas.Service.Pestana` (personas no puede importarlos: ciclo por `amistades`). `GET /personas/{id}` agrega `nivel{numero, nombre}` para quien ve el perfil, `contadores`, `insignias_destacadas` (3) e `insignias_total`; `GET /usuarios/yo` agrega `contadores`; `GET /amistades` agrega `planes` y `planeando_ahora`. `internal/contadores` cuenta con caché `cache:perfil_contadores:{usuario}` (5 min) que invalidan planes, reseñas y amistades. Sin índices nuevos.
- Decisión: nv-82 completa: `nadie` vacía y `null` todo; `amigos` solo para amigos; `todos` para cualquiera, con momentos `amigos` solo entre amigos. Pestaña cerrada = 200 vacía, nunca 404. En perfil ajeno y lista de amigos `planes` cuenta solo los `publico` (lo que se ve); en `/usuarios/yo`, todos.
- Error (CI): con caché en `GET /usuarios/yo` subió el costo en Redis de la lectura autenticada de referencia y fallaron 8 `TestPresupuestoRedis_*`. Corregido: `/usuarios/yo` cuenta directo en MongoDB (`contadores.Directo`); la caché queda para el perfil ajeno. Antes de cachear algo en una ruta, mirar si la usa un `TestPresupuestoRedis_*`.
- A evitar: un backtick que empieza con `/` en `docs/endpoints.md` (p. ej. `` `planes`/`resenas` ``) lo toma `check_endpoints` como ruta (`GET /`). Los scripts con `git rev-parse` no corren en un worktree montado: copiar el árbol sin `.git` y hacer `git init` dentro del contenedor.

### NV-79 — Insignias, puntos y nivel como la maqueta (2026-11-21)
- Estado: catálogo de la maqueta en `internal/insignias` (9 insignias; `querido` bloqueada hasta nv-83; las de nv-78 siguen en `insignias_usuarios` pero no se muestran ni suman). Bitácora `puntos_movimientos` con `ux_movimiento` `{usuario_id, motivo, ref_id}`; `usuarios.puntos` sube con `$inc` solo por movimiento nuevo; `nivel`, `nivel_numero` (campo nuevo) y `racha_semanas` se guardan al conciliar. `GET /usuarios/yo/insignias` agrega `nivel{numero, nombre, puntos, siguiente}` y `racha_semanas`; `GET /usuarios/yo` concilia antes (`account.WithConciliador`) y agrega `nivel_numero`. Tarea nocturna `conciliar_puntos` (lotes de 200 activas). ARCO exporta y borra `puntos_movimientos`. Sin rutas nuevas (257). **Índice nuevo: `ux_movimiento`; crearlo en Atlas (`make indexes`) antes del despliegue.**
- Decisión: referencias estables para que repetir o recrear no sume: reseña = su check-in (una por visita), plan = semana ISO y turno 1–5 (tope de 5 por semana con el mismo índice), registro = la persona sin `$inc` (los 50 de bienvenida ya están desde la creación de la cuenta). Postales se borran de verdad: borrar y crear otra postal sí suma (pasa por moderación).
- Decisión: nivel y racha se escriben con filtro `puntos = leído`; si otra conciliación sumó en medio, ella escribe el nivel correcto. Ver las insignias de otra persona (`GanadasDe`) no concilia sus puntos.
- A evitar: un negocio insertado a mano en pruebas necesita `slug` y `qr_checkin` únicos (`ux_slug`, `ux_qr_checkin`). `env.CreateUser` deja `puntos` en 0, no en 50: las pruebas leen la base antes de sumar.

### NV-82 — Privacidad social (2026-11-21)
- Estado: `usuarios.privacidad.social{actividad, compartir_resenas, compartir_planes, compartir_postales, en_sugerencias, solicitudes}` (`internal/usuarios/social.go`), parcial en `PATCH /usuarios/yo/privacidad`, completo en `GET /usuarios/yo` y ARCO. Efectos: perfil e insignias ajenas (`nadie`), momentos, postal y galería (`nadie` o `compartir_postales=false`: solo la autora), populares y amigos en el lugar (`compartir_planes`), sugerencias (`en_sugerencias`), `POST /amistades` con `origen` + `codigo`/`telefono` y 403 `solicitud_restringida`. Sin rutas nuevas.
- Decisión: todo campo ausente vale lo de por omisión y se lee con métodos (`ActivityLevel`, `SharesPostcards`…), nunca con los campos; en Mongo se filtra con `$ne: false`. `amigos` y `todos` aún no cambian la visibilidad de cada momento (llega con las pestañas de nv-81).
- Decisión: `searchProjection` trae `privacidad.social` para que cada módulo decida sin otra consulta; nunca sale en una respuesta. `apperr.WithCode` da un `codigo` propio sin cambiar el estado HTTP.
- A evitar: confiar en `origen`; se valida el código de amigo o el HMAC del teléfono. Editar archivos con Python en Windows sin `newline=''` los deja en CRLF.

### NV-78 — Insignias de las personas (2026-11-21)
- Estado: `internal/insignias` con 8 insignias calculadas al pedirlas (planes activos, reseñas publicadas, lugares distintos con check-in válido, amigos, postales listas); la fecha de la primera vez va en `insignias_usuarios` (`ux_insignia_usuario`). `GET /usuarios/yo/insignias` (ganadas y bloqueadas con avance) y `GET /personas/{id}/insignias` (solo ganadas, reglas de nv-70). ARCO exporta y borra.
- Decisión: sin eventos en cada módulo ni puntos o niveles; una insignia ganada no se pierde. `insignias` no importa módulos de negocio (ciclo personas, insignias, postales/amistades): constantes propias y `TestInsignias_ColeccionesIgualesALosModulos`.
- A evitar: un módulo nuevo va también en `scripts/routes/main.go` (su lista de módulos es propia) o `check_endpoints` no ve sus rutas.

### NV-77 — Descripción del perfil (2026-11-21)
- Estado: `usuarios.descripcion` (≤ 160, una línea) en `PATCH/GET /usuarios/yo`, exportación ARCO y `GET /personas/{id}`. Moderada con las reglas de nv-71 (`account.WithModeracion`): rechazada = 422 sin guardar; dudosa se guarda. Sin rutas nuevas.
- Decisión: visible para quien ve el perfil, no en búsquedas ni sugerencias; se quitan controles y marcas de dirección (suplantación de texto).
- A evitar: escribir marcas de dirección reales en el código de pruebas; gosec (G116) y staticcheck (ST1018) las marcan: usar escapes `‮`.

### Revisión de la maqueta y specs nv-79 a nv-88 (2026-11-21)
- Estado: 162 pantallas de Figma («Boceto 2») contra 257 rutas. Specs en Borrador, sin código: nv-79 insignias, puntos y nivel como la maqueta; nv-80 regla y vigencia del Sello; nv-81 perfil con contadores y pestañas; nv-82 privacidad social; nv-83 me gusta y comentarios; nv-84 planes de amigos, historias y votaciones pendientes; nv-85 filtros de Explorar; nv-86 notificaciones por categoría; nv-87 mensajes directos; nv-88 cupo por hora y día; nv-89 reservar todo el plan y permisos al compartir (ver/editar); nv-90 datos del negocio de la maqueta (experiencias, año, WhatsApp, redes).
- Orden sugerido: nv-82 (las demás la usan) → nv-79 → nv-81 → nv-83 → nv-84 → nv-86 → nv-85 → nv-80 → nv-87 → nv-88 → nv-89 → nv-90. Una a la vez (chocan en main.go, authtest, índices y Memoria).
- Fuera: menú (ya existe, nv-56), estado de cuenta, facturas, verificación de CLABE e Instagram (diferidos de A5); navegación paso a paso (la hace el mapa del teléfono).
- Decisión pendiente del revisor: regla del Sello (maqueta: 50 reseñas y 90 % de respuestas con vigencia; hoy: 20 en 90 días sin respuestas ni vigencia).

### CI: límite de tiempo de las suites (2026-11-21)
- Error: la suite de Integration tardaba ~625 s y `go test` corta a los 10 min de pruebas (sin contar el arranque de contenedores): con las pruebas de nv-76 se pasó y el CI dio `panic: test timed out`, sin ninguna prueba rota.
- Decisión: `-timeout 20m` en las cuatro suites con contenedor y el job `pipeline` de 30 a 45 min (hoy ~19 min). Si Integration se acerca a 20 min, partirla en dos jobs en vez de subir más el límite.

### NV-76 — Insignia del Sello (2026-11-21)
- Estado: `GET /negocios/{id}/sello/insignia` (dueño, Sello vigente; si no 404): JSON `{negocio_id, nombre, otorgado_en, anio, svg}` o el SVG con `formato=svg`. SVG armado en `internal/negocios/panel/insignia.go` con el nombre escapado (`html.EscapeString`) y recortado a 40 runas. 255 rutas.
- Decisión: SVG en el servidor (sin PNG); la CSP global `default-src 'none'` ya cubre la descarga, sin relajarla. El menú del negocio ya existía (nv-56): no se hizo spec nueva.
- A evitar: en Windows `critic-guardrails` y `check_endpoints` fallan en local por App Control (`go run`); córrelos dentro de `golang:1.27.3`.

### Rotación de secretos aplicada: control 14 (2026-11-20)
- Estado: `crear.sh` aplicó #134 y #135 (24 recursos, CloudTrail entregando a S3 y CloudWatch sin errores, 12 alarmas en OK). Primera rotación de `JWT_KEY`, `CURSOR_HMAC_KEY` y `DATA_KEYS` (llaves `k202611210211` y `k1`), ahora parámetros avanzados con aviso a 90 días. Puntaje 92,5 %.
- Error a evitar: en Git Bash `openssl rand -base64` termina en `
`; quitar solo `
` dejó un `
` en los tres secretos y partió `DATA_KEYS` en el `.env` (la API de la b no reinició; las dos siguieron sanas con lo anterior). Se limpiaron los parámetros, se reinició la API en las dos y el script ahora quita `
`, rechaza valores con saltos y pasa rutas de Windows (`cygpath -m`) a python y aws.
- Lección: probar un script que escribe secretos con un parámetro de prueba antes de los reales; y reiniciar con `--env-file imagen.env`.

### Alertas de seguridad y CloudTrail: control 18 (2026-11-20)
- Estado: filtros y alarmas de 401 (≥50/5 min), 423 (≥3) y 429 (≥100) en `observabilidad.tf`; `auditoria.tf` con CloudTrail multirregión, validación de archivos, S3 365 días y CloudWatch `/wherever/dev/cloudtrail` con alarmas de cambios de IAM y uso de root; logs a 90 días. Política nueva `iam/wherever-dev-deployer-auditoria.json` y `EnviarEventosDeAuditoria` en el boundary. Plan: 21 nuevos, 2 cambios. Puntaje 90 % al aplicarlo.
- Decisión: sin KMS ni Object Lock (costo y destruir.sh); la validación de archivos de CloudTrail detecta ediciones. 12 métricas: 2 sobre las 10 gratis.

### Pruebas que faltaban según la auditoría (2026-11-20)
- Estado: unitarias de `internal/sincronizacion` (DTOs, cursor firmado, 410 por cursor viejo, `failed`, `split`); `tests/security/auditoria_rutas_security_test.go` (11: sync pendientes, cerrar sesión, inicio, eventos públicos, autocompletar, configuración, `/ready`, docs y sondas); `tests/integration/moderacion_reglas_patch_test.go` (PATCH de reglas por HTTP). Ya no queda ruta sin prueba de integración o seguridad.
- Lección: las suites con Testcontainers sí corren en Windows dentro de `golang:1.27.3` con `--network host`, el socket de Docker y `TESTCONTAINERS_RYUK_DISABLED=true` (la pila usa `127.0.0.1` con puertos fijos; sin `--network host` no conecta). Sirve para correr solo las pruebas nuevas con `-run` antes del CI.
- A evitar: un negocio insertado a mano sin `horario_min` está cerrado y un plan con él se rechaza; el autocompletar busca en `nombre_normalizado`.

### Medición con IA real: nv-33 y nv-51 (2026-11-20)
- Estado: `docs/ml-evaluacion.md`. Semántica (nv-51, `gemini-embedding-2`, 30 frases ficticias): top-1 reglas 10/30, semántica 30/30, reglas + afinidad 30/30. Planes (nv-33, servidor con los 40 negocios de Tula): 18/20 por IA, 0 descartes, 0 × 429, p50 2,60 s, p95 3,13 s, ≈1 593 + 199 tokens por plan.
- Decisión: 4 cuentas `yahiresendiz34+medicion-ia-N@gmail.com` (alias del operador, para que Brevo no rebote) por el límite de 5 planes por hora; quedaron en `eliminacion_pendiente` (purga 2026-12-21).
- A evitar: «con niños» y «con mi perro» dan 422 porque los negocios del DENUE no traen esas etiquetas; etiquetarlos en el panel. Borrar el archivo de contraseñas de prueba solo después de confirmar el 202 de cada cuenta (el límite de login 5/5 min por IP hizo fallar la cuarta).

### Aviso de privacidad integral (2026-11-20)
- Estado: `docs/aviso-privacidad.md` con aviso integral y simplificado (LFPDPPP 2025). Encargados completos: AWS (servidores, S3, CloudFront, Rekognition), Atlas, Aura, Upstash, Gemini, Firebase Cloud Messaging, inicio con Google, Open-Meteo y Brevo; Stripe como transferencia. Fecha 20/11/2026, versión `2026-11`.
- Decisión: no se sube `AVISO_VERSION` (solo hay usuarios de prueba); se sube al publicar a usuarios reales, tras la revisión jurídica, que sigue pendiente.

### Gobierno de GitHub activo y Neo4j nuevo (2026-11-19)
- Estado: ruleset «Protect main» (PR + `pr-gate` obligatorios, sin force-push ni borrado, 0 aprobaciones), alertas de Dependabot y secret scanning activados por el operador; verificado con `gh api` salvo secret scanning (requiere `admin`). Puntaje **17,5/20 = 87,5 %**. Neo4j pasó a otra instancia Aura (`1f1f1070`): `make siembra` + `make reconstruir-grafo` y reinicio de la API.
- A evitar: reiniciar la API a mano sin `--env-file imagen.env` (intenta bajar `wherever-api:dev` y falla). Una URI de Aura copiada a mano trajo un espacio y una contraseña incompleta: cargarla desde el `.txt` que descarga Aura.

## Pendientes de decidir
- Proveedor del catálogo de lugares (Google Places, Foursquare u OSM): licencias.
- Proveedor del modelo de lenguaje (API o modelo local).
- ~~D-1: cuenta nueva por Google sin `fecha_nacimiento`~~ — resuelta el 2026-11-18: camino B de `specs/nv-72` (falta el visto bueno del dueño de A1 en el PR).
- ~~Proveedor de correo~~ — Brevo SMTP (2026-11-18); falta dominio propio para que no caiga en spam.
- ~~Firmas~~ — resuelto el 2026-11-19: Osmar Reséndiz aprobó la constitución 1.9.0 y las 67 specs que seguían en Borrador (nv-00…nv-75); cada una conserva su «Estado al firmar» con los pendientes que tenía.
- Zona horaria por ciudad (documento de backend) contra `America/Mexico_City` fija (Excel): la constitución toma la zona de la ciudad con ese valor por defecto.

## Mapa de fases
- `nv-00` = constitución, stack y gobernanza · `nv-01` = foundation/pipeline/salud · `nv-02` = molde DTO→validator→service · `nv-03` = puerta de calidad incremental (advisory). Módulos de negocio desde `nv-04`, empezando por auth (J1) y usuarios (A1); el resto sigue el orden de producto del documento de backend: planes (A4), grupos (J3), social (J2), lugares (A2) y luego lo demás.

## NV-91 — Verificación de correo con código (2026-11-25)
- Estado: rama `nv-91-codigo-verificacion`. El correo de verificación lleva un código de 6 dígitos en lugar del enlace `/verificar#token=` (abierto en la computadora caía en el servidor, no en la app). Spec en Borrador con evidencia.
- Decisión: `POST /auth/verificar-correo` `{codigo}` exige JWT (el registro ya devuelve tokens); el código solo identifica al usuario junto con su sesión. Ya verificado = 200 sin revisar el código.
- Decisión: código con `crypto/rand`, 15 min, guardado en `tokens_un_uso` como HMAC-SHA256 de `id del documento + código` con una llave derivada de `JWT_SECRET` (etiqueta `wherever/codigo-correo/v1`). Porqué: un SHA-256 simple de 10⁶ valores se invierte al instante; el id evita choques en `ux_token_hash`. Sin variables ni índices nuevos.
- Decisión: cada intento suma `intentos` con `FindOneAndUpdate` **antes** de comparar; del 6.º en adelante = 423 aunque el código sea correcto. Reenvío: llave propia `rate:auth_reenviar:{ip}` (10/min), 60 s y 10 códigos por 24 h por usuario (`TokenAtRank` sobre `ix_usuario_tipo`). Pedir otro invalida el anterior.
- Decisión D-1: restablecer la contraseña sigue con enlace. Porqué: es pública y abre sesión; un código de 6 dígitos sin sesión daría la cuenta completa al adivinarlo. **Revisada en nv-94**: pasa a código con tope más bajo.
- A evitar: un código de 6 dígitos puede aparecer por azar en un log (ids, duraciones): no lo uses como cadena en `NotContains` sobre logs.
- Pendiente: la app móvil cambia «Revisa tu correo» por el campo de 6 dígitos y «Reenviar código». Los enlaces de verificación ya enviados dejan de servir al desplegar.

## NV-92 — Corazón de favorito en las tarjetas (2026-11-25)
- Estado: rama `nv-92-es-favorito`. `es_favorito` en las tarjetas de `GET /lugares`, `GET /recomendaciones` y `GET /inicio`. Sin rutas, índices ni variables nuevas (285 rutas). Spec en Borrador con evidencia.
- Decisión D-2: sin sesión el campo se omite (`*bool` con `omitempty`), como `amigos_fueron`; con sesión siempre `true`/`false`. `GET /inicio` con la cuenta no activa sigue como sin sesión (nv-25).
- Decisión D-1: fuera `GET /lugares/mapa` (pines, no tarjetas; la ruta más llamada) y `GET /planes/populares` (planes, no lugares, y respuesta pública con `Cache-Control: public`).
- Decisión: una consulta por respuesta, `favoritos.Repository.MarkedPlaces` con `$in` sobre los ids de la página (prefijo de `ux_favorito`). negocios no importa favoritos (favoritos ya importa negocios): interfaz `negocios.Favorites` + `Marks`, conectada con `WithFavorites` en negocios y recomendaciones (`main.go`, `authtest`).
- A evitar: un campo nuevo en `PlaceItem` aparecería en búsquedas, recientes, grupos y planes; las tarjetas con corazón son `ExploreItem` y `recomendaciones.Card`.

## NV-93 — Lista de cobros del negocio (2026-11-25)
- Estado: rama `nv-93-cobros-negocio`. `GET /negocios/{id}/cobros` lista los pagos del negocio (cursor firmado, `desde`/`hasta`/`estado`) con el desglose de `DesgloseDe`, marca y últimos 4 de la tarjeta, semana de liquidación y `totales` del rango. Spec en Borrador con evidencia.
- Decisión: orden por `creado_en` y `_id` (desempate); el cursor firma el negocio y los filtros. Índice nuevo `ix_pago_negocio` (`negocio_id`, `creado_en` -1, `_id` -1): crearlo en Atlas con `scripts/indexes`, o `/ready` da 503.
- Decisión: los filtros de fecha van sobre la fecha del cobro (`creado_en`), en días de la Ciudad de México y ambos incluidos; los totales suman solo `aprobado`, `reembolsado_parcial` y `reembolsado`, en todo el rango (una consulta con proyección de montos).
- Decisión D-1: sin nombre ni id de quien pagó ni ids de Stripe; el panel cruza con la reserva por `reserva_id`.
- A evitar: en `docs/endpoints.md` no escribas `` `desde`/`hasta` ``: `check_endpoints.sh` toma `` `/` `` como una ruta.

## NV-94 — Restablecer la contraseña con código (2026-11-26)
- Estado: rama `nv-94-codigo-restablecer`. `POST /auth/recuperar` manda un código de 6 dígitos (15 min) en lugar del enlace `/restablecer#token=`, que abierto en la computadora caía en el servidor. `POST /auth/restablecer` pide `{correo, codigo, password_nuevo}`. Spec en Borrador con evidencia.
- Decisión: reusa el código de nv-91 (`checkCode`, `sendCode`, `codeWait` por tipo): HMAC con el id del documento, intentos atómicos antes de comparar, 6.º intento = 423, pedir otro invalida el anterior. Sin rutas, índices ni variables nuevas.
- Decisión D-1 (revisa la de nv-91): tope de 5 códigos en 24 h para restablecer (10 en verificación) = 25 intentos diarios por cuenta sobre 10⁶. Porqué: la ruta es pública y abre sesión. Un correo sin cuenta o que no puede entrar da el mismo 400 que un código incorrecto.
- Decisión: `UseToken` ahora falla si otra petición marcó el código primero (`ModifiedCount == 0` → 400): dos restablecer simultáneos con el código correcto no cambian la contraseña dos veces.
- Pendiente: la app cambia la pantalla de «Nueva contraseña» desde el enlace por correo + código + contraseña nueva. Los enlaces de restablecer ya enviados dejan de servir al desplegar.

## NV-95 — Webhook de Connect para activar los cobros (2026-11-29)
- Estado: rama `nv-95-webhook-connect`. Hallazgo al probar un anticipo contra el servidor: la cuenta Express del negocio quedó activa en Stripe, pero `cobros.estado` siguió `pendiente`. El endpoint de Stripe solo tenía `payment_intent.succeeded`, `payment_intent.payment_failed` y `charge.refunded`, y no era de Connect. Stripe manda `account.updated` de las cuentas conectadas solo a un endpoint de **Connect**, que tiene su propio secreto de firma. Spec en Borrador con evidencia.
- Decisión: `STRIPE_CONNECT_WEBHOOK_SECRET` (SSM `/wherever/dev/STRIPE_CONNECT_WEBHOOK_SECRET`, la carga `deploy-env.sh` por ruta); `VerificarFirma` acepta la firma de cualquiera de los dos secretos. Misma ruta `/api/v1/webhooks/stripe`, sin rutas ni índices nuevos.
- Operación: en Stripe (modo prueba) un segundo endpoint con «escuchar eventos de cuentas conectadas» y `account.updated` hacia la misma URL; su secreto va directo a SSM sin imprimirse.
- A evitar: probar Connect solo con el doble de Stripe no revela este hueco: el doble firma todo con un secreto. Al dar de alta webhooks, revisa los eventos de cuentas conectadas.

## NV-96 — Configuración de reservas en «Mis negocios» (2026-12-01)
- Estado: rama `nv-96-mios-reservas-config` (issue #164). `NegocioResponse` lleva `reservas_config` (null si no se ha guardado), así que `GET /negocios/mios` la devuelve. Spec en Borrador con evidencia.
- Porqué: `PUT /negocios/{id}/reservas-config` pide el objeto completo y el dueño no tenía cómo leerlo; la app mandaba valores por defecto y borraba la configuración guardada.
- A evitar: una ruta `PUT` completa necesita su lectura para el mismo actor; revisar que exista antes de cerrar una spec de edición.
- Prueba en el servidor (2026-12-01): con el webhook de Connect (nv-95) Cafe Madero pasó a `cobros: activo`; anticipo de $100, reserva `W6N8PG` de QA B y pago con `pm_card_visa`: Stripe `succeeded`, el webhook dejó el pago `aprobado` y aparece en `GET /negocios/{id}/cobros` (neto $90). La reserva queda `pendiente` porque Cafe Madero confirma a mano.


## NV-97 — `plan_id` de los momentos para quien puede abrir el plan (2026-12-01)
- Estado: rama `nv-97-plan-id-momentos`. Antes `plan_id` solo lo veía la autora; la app no podía abrir el plan desde el momento de otra persona (29_PlanAmigo, 14_MeApunto). Spec en Borrador con evidencia.
- Decisión: `plan_id` va si quien mira puede abrir el plan con las reglas de `GET /planes/{id}`: es la autora o el dueño, el plan es `publico` sin bloqueo con su dueño, es `amigos` y son amistad aceptada, o está confirmada en su grupo. Porqué: un id que lleva a un 404 no sirve y deja ver que el momento venía de un plan privado.
- Decisión: plan borrado o error de lectura = sin `plan_id` (no tumba el feed). Dentro de una página la respuesta se recuerda por plan. Sin rutas, índices ni formas nuevas.
- A evitar: si cambian las reglas de lectura de `planes.Service.Get`, cambia también `planAbierto` en `internal/postales/momentos.go`.

## NV-98 — Estado de cobros y regreso del registro de Stripe (2026-12-01)
- Estado: rama `nv-98-cobros-estado-regreso`. Hallazgos al revisar Stripe en la app: 57_NegCobros lee `cobros.estado` de `GET /negocios/mios`, pero ninguna respuesta lo traía, así que «Conectar cobros» salía siempre (Cafe Madero ya estaba `activo`). Y el registro de Stripe regresaba a `{APP_LINK_BASE}/negocios/{id}/cobros?resultado=…`, que en el servidor daba 404. Spec en Borrador con evidencia.
- Decisión: `cobros{estado}` en la respuesta del negocio del alta (null si nunca se conectaron), nunca `stripe_account_id`. `return_url`/`refresh_url` = `GET /api/v1/cobros/regreso?resultado=listo|reintentar`, página HTML pública sin datos ni estilos (la CSP global es `default-src 'none'`). Porqué bajo `/api/v1`: los módulos solo registran rutas ahí y la app no tiene App Links.
- A evitar: una URL que se le da a Stripe o a un correo debe tener una ruta que la atienda; pruébala contra el servidor (`curl`), no solo en el doble.
- Pendiente (app): pantalla de pago del anticipo (`POST /reservas/{id}/pago` + PaymentSheet + `GET /pagos/{id}/estado`). Sin ella, toda reserva con anticipo queda `bloqueada` y expira.

## NV-99 — Página del enlace de «Exportar mis datos» (2026-12-01)
- Estado: rama `claude/nv-99-pagina-exportacion-92a0d3`. El correo de la exportación llevaba a `{APP_LINK_BASE}/exportacion#token=…`, que en el servidor daba 404. Ahora va a `GET /api/v1/usuarios/exportaciones/pagina` (`mailer.ExportPagePath`). Spec en Borrador con evidencia.
- Decisión: la página canjea el token con un script (el fragmento no llega al servidor) y solo al tocar «Descargar mis datos». Porqué: un precargador de enlaces del correo gastaría el token de un solo uso.
- Decisión: CSP propia con `middleware.PageCSP(script, estilo)`, que calcula los hashes del contenido embebido; el handler la pone sobre la estricta. Porqué: sin `unsafe-inline` ni CDN, y el hash no se desfasa al editar el script.
- Decisión: compresión sin cambios. La página no lleva el token y el `POST` de descarga nunca estuvo excluido: devuelve datos personales, pero no refleja nada que controle un tercero (BREACH lo necesita).
- A evitar: si editas el script o el estilo de `export_page.go`, no copies el hash a mano; si agregas otra página con script, usa `PageCSP`. Los enlaces enviados antes del despliegue siguen apuntando a `/exportacion`.

## NV-100 — Gemini sin texto y vectores de negocios aprobados desde la app (2026-12-01)
- Estado: rama `nv-100-ia-vectores`. Dos fallas del ML vistas en el servidor. Spec en Borrador con evidencia.
- Falla 1: `(*Gemini).armar` siempre mandaba la parte del usuario; vacía viajaba como `{}` (omitempty) y Gemini daba 400 `required oneof field 'data'`. Rompía el consejo del día (todos `fuente: reglas`), el título de cupón sin descripción y la respuesta a una reseña sin comentario. Ahora el contexto y el texto solo entran si traen algo; sin ninguno va «Sin datos adicionales.». La huella de la caché no cambia.
- Decisión: sugerir título de cupón con una falla de la IA que no sea tope ni límite global responde 200 con un título de plantilla (tipo y valor); tope, límite global y sin IA siguen en 503 como dice nv-61. Reseñas conserva su 503. Esos 503 van con `apperr.Error.Expected` (`AsExpected()`): el manejador los registra como WARN. Porqué: la alarma `Errores` de CloudWatch cuenta `level` ERROR y un 503 previsto por la spec no es una falla.
- Falla 2: el vector (nv-50) solo se calculaba al importar. `Recalculador.RefrescarNegocio` pone al día uno solo (a lo más una llamada; ninguna si la versión no cambió; lo borra si no es visible). Lo llaman `negocios.Service.RefrescarVector` (plazo propio de 10 s, sin la cancelación de la petición, falla = WARN `vector_sin_actualizar`) desde aprobar, aprobar cambios, editar descripción o giro, pausar, reanudar, dar de baja y ARCO.
- Pendiente (operación): tras desplegar, correr una vez el recálculo en el servidor para «Cafe Prueba QA».
- A evitar: un campo con `omitempty` dentro de un `oneof` del proveedor no se omite, se manda vacío; prueba el cuerpo serializado, no la estructura. Y un dato que alimenta un índice derivado (vectores) se refresca en cada ruta que lo cambia, no solo en la importación.

## NV-101 — CLABE que no llega a Stripe y moderación de texto sin IA (2026-12-01)
- Estado: rama `claude/nv-101-clabe-moderacion-71abc0`. Hallazgos de 7 días de logs: `cuenta_stripe_fallo` en cada conexión (Stripe responde `oauth_not_supported`) y «moderación sin resultado» en eventos, perfil, reportes y mensajes directos. Spec en Borrador con evidencia.
- Decisión: se quitó completo el registro de la CLABE como cuenta externa (`CreateExternalAccount`, `RegistrarCuenta`, `WithCLABEs`, `WithDeposito`). Porqué: en Express la plataforma no puede crear cuentas externas; el banco lo captura el negocio en el registro de Stripe. La CLABE sigue cifrada y enmascarada (`cuenta_deposito`, estado `sin_verificar`).
- Decisión: eventos, descripción del perfil y reportes moderan con `NewTextoIA(guardia)` en `iaClientes.conectar`; sin guardia, como antes. Cada uno gasta una llamada de `IA_LIMITE_MIN`/`IA_LIMITE_DIA`.
- Decisión: mensajes directos con `moderacion.NewSoloReglas`: lo que pasa las reglas se aprueba sin `Falla` ni `WARN`. `New(nil, nil, …)` sigue significando «sin modelo = en revisión».
- A evitar: antes de llamar una API de Stripe Connect, comprueba que el tipo de cuenta la admite (Express no deja a la plataforma tocar cuentas externas); el doble acepta lo que Stripe rechaza.

## NV-102 — Rutas paso a paso con OpenRouteService (2026-12-01)
- Estado: rama `claude/nv-102-rutas-db0eb4`. `GET /api/v1/geo/ruta?desde=lat,lng&hasta=lat,lng&modo=` para las pantallas 65 «Cómo llegar» y 66 «Navegación»; módulo `internal/rutas` y doble `internal/testutil/rutastest`. Spec en Borrador con evidencia.
- Decisión: el backend llama a ORS (opción 1 del equipo de la app) con la llave en `Authorization`. Porqué: la llave no viaja en el APK.
- Decisión: `geometria` como lista de `[lat, lng]`, no polilínea codificada. Porqué: osmdroid la dibuja directo (`Polyline.setPoints`) y no trae decodificador.
- Decisión: `transporte_publico`, sin llave, ORS caído/lento/429 o tope = 200 `fuente: estimada` (línea recta × 1,3, velocidades de los planes, `pasos: []`, geometría de los dos extremos); nunca 5xx.
- Decisión: caché (1 h, llave a 4 decimales) y tope diario (`ORS_LIMITE_DIA`, 800 por instancia = 80 % con dos) en memoria por instancia. Porqué: en Redis serían 3 comandos más por ruta sin caché sobre la cuota de Upstash, y pasarse de ORS no cuesta: da 429 y se estima.
- Pendiente (operación): crear la cuenta de ORS y cargar `/wherever/dev/ORS_API_KEY` (SecureString); se toma al reiniciar la API. Sin ella todo sale estimado.
- A evitar (nv-103): si ORS vuelve a dar `fuente: estimada` con la llave cargada, mira `motivo` y `estado` del `WARN` `ruta_estimada`; un 410 es un dominio retirado, no la llave.
- A evitar: no uses `/geo/direcciones` para rutas (reservada para buscar domicilios). Si una ruta nueva usa ORS, comparte este `rutas.Servicio`: el tope diario es por instancia, no por módulo.

## NV-103 — Dominio nuevo de OpenRouteService (2026-12-02)
- Estado: rama `nv-103-ors-heigit`. `rutas.ORSURL` pasa a `https://api.heigit.org/openrouteservice`; spec en Borrador con evidencia.
- Causa: con la llave cargada, las rutas salían estimadas (`WARN ruta_estimada`, `motivo: proveedor`, `estado: 410`). HeiGIT retiró `api.openrouteservice.org` el 2026-11-24.
- Decisión: mitigar primero sin desplegar con `/wherever/dev/ORS_API_URL` en SSM (el servidor es `staging`, donde se acepta). Porqué: dejaba las rutas reales el mismo día; con nv-103 desplegada el parámetro sobra.
- A evitar: cargar un parámetro en SSM desde Git Bash sin `MSYS_NO_PATHCONV=1`; la ruta `/wherever/...` se reescribe a `C:/Program Files/Git/...` y AWS responde AccessDenied aunque la política lo permita.

## NV-104 — Borrado de cuenta inmediato y «usuario no encontrado» (2026-12-02)
- Estado: rama `nv-104-borrado-instantaneo`. `DELETE /usuarios/yo` responde 204 y borra en el momento; sin `cancelar-eliminacion` ni `ARCO_DIAS_GRACIA`; spec en Borrador con evidencia.
- Decisión: marcar primero (`eliminacion_pendiente`, `eliminar_en = ahora`), luego cerrar sesiones y correr los `Purger`; el documento de `usuarios` va con `Registry.RegisterLast` y solo se borra si todo lo demás salió bien. Porqué: antes `account.Privacy` estaba a media lista y los Purger registrados después no se reintentaban si fallaban; ahora la marca queda y el trabajo nocturno reintenta. La respuesta es 204 aunque falle algo (log `evento: borrado_incompleto`).
- Decisión: comerciante con reservas activas por delante = 409 `reservas_futuras`, la misma regla de `DELETE /negocios/{id}`. La cuenta Express de Stripe no se cierra (Stripe sigue pagando el saldo). Porqué: había precedente y no deja clientes con reserva confirmada en un negocio que desaparece.
- Decisión: autor de lo conservado = `NombreAnonimo` («Usuario de Wherever») sin id ni foto en chat de grupo y `otro` de directos; reseñas ya lo hacían. El 404 del perfil ya era uniforme porque todo pide `estado: activo`.
- A evitar: un `Purger` nuevo se registra con `RegisterPurger`, nunca después del documento del usuario; solo `account.Privacy` va con `RegisterLast`.
- A evitar: las cuentas de medición en `eliminacion_pendiente` (purga 2026-12-21) se borran al vencer, como antes; no hay que cancelarlas.

## NV-105 — Alta de negocio sin revisión del administrador (2026-12-03)
- Estado: rama `nv-105-alta-sin-revision`. Pedido de Osmar: quitar la validación del administrador. `POST /negocios/{id}/publicar` deja el negocio `aprobado` al momento y `PATCH /negocios/{id}` aplica nombre, dirección, ubicación y datos de nv-90 sin `cambios_pendientes`. Fuera `enviar-revision`, `GET /admin/negocios` y `PATCH /admin/negocios/{id}/revision` (286 rutas). Spec en Borrador con evidencia.
- Decisión D-1: la ruta se renombra a `publicar`. Porqué: la app cambia de todos modos (sobra «En revisión») y dos rutas serían código muerto. Hasta que la app se actualice, su envío da 404.
- Decisión D-2: `verificado` queda en `false` al publicar; significaba que un administrador revisó los documentos.
- Decisión: nombre y descripción pasan por las palabras bloqueadas (`negocios.RevisarTextos`) al publicar y al editar; antes el filtro era el administrador. Las fotos ya llegan moderadas (nv-45).
- Se quedan: lectura auditada del expediente, importar, Sello y `/admin/moderacion`. `negocio_revisado` queda solo para el Sello.
- Operación: tras desplegar, `go run ./scripts/publicar-pendientes` (cuenta) y `-aplicar` (publica los `en_revision`, aplica `cambios_pendientes`, programa el borrado de la INE y borra `ix_revision`); luego `go run ./scripts/recalcular-embeddings`.
- Pendiente: ningún administrador puede despublicar un negocio ajeno (los reportes de nv-67 solo se marcan corregidos o descartados); si hace falta, otra spec. La app cambia a `publicar`, quita «En revisión» y deja de leer `cambios_pendientes`.
- A evitar: un helper de prueba que crea un negocio «aprobado» se llama `AltaPublicada`; para uno no visible usa `AltaCompleta` (borrador en el paso 6).

## NV-106 — Favorito abierto, momento propio desde el perfil y moderación de texto estable (2026-12-04)
- Estado: rama `nv-106-favorito-postal-moderacion`. Tres hallazgos de la prueba en teléfono contra staging. Spec en Borrador con evidencia; el diseño del aviso (D-1 a D-4) lo valida Osmar.
- Diagnóstico con CloudWatch (`/wherever/dev/api`, us-east-2): no había 404 indebido de `GET /postales/{id}` ni de `GET /momentos/{id}` para el dueño (los 404 fueron tras `DELETE` o sin sesión). Lo que faltaba era el enlace: la postal no traía `momento_id` y la app intentaba `GET /personas/{id propio}/momentos`, que da 404 por NV-70. Moderación: temperatura 0.2, sin caché (la moderación llama a `ia.GenerarValidado` directo, no a la guardia) y `503 UNAVAILABLE` de Gemini (7 en 14 días) que dejaba el texto en revisión donde con modelo daba 422.
- Decisión: `momento_id` solo al dueño en `GET /postales` y `GET /postales/{id}`; `/personas` con la cuenta propia sigue 404.
- Decisión: moderación con `Peticion.Determinista` (temperatura 0), puntajes en `cache:ia:{huella}` 7 días (`TextoIA.WithCache`), un reintento ante 502/503 (`ia.ErrSaturado`) y `WARN` `evento: moderacion_sin_modelo` con `motivo` y `veredicto` (sin `estado`, que cuenta el filtro `Peticiones`). Sin modelo y sin caché sigue en revisión (fail-closed).
- Decisión: aviso `favorito_abierto` como tarea del barrido de nv-86 (cada 5 min), transición cerrado→abierto en los últimos 10 min de `horario_min`, 07:00–21:59, reserva por negocio y día en `notificaciones_agrupadas` (no Redis) y tope de 3 al día (`Agrupador.OnceTope`); interruptor `favoritos_abiertos` (ausente = encendido); en horario silencioso no se guarda. Sin índice nuevo (uno nuevo pondría `/ready` en 503 hasta `make indexes`).
- Pendiente (app): abrir `MomentRoute(momento_id)` desde Perfil → Publicaciones, no pedir `/personas` del momento propio, recargar la pestaña tras borrar, interruptor en Ajustes y el aviso → ficha del lugar.
- A evitar: diagnosticar un 404 «del backend» solo leyendo el código; los logs de petición de CloudWatch muestran la secuencia exacta (PATCH, login, GET) y qué ruta falló. Un campo `estado` en un log de aplicación entra al filtro `Peticiones`.
