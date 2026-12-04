# NV-106 — Favorito abierto, momento propio desde el perfil y moderación de texto estable

## 1. Objetivo
Tres hallazgos de la prueba de la app en teléfono contra staging (`https://d302bvc0018nfp.cloudfront.net`, 2026-12-04) que el equipo de la app marcó como del backend:

1. **No existe el aviso «tu lugar favorito abrió».** Hay `abierto_ahora` en favoritos (NV-54) y en la ficha (NV-21), pero ningún tipo de notificación ni disparador.
2. **Abrir el momento propio desde Perfil → Publicaciones no funciona.** La app llena la pestaña con `GET /postales` y quiere abrir el **momento** (comentarios y reacciones), pero la postal no trae `momento_id`, y `GET /personas/{id}/momentos` con la cuenta propia da 404 (Memoria de la app, «Hallazgos del teléfono de nv-83 y nv-84»).
3. **La moderación de texto da veredictos distintos para el mismo texto** (en revisión una vez, 422 otra).

**Depende de**: NV-21 (`horario_min`, `OpenAt`), NV-26/27/28 (Gemini y `ia.Guardia`), NV-40/41 (avisos y push), NV-42/43/71 (moderación y reglas), NV-54 (favoritos), NV-63 (postales y momentos), NV-70 (perfil de otra persona), NV-86 (barrido de avisos y aviso único), NV-101 (moderación de eventos, perfil y reportes).

### Diagnóstico (evidencia de staging)
- **Punto 2.** En 30 días de `/wherever/dev/api` (CloudWatch, us-east-2) el único `GET /postales/{id}` con 404 fue el 2026-11-22, 17 s después de `DELETE` de esa misma postal (la pestaña del perfil guarda las celdas y no recarga). `GET /momentos/{id}` del dueño respondió 200 aun con el momento en moderación; sus dos 404 fueron uno sin sesión (en el mismo segundo de un `POST /auth/login`) y otro después de `DELETE`. Al abrir el momento propio, la app pide `GET /personas/{id propio}` → 404 en cada intento: NV-70 excluye a la propia cuenta a propósito. El backend no tiene un 404 indebido; lo que falta es el **enlace** postal → momento. La matriz `PuedeVer` y `GET /postales/{id}` no cambian.
- **Punto 3.** Gemini se llamaba con `temperature: 0.2`, así que un texto cerca de 40/80 cambiaba de lado. Además, la moderación llama a `ia.GenerarValidado` directo (no `Guardia.GenerarValidado`): no pasa por la caché. Y cuando el modelo no responde el texto queda en revisión (fail-closed) en lugar de 422: en 14 días hubo 7 `moderación sin resultado` por `HTTP 503 UNAVAILABLE` de Gemini y 1 por tiempo; en la sesión del 2026-12-04 18:02–18:06 el mismo `PATCH /momentos/{id}` dio 422 tres veces (con modelo) y 200 tres veces (503 del modelo → en revisión). Los mensajes directos usan solo reglas (NV-87/NV-101) y no cambian.

## 2. Alcance / No-alcance
- **Dentro:** tipo de aviso `favorito_abierto`, su tarea en el barrido de NV-86 y el interruptor `notificaciones.favoritos_abiertos`; `momento_id` en la postal del dueño (`GET /postales` y `GET /postales/{id}`); moderación de texto con temperatura 0, caché de puntajes por huella del texto normalizado, un reintento ante 502/503 del proveedor y el registro `moderacion_sin_modelo`.
- **Fuera:** las pantallas de la app (botón del interruptor, abrir `MomentRoute` con `momento_id`, recargar la pestaña tras borrar); `GET /personas/{id}` y `/personas/{id}/momentos` con la cuenta propia (siguen 404 por NV-70: lo propio se lee con `/usuarios/yo` y `/postales`); la moderación de imágenes (Rekognition 40/80); los mensajes directos (solo reglas); los umbrales.

## 3. Contratos API
| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| GET | `/api/v1/postales` → cada postal suma `momento_id` (el id de su momento; ausente si no se publicó como momento) | JWT, dueño | global | 200/401/403/422 |
| GET | `/api/v1/postales/{id}` → al dueño también `momento_id`; a los demás nunca | JWT, dueño o con permiso | global | 200/401/404 |
| GET | `/api/v1/usuarios/yo` y PATCH `/api/v1/usuarios/yo/preferencias` → `notificaciones.favoritos_abiertos` (bool; ausente = encendido) | JWT, dueño | global | sin cambio |
| GET | `/api/v1/notificaciones` → nuevo tipo `favorito_abierto` con `datos{negocio_id}`; categoría `null` (solo en «todo») | JWT | global | sin cambio |

