# task.md — NV-104 Borrado de cuenta inmediato y «usuario no encontrado»

## Fase 0 — Preparación
- [x] T00 Spec en Borrador; rama `nv-104-borrado-instantaneo` contra `main`.

## Fase 1 — Implementación
- [x] T01 `Registry.RegisterLast` y `RequestDeletion` inmediato (204) con reintento nocturno.
- [x] T02 Sin login con el borrado en curso; sin `cancelar-eliminacion` ni `ARCO_DIAS_GRACIA`.
- [x] T03 409 `reservas_futuras` para el comerciante (`alta.BloqueoBorrado`).
- [x] T04 Autor «Usuario de Wherever» sin id en chat de grupo y conversaciones directas.

## Fase 2 — Cierre
- [x] T05 Unit, Integration, Security y Contract; `docs/endpoints.md`; `Memoria.md`.
