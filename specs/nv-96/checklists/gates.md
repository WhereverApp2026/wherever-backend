# gates.md — NV-96 Configuración de reservas en «Mis negocios»

Evidencia local del 2026-12-01, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (286 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Sin regresiones | `go test ./internal/... ./cmd/...` verde | ✅ |
| Integration | null antes de guardar; configuración completa después | `-run 'TestNegociosPanel_ReservasConfigYQR\|TestNegociosAlta'` ok (35,7 s) | ✅ |
| Security | Sin cambios de permisos | Sin cambios | ✅ N/A |
| Database | Índices nuevos | Sin índices nuevos | ✅ N/A |
| Contract | Forma nueva capturada | `negocios/alta_crear_201` con `reservas_config: null`; `go test ./tests/contract/` completo ok (84,1 s) | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-96 | ✅ |
