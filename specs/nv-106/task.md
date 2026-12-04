# task.md — NV-106 Favorito abierto, momento propio desde el perfil y moderación de texto estable

## Fase 0 — Preparación
- [x] T00 Diagnóstico con los logs de staging y spec en Borrador; rama `nv-106-favorito-postal-moderacion` contra `main`.

## Fase 1 — Implementación
- [ ] T01 `momento_id` en `GET /postales` y `GET /postales/{id}` del dueño.
- [ ] T02 Moderación de texto: temperatura 0, caché de puntajes 7 días, un reintento ante 502/503 y registro `moderacion_sin_modelo`.
- [ ] T03 Aviso `favorito_abierto`: tarea del barrido, una vez por día, tope de 3, interruptor `favoritos_abiertos`.

## Fase 2 — Cierre
- [ ] T04 Unit, Integration y Contract; `docs/endpoints.md`; `Memoria.md`; nota para la app móvil.
