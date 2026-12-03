# task.md — NV-105 Alta de negocio sin revisión del administrador

## Fase 0 — Preparación
- [x] T00 Spec en Borrador; rama `nv-105-alta-sin-revision` contra `main`.

## Fase 1 — Implementación
- [x] T01 `POST /negocios/{id}/publicar` con las validaciones de antes, palabras bloqueadas en nombre y descripción, borrado de la INE a 90 días, ficha y vector.
- [x] T02 Fuera `enviar-revision`, `GET /admin/negocios`, `PATCH /admin/negocios/{id}/revision`, su código e `ix_revision`.
- [x] T03 `PATCH /negocios/{id}` aplica al momento nombre, dirección, ubicación y datos de nv-90; fuera `cambios_pendientes`.
- [x] T04 `scripts/publicar-pendientes` idempotente.

## Fase 2 — Cierre
- [x] T05 Unit, Integration, Security, Database y Contract; `docs/endpoints.md`; `Memoria.md`; nota para la app móvil.
