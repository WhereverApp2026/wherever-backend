# gates.md — NV-98 Estado de cobros y regreso del registro de Stripe

Evidencia local del 2026-12-01, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (287 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Sin regresiones | `go test ./internal/... ./cmd/...` verde | ✅ |
| Integration | URLs de regreso; `cobros.estado` en Mis negocios; página pública | `-run 'TestPagos\|TestNegociosPanel\|TestNegociosAlta'` ok (56,0 s), incluye `TestPagos_PaginaRegresoDeStripe` | ✅ |
| Security | Sin regresiones en pagos | `-run 'Pagos'` ok (27,7 s) | ✅ |
| Database | Índices nuevos | Sin índices nuevos | ✅ N/A |
| Contract | Forma nueva capturada | `negocios/alta_crear_201` con `cobros: null`; `go test ./tests/contract/` completo ok (76,9 s) | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-98 | ✅ |
