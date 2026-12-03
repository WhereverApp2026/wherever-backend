# NV-105 — Alta de negocio sin revisión del administrador

## 1. Objetivo
Osmar pidió quitar la validación de un negocio por un administrador del backend. Hoy (NV-55) el alta queda `en_revision` hasta que un administrador la aprueba o la rechaza, y (NV-56, NV-90) el nombre, la dirección, la ubicación y los datos de la maqueta de un negocio ya publicado esperan en `cambios_pendientes` a que un administrador los aplique. Con esta spec el comerciante publica su negocio al completar el alta, y sus cambios se aplican al momento. **Depende de**: NV-55 (alta y expediente), NV-56 (panel y Sello), NV-90 (datos del negocio), NV-43 (palabras bloqueadas), NV-45 (moderación de fotos), NV-100 (vector al publicar). Sigue el patrón de NV-104: se quita una espera o una aprobación y se avisa a la app móvil.

## 2. Alcance / No-alcance
- **Dentro:** `POST /negocios/{id}/publicar` en lugar de `enviar-revision`; sin estado `en_revision` para altas nuevas; cambios del perfil aplicados al momento; retiro de `GET /admin/negocios` (cola) y `PATCH /admin/negocios/{id}/revision`, con su código, pruebas e índice `ix_revision`; palabras bloqueadas en nombre y descripción; migración idempotente de lo que ya esperaba (`scripts/publicar-pendientes`).
- **Fuera:** `GET /admin/negocios/{id}/documentos/{tipo}` (lectura auditada del expediente, no aprueba nada), `POST /admin/negocios/importar` y `PUT /admin/negocios/{id}/sello` se quedan; `/admin/moderacion` (NV-43) se queda; la moderación de fotos (NV-45) y de texto no cambia, salvo que ahora también revisa nombre y descripción; las pantallas de la app.

## 3. Contratos API
| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| POST | `/api/v1/negocios/{id}/publicar` → el negocio `aprobado` y visible al momento, `paso_alta: 6`, `revision.enviado_en` = `revision.revisado_en` = la hora de publicar; 422 con lo que falta (pasos 1–5, ≥ 3 fotos, INE y comprobante vigentes, consentimiento) o con `nombre` o `descripcion` si traen palabras bloqueadas; revisor caído = 503; ya publicado = 409 `alta_cerrada` | JWT dueño | global | 200/401/403/404/409/422/503 |
| POST | `/api/v1/negocios/{id}/enviar-revision` → **se retira** (404) | — | — | — |
| GET | `/api/v1/admin/negocios` (cola) → **se retira** (404) | — | — | — |
| PATCH | `/api/v1/admin/negocios/{id}/revision` → **se retira** (404) | — | — | — |
| PATCH | `/api/v1/negocios/{id}` → todos los campos se aplican al momento (antes `nombre`, `direccion`, `ubicacion`, `experiencias`, `anio_apertura`, `whatsapp` y `redes` iban a `cambios_pendientes`); la respuesta ya no trae `cambios_pendientes`; nombre, descripción y redes con palabras bloqueadas = 422, revisor caído = 503 | JWT dueño | global | 200/400/401/403/404/409/422/503 |
| GET | `/api/v1/negocios/{id}/panel` → sin `cambios_pendientes` | JWT dueño | global | 200/401/403/404 |

Reglas:
1. **Decisión de la ruta (D-1):** se renombra a `publicar` en lugar de conservar `enviar-revision`. Porqué: el nombre viejo describe un paso que ya no existe, y la app tiene que cambiar de todos modos (la pantalla «En revisión» sobra). Mantener las dos rutas sería código muerto. La app y el servidor se despliegan por separado: hasta que la app use `publicar`, su botón de enviar da 404.
2. **Publicar** exige lo mismo que el envío a revisión (`Faltantes`), y además pasa nombre y descripción por las palabras bloqueadas de NV-43 (sin IA, sin cuota). Las fotos ya llegan moderadas: solo se aceptan imágenes `publicadas` de NV-45 (Rekognition al subirlas).
3. **Después de publicar**, como antes al aprobar: se programa el borrado de la INE y el comprobante a 90 días, se invalida la ficha y se calcula el vector (NV-100). Nada de esto cambia la respuesta. No se manda `negocio_revisado`: el dueño ya ve el resultado.
4. **`verificado` (D-2):** se queda en `false` al publicar. Porqué: significaba que un administrador revisó los documentos; sin revisión, ponerlo en `true` mentiría en la ficha. Los negocios aprobados antes conservan su `true`.
5. **Estados:** el alta pasa de `borrador` a `aprobado`. `en_revision` y `rechazado` solo quedan en negocios anteriores. Un `rechazado` sigue editable y se puede publicar; publicar borra `revision.motivo_rechazo`.
6. **Cambios del perfil:** `nombre` recalcula `nombre_normalizado` y no cambia el `slug`; se invalida la ficha y, si cambian nombre, descripción o giro, el vector.
7. **`negocio_revisado`** queda solo para el Sello (`sello_otorgado`, `sello_retirado`).

