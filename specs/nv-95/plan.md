# plan.md — NV-95 Webhook de Connect para activar los cobros

1. Mapeo
- `internal/platform/config` (variable nueva), `internal/pagos` (`VerificarFirma`, `Config`), `cmd/api/reservas.go`, `internal/testutil` (secretos del doble).
- `docs/endpoints.md`, `configs/.env.example`, `Memoria.md`.

2. Guardarraíles
- Sin rutas, índices ni cambios de forma; secretos solo en SSM; un secreto vacío nunca valida.

3. Secuencia
1. Config y `VerificarFirma` con varios secretos.
2. Pruebas Unit e Integration.
3. Documentos y `Memoria.md`.
4. Operación: endpoint de Connect en Stripe y secreto en SSM.

4. Verificación
- build, vet, Unit y lint en local (Docker `golang:1.27.3`); Integration y Security de pagos en Docker; el resto en el CI del PR.