Las demás rutas de moderación (`POST/PATCH` de postales, momentos, reseñas, comentarios, eventos, reportes y perfil) conservan su contrato: lo que cambia es que el mismo texto da el mismo veredicto.

### Diseño del aviso «favorito abierto» (alcance nuevo, lo valida Osmar)
1. **Disparador (D-1):** una tarea más del barrido de NV-86 (`notificaciones.Barrido`, cada 5 min en cada instancia). Busca negocios visibles (`aprobado`, sin pausa ni baja) con una ventana de `horario_min` cuyo `desde` cae en `(ahora − 10 min, ahora]` en hora de México **y** que estaban cerrados el minuto anterior a esa apertura. Así no avisa a un negocio de 24 h ni la segunda ventana contigua (13:00–17:00 y 17:00–22:00). 10 min = dos barridos: si uno falla, el siguiente lo alcanza.
2. **A quién:** a quienes tienen ese negocio en favoritos (`favoritos`, `ix_objetivo`). Con el interruptor apagado no se guarda ni suena; en horario silencioso tampoco (pasado el momento ya no sirve, como `hora_de_salir`).
3. **Una vez por día (D-2):** reserva en `notificaciones_agrupadas` (el `Agrupador.Once` de NV-86) con la llave `favorito_abierto:negocio:{id}:{AAAA-MM-DD}`; el día es el de México. Porqué MongoDB y no Redis: es el patrón de los demás avisos programados, vale entre las dos instancias y no gasta comandos de Upstash (500 000 al mes).
4. **Tope (D-3):** a lo más 3 avisos `favorito_abierto` por persona y día (reservas `favorito_abierto:dia:{fecha}:{1..3}`); el cuarto favorito que abre ese día no avisa. Porqué: una persona con muchos favoritos que abren a las 9:00 recibiría una ráfaga.
5. **Horario:** solo de 07:00 a 21:59 de México; un negocio que abre de madrugada no avisa.
6. **Interruptor (D-4):** `preferencias.notificaciones.favoritos_abiertos`, `*bool` como `social`: ausente = encendido. Porqué encendido: es un aviso que la persona pidió al marcar el favorito; se apaga en Ajustes.
7. **Contenido:** solo `negocio_id` (la app pide el nombre con `GET /lugares/{id}`); sin datos de la persona. Push por el canal general.
8. **Cotas por corrida:** hasta 200 negocios que abren y 2 000 favoritos por corrida; lo que no alcance, lo toma el barrido siguiente dentro de los 10 min.

### Moderación determinista (D-5)
1. `ia.Peticion.Determinista` pide `temperature: 0` a Gemini; la moderación de texto lo usa. El resto de la IA (asistente, consejos, cupones, reseñas) sigue en 0.2.
2. **Caché de puntajes:** los cinco puntajes del modelo se guardan en Redis `cache:ia:{huella}` (la huella de NV-27: modelo, instrucciones, esquema y texto anonimizado en minúsculas con espacios colapsados) por **7 días**. El mismo texto normalizado lee la caché y no llama al modelo ni gasta cuota. Las reglas locales (palabras bloqueadas, datos personales) y los umbrales se aplican cada vez sobre esos puntajes, así que un cambio de reglas vale al momento. Sin Redis se llama al modelo (la caché no cierra, NV-28).
3. **Reintento:** un 502 o 503 del proveedor (`ia.ErrSaturado`) se reintenta una vez tras 500 ms, dentro del plazo de la petición; un 429, un plazo vencido o el tope no se reintentan.
4. **Registro:** si el texto se decide sin modelo, el moderador escribe `WARN` `msg: "moderación sin modelo"` con `evento: moderacion_sin_modelo`, `parte`, `motivo` (`tope`, `gasto_desconocido`, `limite_global`, `limite_desconocido`, `limite_proveedor`, `tiempo`, `proveedor_saturado`, `proveedor`, `invalida`, `bloqueada`, `sin_servicio`, `texto_largo`) y `veredicto` (lo que quedó: `cuarentena` o `rechazado`). Nunca el texto. Sustituye a «moderación sin resultado» para el texto; la imagen conserva su mensaje. Sin el campo `estado` (lo usa el filtro `Peticiones` de CloudWatch).
5. Sin modelo y sin caché el texto sigue quedando en revisión: fail-closed (NV-42). La caché reduce esos casos a la primera vez que se ve un texto.

