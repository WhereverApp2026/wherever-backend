# plan.md — NV-102 Rutas paso a paso para «Cómo llegar» y «Navegación»

1. Mapeo
- Módulo nuevo `internal/rutas`: `rutas.go` (modos, puntos, estimación, maniobras), `ors.go` (cliente de ORS), `servicio.go` (caché, tope, pausa, respaldo), `handler.go` (validación y ruta).
- Configuración: `internal/platform/config/config.go` (`ORS`), `configs/.env.example`; logger `internal/platform/logger/logger.go`.
- Armado: `cmd/api/main.go` (`buildRutas`), `scripts/routes/main.go`, `internal/testutil/authtest` (`Env.Rutas`, `Env.ORS`), doble `internal/testutil/rutastest`.
- Docs: `docs/endpoints.md`, `docs/rate-limit-matrix.md`, `infra/aws-dev/README.md`, `Memoria.md`.

2. Guardarraíles
- Nunca 5xx por ORS; nada de coordenadas en MongoDB ni en el log; la llave solo en `Authorization`. Sin comandos de Redis aparte del limitador por persona.

3. Secuencia
1. Config y `.env.example`; redacción de la llave en el logger.
2. Paquete `rutas` y sus Unit.
3. Doble `rutastest`, armado en `authtest`, `main.go` y `scripts/routes`.
4. Integration, Security y Contract; presupuesto de Redis.
5. Spec, docs y `Memoria.md`.

4. Verificación
- build, vet, Unit, golangci-lint, `critic-guardrails`, `check_endpoints` y `check_sdd` en Docker `golang:1.27.3`; Integration, Security y Contract de lo tocado con `-p 1`; el resto en el CI del PR.
