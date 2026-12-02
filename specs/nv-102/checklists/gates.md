# gates.md — NV-102 Rutas paso a paso para «Cómo llegar» y «Navegación»

Evidencia local del 2026-12-01, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (289 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Modos, validación, respaldo, caché, tope y pausa; llave oculta en el log; `.env.example` | `go test ./internal/... ./cmd/... ./scripts/...` verde, incluye `internal/rutas`, `TestLogger_LlaveDeORSDentroDeUnTextoSeOculta` y `TestEnvExample_IsValid` | ✅ |
| Integration | Caso feliz con el doble, respaldo, 401, 422, límite por persona, sin coordenadas en MongoDB; presupuesto de Redis | `-run 'TestGeoRuta\|TestPresupuestoRedis_RutaNV102\|TestClima\|TestInicio'` ok (49,6 s) | ✅ |
| Security | 401 (sin token, vencido, sin firma, `alg none`), 403 cuenta pendiente, llave y coordenadas fuera de la respuesta y el log | `-run 'GeoRuta\|RutasFaltantes'` ok (60,3 s) | ✅ |
| Database | Índices nuevos | Sin colecciones ni índices | ✅ N/A |
| Contract | `geo/ruta_ors_200`, `geo/ruta_estimada_200`, `geo/ruta_422` | Capturadas con `CONTRACT_CAPTURE=1` y validadas sin la variable: ok (23,7 s) | ✅ |
| Redis | Costo por ruta | `TestPresupuestoRedis_RutaNV102`: lectura autenticada + ventana `rate:ruta`; caché y tope en memoria = 0 comandos | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-102 | ✅ |
