# gates.md — NV-103 Dominio nuevo de OpenRouteService

Evidencia local del 2026-12-02, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (289 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet` sin salida; golangci-lint v2.15.0 en `internal/rutas`: `0 issues.` | ✅ |
| Unit | URL nueva fijada | `go test ./internal/rutas/ ./internal/platform/config/` ok, incluye `TestORSURL_DominioDeHeiGIT` | ✅ |
| Integration/Security/Contract | Sin cambios de forma | Usan el doble por `ORS_API_URL`; CI del PR | ✅ CI |
| Database | Índices nuevos | Sin índices nuevos | ✅ N/A |
| Real | ORS responde con la llave | Dominio nuevo = 200 desde la instancia a; `GET /geo/ruta` = `fuente: ors` en las dos instancias | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-103 | ✅ |
