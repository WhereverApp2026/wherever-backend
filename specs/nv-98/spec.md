# NV-98 — Estado de cobros y regreso del registro de Stripe

## 1. Objetivo
Dos huecos del lado del negocio en Stripe: (1) 57_NegCobros lee `cobros.estado` de `GET /negocios/mios` y ninguna respuesta lo traía, así que «Conectar cobros» salía aunque la cuenta ya estuviera activa; (2) el registro de Stripe regresaba a `{APP_LINK_BASE}/negocios/{id}/cobros?resultado=…`, una ruta que no existe (404). **Depende de**: NV-60 (cobros), NV-95 (activación por webhook de Connect).

## 2. Alcance / No-alcance
- **Dentro:** `cobros{estado}` en la respuesta del negocio del alta; página `GET /api/v1/cobros/regreso`; `return_url` y `refresh_url` hacia ella.
- **Fuera:** la pantalla de pago del anticipo en la app; App Links para volver solos a la app.

## 3. Contratos API
| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| GET | `/api/v1/negocios/mios` → cada negocio trae `cobros{estado}` (`pendiente` o `activo`), null si nunca se conectaron | JWT comerciante | global | 200/401/403 |
| GET | `/api/v1/cobros/regreso?resultado=listo\|reintentar` → página HTML (otro valor = reintentar) | pública | global | 200 |

- `POST /negocios/{id}/cobros/conectar` arma `return_url = {APP_LINK_BASE}/api/v1/cobros/regreso?resultado=listo` y `refresh_url = …?resultado=reintentar`.

## 4. Modelo de datos
Sin cambios ni índices nuevos. Se lee `negocios.cobros.estado`.

## 5. Seguridad
- Nunca sale `stripe_account_id`. La página es estática: sin id del negocio, sin datos, `no-store`, bajo la CSP estricta.

## 6. Tests / Gates
- **Integration:** `tests/integration/pagos_test.go`: `TestPagos_ConnectSaldoYCorteSemanal` (URLs de regreso; `cobros.estado` pendiente y luego activo en Mis negocios, sin el id de la cuenta) y `TestPagos_PaginaRegresoDeStripe` (listo, reintentar y otro valor).
- **Contract:** `negocios/alta_crear_201` recapturado con `cobros: null`.

## 7. Plan de entrega
Sin índices ni variables. Tras desplegar, `curl {APP_LINK_BASE}/api/v1/cobros/regreso?resultado=listo` = 200.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-01), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
