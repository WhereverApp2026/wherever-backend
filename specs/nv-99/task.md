# task.md — NV-99 Página del enlace de «Exportar mis datos»

## Fase 0 — Preparación
- [x] T00 Spec en Borrador; rama `claude/nv-99-pagina-exportacion-92a0d3` contra `main`.

## Fase 1 — Implementación
- [x] T01 `middleware.PageCSP` (script y estilo por hash, `connect-src 'self'`).
- [x] T02 `GET /api/v1/usuarios/exportaciones/pagina` con el botón y el canje.
- [x] T03 `linkPaths[KindExport] = mailer.ExportPagePath`.

## Fase 2 — Cierre
- [x] T04 Pruebas Unit, Integration y Security; `docs/endpoints.md`, `docs/seguridad.md`; `Memoria.md`.
