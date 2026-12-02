# NV-101 — CLABE que no llega a Stripe y moderación de texto sin IA

## 1. Objetivo
Dos detalles que salieron al revisar 7 días de logs de `/wherever/dev/api` en CloudWatch:
1. Al conectar cobros, y al guardar la CLABE con la cuenta ya conectada, el backend intentaba registrar la CLABE del alta como cuenta externa de la cuenta **Express**. Stripe responde siempre `oauth_not_supported`: en Express la plataforma no puede crear cuentas externas, el negocio captura su banco dentro del registro de Stripe. Cada intento dejaba un `WARN` `evento: cuenta_stripe_fallo`.
2. Eventos, la descripción del perfil, los reportes de negocios y los mensajes directos se armaban con `moderacion.New(nil, nil, …)`, sin modelo de texto. Todo texto que pasaba las reglas locales quedaba en `cuarentena` con un `WARN` «moderación sin resultado». En eventos eso dejaba **todos** los eventos `en_revision` (nv-65 lo dejó así porque aún no había modelo de texto).

**Depende de:** NV-55 (CLABE del alta), NV-60 (Connect Express), NV-42/43 (moderación), NV-65 (eventos), NV-87 (mensajes directos).

## 2. Alcance / No-alcance
- **Dentro:**
  - Quitar el registro de la CLABE en Stripe: `pagos.Service.RegistrarCuenta`, `registrarGuardada`, `WithCLABEs` y `CLABEs`, `Repository.CuentaRegistrada`, `StripeAPI.CreateExternalAccount`, `alta.Deposito`/`WithDeposito` y la ruta `external_accounts` del doble `stripetest`. No hay otro tipo de cuenta de Connect en el proyecto (solo Express), así que se quita completo en vez de condicionarlo.
  - Moderación de texto con IA (`moderacion.NewTextoIA(guardia)`) en eventos, descripción del perfil y reportes de negocios, en `iaClientes.conectar` como reseñas, postales y reacciones.
  - Modo «solo reglas» explícito para mensajes directos: `moderacion.NewSoloReglas`.
- **Fuera:** la moderación de imágenes; los mensajes directos con IA (nv-87 decidió no usarla por volumen y cuota); el chat de grupo.

## 3. Contratos API
Sin rutas ni formas nuevas.
- `PUT /api/v1/negocios/{id}/cuenta-deposito` responde igual (`{clabe_ultimos4, banco, titular, estado}`), pero `estado` es siempre `sin_verificar`: ya no pasa a `registrada`. La CLABE se sigue guardando cifrada en el expediente y enmascarada en `negocios.cuenta_deposito` (los últimos 4 los usa el panel). **El banco de depósito lo captura Stripe** en el registro de la cuenta Express (`POST /negocios/{id}/cobros/conectar`).
- `POST /api/v1/eventos` y `PATCH /api/v1/eventos/{id}`: con la guardia de IA, un texto que el modelo aprueba sale con `en_revision: false`; uno dudoso o un fallo del modelo siguen en revisión.

## 4. Modelo de datos
- `negocios.cuenta_deposito` deja de tener `stripe_external_account_id` (nunca se llenó: Stripe siempre rechazó la llamada). Sin migración ni índices.

## 5. Seguridad y operación
- **Moderación, solo reglas (mensajes directos):** `NewSoloReglas` aplica palabras bloqueadas y datos personales; lo que las pasa se aprueba sin `Falla` y sin `WARN`. Las reglas siguen siendo fail-closed: si no se pueden leer, `cuarentena` con `Falla: reglas`. Es la forma más simple: una bandera en `Moderador` que solo cambia qué devuelve `evaluarTexto` cuando no hay modelo; `New(nil, nil, …)` conserva su significado (sin modelo = en revisión).
- **Cuota de IA:** cada evento creado o editado, cada descripción de perfil y cada reporte de negocio gasta una llamada de la `ia.Guardia`, que cuenta en los límites globales `IA_LIMITE_MIN` (12/min) e `IA_LIMITE_DIA` (400/día) y en el tope `IA_TOPE_USD_MES`. Una palabra bloqueada rechaza sin llamar al modelo y la guardia reutiliza su caché para textos iguales. Si se agota la cuota, el texto queda como antes de esta spec: eventos en revisión, y perfil y reportes solo bloquean el rechazo.
- **Sin guardia** (`GEMINI_API_KEY` vacía): los tres módulos se quedan con `moderacion.New(nil, nil, …)`, el comportamiento de hoy.
- **Observabilidad:** ningún filtro de métricas de `infra/aws-dev/observabilidad.tf` ni alarma de `docs/observabilidad.md` depende de `cuenta_stripe_fallo` ni de «moderación sin resultado». `cuenta_stripe_fallo` queda solo para el fallo real de `CreateAccount` al conectar.

## 6. Tests / Gates
- **Unit:** `internal/moderacion/solo_reglas_test.go` (`TestSoloReglas_TextoLimpioSeApruebaSinAviso`, `TestSoloReglas_PalabraBloqueadaRechaza`, `TestSoloReglas_SinReglasSigueCerrado`).
- **Integration:** `tests/integration/eventos_test.go` `TestEventos_ModeracionConIAPublicaElTextoAprobado` (guardia real sobre el doble de IA: aprobado ⇒ publicado, dudoso ⇒ en revisión, una llamada por evento); `tests/integration/pagos_test.go` `TestPagos_*` ya no llama `RegistrarCuenta` y comprueba que no hay `POST /v1/accounts/{id}/…` al doble. El doble no reproduce `oauth_not_supported`: no hace falta, ya no se llama.
- **Security/Contract:** sin formas nuevas; se corren las suites de lo tocado (alta, pagos, eventos).

## 7. Plan de entrega
Sin índices ni variables. Tras desplegar: en CloudWatch, `cuenta_stripe_fallo` solo con fallos reales de `CreateAccount`, sin «moderación sin resultado» por mensajes directos, y los eventos con texto limpio publicados al momento.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-01), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
