# gates.md — NV-104 Borrado de cuenta inmediato y «usuario no encontrado»

Evidencia local del 2026-12-02, en Docker `golang:1.27.3`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (288 rutas)` | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Sin regresiones | `go test ./internal/... ./cmd/...` verde, incluye `TestRegistry_Last*`, `TestCanSignIn` y el autor genérico del chat | ✅ |
| Integration | Borrado inmediato (Mongo, Neo4j, login, sesión 401), 404 del examigo, 409 del comerciante, reintento nocturno, chat | `-run 'TestBorradoInmediato\|TestUsuarios_\|TestUsuariosService_\|TestPrivacidad_\|TestChat_\|TestDirectos\|TestPersonas'` ok tras comparar los errores sin `traza_id` | ✅ |
| Security | Propiedad, 401 sin token, borrado en curso solo reintenta | `-run 'TestUsuariosSecurity\|Directos\|Chat'` ok (48,6 s) | ✅ |
| Database | Índices nuevos | Sin índices nuevos (`ix_eliminacion` existente) | ✅ N/A |
| Contract | Forma nueva capturada | `usuarios/eliminar_204`; sin `cancelar_eliminacion_200`; `-run Usuarios` ok (22,8 s) | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-104 | ✅ |
