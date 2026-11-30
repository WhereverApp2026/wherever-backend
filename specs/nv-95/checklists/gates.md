# gates.md — NV-95 Webhook de Connect para activar los cobros

Evidencia local del 2026-11-29, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (286 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Firma con dos secretos; variable nueva | `go test ./internal/... ./cmd/...` verde: `TestVerificarFirma_DosSecretos` (pagos), `TestEnvExample_IsValid` (config) | ✅ |
| Integration | `account.updated` firmado con el secreto de Connect activa los cobros | `-run 'Pagos\|Cobros\|Webhook'` ok (38,3 s), incluye `TestPagos_ConnectSaldoYCorteSemanal` | ✅ |
| Security | Firma ausente, mala o vieja = 400 | `-run 'Pagos'` ok (28,1 s) | ✅ |
| Database | Índices nuevos | Sin índices nuevos | ✅ N/A |
| Contract | Formas | Sin cambios de forma | ✅ N/A |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-95 | ✅ |