## 4. Modelo de datos
- `negocios.cambios_pendientes` deja de escribirse; la migración lo aplica y lo quita.
- Se retira el índice `ix_revision` (`estado`, `revision.enviado_en`): ya no hay cola. La migración lo borra si existe; mientras exista no estorba (`/ready` solo exige los declarados).
- Sin colecciones nuevas.
- **Migración (`go run ./scripts/publicar-pendientes [-aplicar]`):** sin `-aplicar` solo cuenta. Con él: los negocios en `en_revision` sin baja pasan a `aprobado` (`paso_alta: 6`, `revision.revisado_en`) y se programa el borrado de su INE; los `cambios_pendientes` se aplican como lo hacía el administrador y se quitan; se borra `ix_revision`. Cada paso filtra por el estado anterior, así que una segunda corrida no cambia nada. Después, `go run ./scripts/recalcular-embeddings` calcula los vectores que falten.

## 5. Seguridad
- Sin revisión humana, el filtro de un negocio publicado es automático: fotos con Rekognition (NV-45) y nombre, descripción y redes con las palabras bloqueadas. Después quedan los reportes de lugares (NV-67), que el administrador ve en `/admin/reportes-negocio`.
- El expediente (INE, comprobante, fiscales, CLABE) sigue igual: cifrado, solo el dueño, y el administrador con motivo y bitácora. La respuesta de publicar nunca lo trae.
- Propiedad: un negocio ajeno da 404 (no confirma que existe); sin token 401; sin rol de comerciante 403.
- Riesgo aceptado: un negocio falso o con documentos inválidos se publica; `verificado: false` dice que nadie revisó. Hoy ningún administrador puede despublicar un negocio ajeno: los reportes solo se marcan `corregido` o `descartado`. Si hace falta, va en otra spec (pendiente en `Memoria.md`).

## 6. Tests / Gates
- **Unit:** `internal/negocios/datos_test.go` (`TestRevisarTextos_MarcaElCampo`); `internal/negocios/panel/panel_test.go` (`TestIdentidadSet_AplicaAlMomento`); `internal/negocios/panel/datos_test.go` (`TestDatosSet_DatosDelNegocio`, `TestPerfilResponse_Datos`); `internal/negocios/alta/datos_test.go` (`TestDatosDe_RedesVaciasNoSalen`).
- **Integration:** `tests/integration/negocios_publicar_test.go` (`TestNegociosAlta_PublicarPorHTTP`: 422 con lo que falta y 200 `aprobado`); `tests/integration/negocios_alta_test.go` (`TestNegociosAlta_PublicarConFaltantesYCompleto`: 422, visible al publicar, `verificado: false`, sin aviso, 409 al repetir, 404 ajeno; `TestNegociosAlta_PublicarConcurrenteYRechazadoAntiguo`); `tests/integration/negocios_panel_test.go` (`TestNegociosPanel_PerfilSeAplicaAlMomento`); `tests/integration/negocios_datos_test.go` (`TestNegociosDatos_CambioPendienteFichaYFiltro`, ahora al momento); `tests/integration/vectores_negocio_test.go` (`TestVectores_PublicarEditarPausarYBaja`, `TestVectores_FallaDelProveedorNoCambiaLaPublicacion`); `tests/integration/negocios_expediente_test.go` (retención a 90 días desde la publicación); `tests/integration/publicar_pendientes_test.go` (`TestPublicarPendientes_MigraUnaSolaVez`).
- **Security:** `tests/security/negocios_alta_security_test.go` (401/403/404 de `publicar`, rutas retiradas = 404, la respuesta y el catálogo sin expediente).
- **Database:** `tests/database/indexes_test.go` sin `ix_revision`.
- **Contract:** `negocios/alta_publicar_200` reemplaza a `negocios/admin_cola_200`; `negocios/panel_200` sin `cambios_pendientes`.

## 7. Plan de entrega
- Al fusionar, el despliegue llega solo a las dos instancias. Después, en una de ellas (o desde la máquina del operador con `MONGO_URI` de Atlas): `go run ./scripts/publicar-pendientes` para contar, `-aplicar` para migrar y `go run ./scripts/recalcular-embeddings`.
- **App móvil (cambio de contrato):** (1) llamar `POST /negocios/{id}/publicar` en lugar de `enviar-revision` y tomar `estado: aprobado` de la respuesta; (2) quitar la pantalla o el estado «En revisión» del alta y el aviso «Ya revisamos tu negocio» como resultado del alta; (3) mostrar el 422 de `nombre` o `descripcion` con palabras no permitidas; (4) en el perfil del negocio, los cambios se ven al momento y ya no llega `cambios_pendientes` en `PATCH /negocios/{id}` ni en `GET /negocios/{id}/panel`; (5) `verificado` puede ser `false` en negocios publicados.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-03), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
