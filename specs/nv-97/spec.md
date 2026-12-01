# NV-97 — `plan_id` de los momentos para quien puede abrir el plan

## 1. Objetivo
`plan_id` de un momento solo lo veía su autora (nv-63). La app no podía abrir el plan desde el momento de una amistad (29_PlanAmigo y sus variantes, 14_MeApunto). Esta spec muestra `plan_id` a quien puede abrir ese plan con `GET /planes/{id}`. **Depende de**: NV-63 (momentos), NV-37 (grupos), NV-68 y NV-84 (visibilidad del plan).

## 2. Alcance / No-alcance
- **Dentro:** `plan_id` en la respuesta de momento (`GET /momentos/feed`, `GET /momentos/{id}`, `GET /personas/{id}/momentos`, panel del negocio).
- **Fuera:** `plan_id` de las postales (sigue solo para el dueño); cambiar quién puede leer un plan.

## 3. Contratos API
| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| GET | `/api/v1/momentos/feed`, `/api/v1/momentos/{id}` → `plan_id` solo si quien mira puede abrir el plan: es la autora o el dueño, es `publico` sin bloqueo con su dueño, es `amigos` y son amistad aceptada, o está confirmada en su grupo; si no, `null` | sin cambios | sin cambios | sin cambios |

- Sin sesión, solo los planes `publico`. Un plan borrado da `null` a todos menos a la autora.

## 4. Modelo de datos
Sin cambios ni índices nuevos. Se leen `planes` (`FindActive`), `amistades` y `grupos`.

## 5. Seguridad
- Ningún `plan_id` lleva a un plan que quien mira no pueda abrir. Un error de lectura lo oculta (fail-closed) sin tumbar el feed.

## 6. Tests / Gates
- **Integration:** `tests/integration/momentos_test.go` (`TestMomentos_PlanIDSegunElPlan`): privado (autora y confirmada en el grupo sí; amistad, extraña y sin sesión no), `amigos` (amistad sí; extraña y sin sesión no), `publico` (todos), borrado (solo la autora).
- **Contract:** sin cambios de forma.

## 7. Plan de entrega
Sin índices ni variables. La app ya lee `plan_id`.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-01), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
