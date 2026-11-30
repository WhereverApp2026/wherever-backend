# NV-95 — Webhook de Connect para activar los cobros

## 1. Objetivo
Al probar un anticipo contra el servidor (2026-11-29), la cuenta Express de Restaurante Cafe Madero quedó activa en Stripe (`payouts_enabled`, `transfers: active`), pero `cobros.estado` siguió en `pendiente`, y por eso la API rechazó el anticipo (`cobros_no_activos`). El endpoint de Stripe solo escuchaba `payment_intent.succeeded`, `payment_intent.payment_failed` y `charge.refunded`, y no era de Connect. Stripe manda `account.updated` de las cuentas conectadas **solo** a un endpoint de Connect, que tiene su propio secreto de firma, y la API aceptaba un solo secreto. Esta spec permite un segundo secreto para el webhook de Connect. **Origen**: prueba del anticipo en el servidor. **Depende de**: NV-60 (pagos y webhook).

## 2. Alcance / No-alcance
- **Dentro:** variable `STRIPE_CONNECT_WEBHOOK_SECRET`, verificación de la firma con cualquiera de los dos secretos, pruebas y documentos; dar de alta el endpoint de Connect en Stripe (modo prueba) y guardar su secreto en Parameter Store.
- **Fuera:** cambios en cómo se aplica `account.updated` (ya existe desde nv-60) y la pantalla de cobros de la app.

## 3. Contratos API
| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| POST | `/api/v1/webhooks/stripe` → `{recibido: true}`; firma con el secreto del webhook de la cuenta **o** el del webhook de Connect | firma de Stripe | global | 200/400/503 |

- Sin cambios de forma. Una firma que no coincide con ninguno de los dos secretos = 400 sin detalle (igual que antes). Sin `STRIPE_WEBHOOK_SECRET` sigue siendo 503; `STRIPE_CONNECT_WEBHOOK_SECRET` vacío = solo se acepta el primero.

## 4. Modelo de datos
Sin cambios. Sin índices ni rutas nuevas.

## 5. Seguridad
- Los dos secretos son `SecureString` en SSM (`/wherever/dev/STRIPE_WEBHOOK_SECRET` y `/wherever/dev/STRIPE_CONNECT_WEBHOOK_SECRET`); `deploy-env.sh` los carga por ruta. Nunca en el repo ni en logs.
- Un secreto vacío nunca valida una firma. La tolerancia de 5 minutos y la idempotencia por evento (`idem:stripe_evento:{id}`) no cambian.
- **D-1:** un solo endpoint HTTP con dos secretos, en lugar de una ruta nueva. Porqué: el manejo de eventos ya distingue por tipo y la idempotencia es por id de evento, así que no hace falta separar rutas ni duplicar el límite de escrituras.

## 6. Tests / Gates
- **Unit:** `internal/pagos/calculo_test.go` (`TestVerificarFirma_DosSecretos`: firma con cualquiera de los dos pasa; secreto vacío o ajeno no); `internal/platform/config` (`TestEnvExample_IsValid` con la variable nueva).
- **Integration:** `tests/integration/pagos_test.go` (`account.updated` firmado con el secreto de Connect activa los cobros).
- **Security:** `tests/security/pagos_security_test.go` sin cambios (firma ausente, mala o vieja = 400).

## 7. Plan de entrega
1. Fusionar y desplegar.
2. En Stripe (modo prueba): endpoint de Connect hacia `https://d302bvc0018nfp.cloudfront.net/api/v1/webhooks/stripe` con `account.updated`; su secreto va directo a SSM.
3. Volver a desplegar el `.env` (`deploy-env.sh` en las dos instancias) y repetir la prueba del anticipo.

## Aprobación
- **Estado:** 🚧 Borrador (2026-11-29), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- **Decisiones para el revisor:** (1) D-1, mismo endpoint con dos secretos.
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
