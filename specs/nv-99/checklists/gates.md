# gates.md — NV-99 Página del enlace de «Exportar mis datos»

Evidencia local del 2026-12-01, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (288 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Sin regresiones; hash de la CSP = script exacto | `go test ./internal/... ./cmd/...` verde, incluye `TestExportPage_*`, `TestPageCSP_*` y el enlace del mailer | ✅ |
| Integration | Página pública 200 con `no-store` y CSP nueva; el correo apunta a la ruta nueva | `-run 'TestUsuarios_\|TestMailer\|Export'` ok (124,7 s), incluye `TestUsuarios_PaginaDeExportacion` | ✅ |
| Security | CSP exacta de la página; cabeceras del resto sin cambios | `-run 'TestUsuariosSecurity\|TestHeaders\|TestAuthSecurity_AuthRoutesHaveSecurityHeaders'` ok (43,7 s) | ✅ |
| Database | Índices nuevos | Sin índices nuevos | ✅ N/A |
| Contract | Sin formas nuevas | `-run Usuarios` ok (22,7 s) | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-99 | ✅ |
