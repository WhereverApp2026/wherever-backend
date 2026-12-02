# NV-100 — Peticiones a Gemini sin texto y vectores de negocios aprobados desde la app

## 1. Objetivo
Dos fallas del ML encontradas revisando el servidor (2026-12-01):
1. **Gemini rechaza peticiones sin texto del usuario.** `(*Gemini).armar` siempre agregaba la parte del usuario; con texto vacío viajaba como `{}` (por el `omitempty`) y Gemini respondía 400 `required oneof field 'data'`. Afectaba al consejo del día (nv-74; nunca manda texto: los consejos del mes salían todos de `reglas`), al título sugerido de cupón sin descripción (nv-61; además terminaba en 503 registrado como `ERROR`) y a la respuesta sugerida a una reseña sin comentario (nv-62).
2. **Los negocios aprobados o editados desde la app no reciben vector.** El recálculo de nv-50 solo corría al importar el catálogo; «Cafe Prueba QA», aprobado desde la app, no tenía vector (80 de 81 aprobados).

**Depende de**: NV-26 a NV-28 (`ia.Guardia`), NV-50/NV-51 (vectores y búsqueda semántica), NV-55/NV-56 (alta y panel), NV-61, NV-62, NV-74.

## 2. Alcance / No-alcance
- **Dentro:** `armar` sin partes vacías; título de plantilla en cupones; 503 previsto por la spec como WARN; refresco del vector de un solo negocio al aprobar, al aprobar cambios, al editar descripción o giro, al pausar, reanudar y dar de baja, y al borrar la cuenta del dueño.
- **Fuera:** el recálculo en el servidor para «Cafe Prueba QA» (operación tras el despliegue); cambiar el `message` de los errores de Gemini (ya se guarda solo el `status`, p. ej. `INVALID_ARGUMENT`); etiquetas editables desde el panel (no existe esa edición).

## 3. Contratos API
Sin rutas nuevas. Cambian dos respuestas:

| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| POST | `/api/v1/negocios/{id}/cupones/sugerir-titulo` — una falla de la IA que no sea tope ni límite global responde 200 `{titulo}` de plantilla (`15% de descuento`, `$50 de descuento`, `2x1 en tu visita`, `Regalo en tu visita`; `Descuento en tu visita` si la cifra parece teléfono) | JWT dueño | IA por usuario | 200/400/401/403/404/422/429/503 |
| POST | `/api/v1/negocios/{id}/resenas/{rid}/sugerir-respuesta` — sin comentario responde con el contexto (antes 503); el 503 sigue igual | JWT dueño | ia_usuario | 200/401/403/404/429/503 |

- Sin IA, tope de gasto o límite global siguen en 503 `ia_no_disponible`, como definen nv-61 y nv-62, pero marcados `apperr.Error.Expected`: el manejador de errores los registra como `WARN` («servicio no disponible por diseño»), no como `ERROR` «error interno» que cuenta la alarma `Errores` de CloudWatch.
- La aprobación, el panel y la baja no cambian su respuesta: el vector se calcula después y una falla solo se registra (`evento: vector_sin_actualizar`).

## 4. Modelo de datos
Sin colecciones, campos ni índices nuevos. `vectores_negocios` (nv-50) se escribe por `_id` del negocio: `embeddings.Repository` suma `Fuente(id)`, `Version(id)` y `Borrar(id)`.

## 5. Seguridad
- `armar` sigue anonimizando el texto del usuario antes de mirarlo; un texto que el anonimizador deja en blanco no se manda. Sin contexto ni texto va la parte fija «Sin datos adicionales.».
- La huella de la caché (`ia.Huella`, `Normalizar`) no cambia: depende de la petición, no del cuerpo armado.
- El título de plantilla sale solo del tipo y del valor validados y pasa la misma validación que la salida de la IA.
- El vector usa los mismos campos públicos de nv-50 (nombre, giro, etiquetas, descripción) y pasa por los límites `IA_EMB_LIMITE_MIN/DIA`: es el mismo `ia.Vectorizador` limitado del recálculo.

## 6. Tests / Gates
- **Unit:** `internal/ia/gemini_test.go` `TestGemini_NingunaParteSinTexto` (serializa la petición: ninguna parte sin `text`) y `TestHuella_SinTextoNoCambia`; `internal/http/middleware/errors_test.go` `TestErrorHandler_ExpectedUnavailableIsWarn`; `internal/cupones/reglas_test.go` `TestTituloPlantilla_PasaLaValidacion`.
- **Integration:** `tests/integration/vectores_negocio_test.go` `TestVectores_AprobarEditarPausarYBaja` (aprobar deja el documento en `vectores_negocios` con una llamada; un cambio de teléfono no llama, uno de descripción sí; pausar borra, reanudar recalcula, la baja borra sin llamar) y `TestVectores_FallaDelProveedorNoCambiaLaAprobacion`; `tests/integration/cupones_test.go` `TestCupones_SugerirTitulo` (falla del proveedor = plantilla, tope = 503). Usan el servidor local de vectores de nv-50/nv-51 (`iatest.ServidorVectores`).
- **Contract / Security / Database:** sin formas, rutas ni índices nuevos.

## 7. Plan de entrega
Sin variables ni índices. Tras desplegar, correr **una vez** el recálculo incremental en el servidor para que «Cafe Prueba QA» (y cualquier otro aprobado desde la app) reciba su vector; después, revisar en `usos_ia` que el consejo del día ya no registre `error` de ~100 ms.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-01), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
