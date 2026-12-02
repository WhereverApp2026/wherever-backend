# task.md — NV-101 CLABE que no llega a Stripe y moderación de texto sin IA

## Fase 0 — Preparación
- [x] T00 Spec en Borrador; rama `claude/nv-101-clabe-moderacion-71abc0` contra `main`.

## Fase 1 — Implementación
- [x] T01 Sin `CreateExternalAccount`: la CLABE solo se guarda cifrada y enmascarada; el banco lo captura Stripe.
- [x] T02 `moderacion.NewSoloReglas` para mensajes directos (sin `WARN` por mensaje).
- [x] T03 `NewTextoIA(guardia)` en eventos, descripción del perfil y reportes (`iaClientes.conectar`).

## Fase 2 — Cierre
- [x] T04 Unit del modo solo reglas; integración de eventos con el doble de IA; prueba de pagos sin cuenta externa.
- [x] T05 `docs/endpoints.md`, `Memoria.md`.
