# gates.md — NV-101 CLABE que no llega a Stripe y moderación de texto sin IA

Evidencia local del 2026-12-01, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (288 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Sin regresiones; modo solo reglas | `go test ./internal/... ./cmd/...` verde, incluye `TestSoloReglas_*` | ✅ |
| Integration | Evento aprobado por el modelo se publica; conectar cobros sin cuenta externa | `-run 'TestEventos\|TestPagos\|Expediente\|TestNegociosAlta\|TestModeracion\|Directo\|TestReportes\|Descripcion'` ok (111,6 s), incluye `TestEventos_ModeracionConIAPublicaElTextoAprobado` y `TestPagos_ConnectSaldoYCorteSemanal` | ✅ |
| Security | Sin cambios de autorización | `-run 'Eventos\|Pagos\|Alta\|Moderacion\|Directo\|Reporte\|Panel'` ok (49,7 s) | ✅ |
| Database | Índices nuevos | Sin índices nuevos | ✅ N/A |
| Contract | Sin formas nuevas | `-run 'Eventos\|Pagos\|Alta\|Negocios\|Directo'` ok (30,6 s) | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-101 | ✅ |
