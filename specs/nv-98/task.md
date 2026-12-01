# task.md — NV-98 Estado de cobros y regreso del registro de Stripe

## Fase 0 — Preparación
- [x] T00 Spec en Borrador; rama `nv-98-cobros-estado-regreso` contra `main`.

## Fase 1 — Implementación
- [x] T01 `cobros{estado}` en la respuesta del negocio del alta.
- [x] T02 `GET /api/v1/cobros/regreso` y `return_url`/`refresh_url` hacia ella.

## Fase 2 — Cierre
- [x] T03 Pruebas de integración; contrato recapturado; `docs/endpoints.md`; `Memoria.md`.
