# task.md — NV-102 Rutas paso a paso para «Cómo llegar» y «Navegación»

## Fase 0 — Preparación
- [x] T00 Spec en Borrador; rama `claude/nv-102-rutas-db0eb4` contra `main`.

## Fase 1 — Implementación
- [x] T01 `ORS_API_KEY`, `ORS_API_URL`, `ORS_LIMITE_DIA` en config y `.env.example`; el logger oculta la llave.
- [x] T02 Cliente de ORS Directions v2 (`geojson`, `language=es`, `instructions=true`, 5 s, llave en `Authorization`).
- [x] T03 Servicio con caché de 1 h, tope diario y pausa en memoria; respaldo estimado.
- [x] T04 `GET /api/v1/geo/ruta` con JWT, cuenta activa, 60 por hora por persona y 422 de validación.

## Fase 2 — Cierre
- [x] T05 Doble `rutastest`; Unit, Integration, Security, Contract y `TestPresupuestoRedis_RutaNV102`.
- [x] T06 `docs/endpoints.md`, `docs/rate-limit-matrix.md`, `infra/aws-dev/README.md`, `Memoria.md`.
