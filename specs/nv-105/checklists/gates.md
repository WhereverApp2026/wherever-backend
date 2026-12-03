# gates.md — NV-105 Alta de negocio sin revisión del administrador

Evidencia local del 2026-12-03: build, vet, Unit y lint en Windows; las suites con contenedor de lo cambiado en Docker `golang:1.27.3` con `-p 1`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (286 rutas)` (288 − `enviar-revision`, cola y decisión + `publicar`) | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Sin regresiones | `go test -count=1 ./internal/... ./cmd/... ./scripts/...` verde, incluye `TestRevisarTextos_MarcaElCampo`, `TestIdentidadSet_AplicaAlMomento` y `TestDatosSet_DatosDelNegocio` | ✅ |
| Integration | Publicar (422, visible, 409, concurrencia, rechazado antiguo), perfil al momento, datos de nv-90, vector, retención a 90 días, migración idempotente | `-run 'TestNegociosAlta_\|TestNegociosPanel_\|TestNegociosDatos_\|TestNegociosExpediente_\|TestVectores_\|TestPublicarPendientes_\|TestNegociosMenu\|TestEventos\|TestBorradoInmediato\|TestReportesNegocio\|TestNegociosInsignia'` ok (78,8 s) | ✅ |
| Security | 401/403/404 de `publicar`; rutas retiradas = 404; sin expediente en la respuesta ni en el catálogo | `-run TestNegociosAltaSecurity` ok (23,4 s) | ✅ |
| Database | Sin `ix_revision` | `-run TestIndexes` ok (29,5 s) | ✅ |
| Contract | Forma nueva capturada | `negocios/alta_publicar_200` (nueva), sin `negocios/admin_cola_200`, `negocios/panel_200` sin `cambios_pendientes`; `-run 'Negocios\|Cupones\|Eventos'` ok (29,1 s) | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `SDD-OK`; `Memoria.md` con la sección NV-105 | ✅ |
