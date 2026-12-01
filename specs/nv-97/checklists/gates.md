# gates.md — NV-97 `plan_id` de los momentos para quien puede abrir el plan

Evidencia local del 2026-12-01, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (286 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Sin regresiones | `go test ./internal/... ./cmd/...` verde | ✅ |
| Integration | `plan_id` según quién puede abrir el plan | `-run 'TestMomentos\|TestPostales\|TestRecuerdos\|TestPersonas'` ok (67,5 s), incluye `TestMomentos_PlanIDSegunElPlan` | ✅ |
| Security | Sin regresiones en momentos y postales | `-run 'Momento\|Postal'` ok (22,9 s) | ✅ |
| Database | Índices nuevos | Sin índices nuevos | ✅ N/A |
| Contract | Formas | `-run 'Momento\|Postal\|Social\|Persona'` ok (26,4 s); sin cambios de forma | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-97 | ✅ |
