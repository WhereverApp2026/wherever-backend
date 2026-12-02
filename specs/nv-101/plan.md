# plan.md — NV-101 CLABE que no llega a Stripe y moderación de texto sin IA

1. Mapeo
- CLABE: `internal/pagos/{service,stripe,repository}.go`, `internal/pagos/clabes.go` (se borra), `internal/negocios/alta/{service,archivos}.go`, `internal/negocios/model.go`, `cmd/api/alta.go`, `internal/testutil/{authtest,stripetest}`, `tests/integration/pagos_test.go`, `docs/endpoints.md`.
- Moderación: `internal/moderacion/moderacion.go` (`NewSoloReglas`), `cmd/api/{main,resenas,eventos}.go`, `internal/chat/directos_service.go` (comentario), `internal/testutil/authtest` (`Env.Guardia`), `tests/integration/eventos_test.go`.

2. Guardarraíles
- Moderación fail-closed: sin reglas o con el modelo caído, nunca aprobado. Sin guardia, el comportamiento de hoy. Sin variables ni índices.

3. Secuencia
1. Quitar el registro de la CLABE (servicio, cliente, doble, armado) y ajustar la prueba de pagos.
2. `NewSoloReglas` y su Unit; mensajes directos con él.
3. Eventos, perfil y reportes en `iaClientes.conectar`; integración de eventos con el doble de IA.
4. Spec, `docs/endpoints.md`, `Memoria.md`.

4. Verificación
- build, vet, Unit y lint en Docker `golang:1.27.3`; Integration, Security y Contract de pagos, alta, eventos y moderación con `-p 1`; el resto en el CI del PR.
