# plan.md — NV-98 Estado de cobros y regreso del registro de Stripe

1. Mapeo
- `internal/negocios/alta/dto.go` (`CobrosResponse`), `internal/pagos/handler.go` (`regreso`, `RutaRegreso`), `internal/pagos/service.go` (`Conectar`), `docs/endpoints.md`, contrato `negocios/alta_crear_201`.

2. Guardarraíles
- Una ruta pública nueva sin datos; sin índices ni variables.

3. Secuencia
1. Campo `cobros` en la respuesta.
2. Página de regreso y URLs de Stripe.
3. Pruebas, contrato, documentos y `Memoria.md`.

4. Verificación
- build, vet, Unit y lint en local (Docker `golang:1.27.3`); Integration de pagos y negocios, Contract y Security de pagos en Docker; el resto en el CI del PR.
