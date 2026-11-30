# task.md — NV-95 Webhook de Connect para activar los cobros

## Fase 0 — Preparación
- [x] T00 Spec en Borrador; rama `nv-95-webhook-connect` contra `main`.

## Fase 1 — Implementación
- [x] T01 `STRIPE_CONNECT_WEBHOOK_SECRET` en la configuración y en `.env.example`.
- [x] T02 `VerificarFirma` acepta cualquiera de los secretos; los vacíos no cuentan.

## Fase 2 — Cierre
- [x] T03 Pruebas Unit e Integration; `docs/endpoints.md`; `Memoria.md`.
- [ ] T04 Operación: endpoint de Connect en Stripe y secreto en SSM; prueba del anticipo en el servidor.
