# gates.md — NV-100 Peticiones a Gemini sin texto y vectores de negocios aprobados desde la app

Evidencia local del 2026-12-01, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (287 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Ninguna parte sin `text`; plantilla válida; 503 esperado = WARN | `go test ./internal/... ./cmd/...` verde | ✅ |
| Integration | Aprobar deja el vector; editar, pausar, reanudar y baja; falla del proveedor no cambia la aprobación; plantilla de cupón | `-run 'TestVectores_\|TestCupones_\|TestRecalcular_\|TestNegociosAlta_\|TestNegociosPanel_\|TestResenas\|TestEmbeddings\|TestSemantica\|TestConsejos'` ok (211,0 s) | ✅ |
| Security | Sin rutas ni permisos nuevos | Sin cambios de autorización; la corre el CI | ✅ N/A |
| Database | Índices nuevos | Sin índices nuevos | ✅ N/A |
| Contract | Formas nuevas | Sin formas nuevas (`{titulo}` y `{texto}` iguales); la corre el CI | ✅ N/A |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-100 | ✅ |