## 4. Modelo de datos
- `usuarios.preferencias.notificaciones.favoritos_abiertos` (bool, opcional; ausente = encendido). Sin migración.
- `notificaciones.tipo = favorito_abierto`, `datos{negocio_id}`; retención de 90 días como los demás.
- `notificaciones_agrupadas`: llaves nuevas de la tarea (vida `OnceKeep`).
- Redis: `cache:ia:{huella}` de moderación con TTL de 7 días (llave `cache:{entidad}:{id}` de la constitución §6). Costo: un `GET` por texto moderado más un `SET` cuando llama al modelo.
- Sin índices nuevos: favoritos usa `ix_objetivo`; la consulta de aperturas recorre `negocios` visibles con `$elemMatch` sobre `horario_min` cada 5 min (la colección es chica; un índice nuevo pondría `/ready` en 503 hasta correr `make indexes`).

## 5. Seguridad
- El aviso solo lleva `negocio_id` y llega solo a quien marcó el favorito; respeta interruptor y horario silencioso. No revela quién más lo tiene en favoritos.
- `momento_id` sale solo al dueño de la postal (igual que `imagen_id` y `plan_id`); para los demás la postal no cambia.
- La caché de moderación guarda solo los puntajes, nunca el texto (la llave es un SHA-256). Un texto en caché con puntaje de rechazo se rechaza sin llamar al modelo.
- El reintento no se vuelve un bucle: uno solo y dentro del plazo de la petición; cada intento cuenta en el tope y el límite global de la guardia.

## 6. Tests / Gates
- **Unit:** `internal/negocios/horario_test.go` (`TestAbreEntre_TransicionACerradoAbierto`: apertura dentro de la ventana, 24 h, ventanas contiguas, cruce de medianoche, fuera de ventana); `internal/favoritos/avisos_test.go` (`TestAvisoAbierto_HorarioDeAviso`, `TestAvisoAbierto_LlavesPorDia`); `internal/notificaciones/categoria_test.go` (`TestSwitch_FavoritosAbiertos`: apagado no se guarda; horario silencioso no se guarda); `internal/ia/gemini_test.go` (`TestGemini_DeterministaPideTemperaturaCero`, `TestGemini_503EsSaturado`); `internal/moderacion/determinista_test.go` (`TestTextoIA_CacheMismoVeredicto`, `TestTextoIA_ReintentaSaturado`, `TestTextoIA_SinRedisLlamaAlModelo`, `TestModerador_RegistraSinModelo`: `evento`, `motivo`, `veredicto` y sin texto).
- **Integration:** `tests/integration/favorito_abierto_test.go` (`TestFavoritoAbierto_AvisaUnaVezPorDia`: avisa al abrir, no repite en el siguiente barrido ni en la otra instancia, interruptor apagado no guarda, negocio de 24 h y pausado no avisan, tope de 3); `tests/integration/postales_momento_id_test.go` (`TestPostales_MomentoIDDelDueno`: postal publicada como momento, editada y con imagen en revisión → el dueño ve 200 y `momento_id` en la lista y el detalle; `GET /momentos/{momento_id}` 200; otra persona no ve `momento_id`; borrada = 404); `tests/integration/moderacion_determinista_test.go` (`TestModeracion_MismoTextoMismoVeredicto`: doble de Gemini que cambia de puntaje en cada llamada y da 503 después: el segundo `PATCH` con el mismo texto da el mismo 422 sin llamar al modelo).
- **Contract:** `usuarios/{yo,yo_patch,preferencias,exportacion_descargar}_200` con `notificaciones.favoritos_abiertos`. Postales no tiene capturas de contrato: `momento_id` lo cubre Integration.

## 7. Plan de entrega
- Al fusionar, el despliegue llega solo a las dos instancias. Sin variables, índices ni migraciones.
- **App móvil:** (1) Perfil → Publicaciones: si la postal trae `momento_id`, abrir `MomentRoute(momento_id)`; si no lo trae, `PostcardRoute(id)`; (2) no pedir `GET /personas/{id}` cuando el momento es propio (usar `/usuarios/yo`); (3) recargar la pestaña de publicaciones al volver de borrar; (4) interruptor «Mis favoritos abren» en Ajustes → Notificaciones (`favoritos_abiertos`) y el aviso `favorito_abierto` → ficha del lugar; (5) el 422 del texto ya es estable: el mismo texto da el mismo motivo.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-04). El diseño del aviso (§3, D-1 a D-4) es alcance nuevo: lo valida Osmar Reséndiz antes de fusionar.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
