# gates.md — NV-106 Favorito abierto, momento propio desde el perfil y moderación de texto estable

Evidencia local del 2026-12-04: build, vet, Unit y lint en Windows; las suites con contenedor de lo cambiado en Docker `golang:1.27.3` con `-p 1`. Las suites completas las corre el CI del PR.

| Gate | Criterio | Evidencia | Estado |
|---|---|---|---|
| Diagnóstico | Causa de los 404 y del veredicto variable con datos de staging | CloudWatch `/wherever/dev/api` (30 días de 404 en postales y momentos; 14 días de `moderación sin resultado`: 7 × 503 de Gemini, 1 × tiempo) | ✅ |
| critic B1–B4 | Sin secretos; rutas en `docs/endpoints.md` | `critic-guardrails: PASS`; `check_endpoints: OK (286 rutas)` (sin rutas nuevas) | ✅ |
| Build, vet y lint | Sin errores; 0 hallazgos | `go build ./...` y `go vet ./...` sin salida; golangci-lint v2.15.0: `0 issues.` | ✅ |
| Unit | Sin regresiones | `go test -count=1 ./internal/... ./cmd/... ./scripts/...` verde, incluye `TestAbreEntre_TransicionACerradoAbierto`, `TestAvisoAbierto_*`, `TestSwitch_FavoritosAbiertos`, `TestGemini_DeterministaPideTemperaturaCero`, `TestGemini_503EsSaturado`, `TestTextoIA_*` y `TestModerador_RegistraSinModelo` | ✅ |
| Integration | `momento_id` del dueño (momento, editado, imagen en revisión, borrado); mismo texto = mismo veredicto con el modelo cambiante o en 503; favorito abierto una vez por día, interruptor, 24 h, contigua, pausado y tope | `-run 'TestPostales_MomentoIDDelDueno\|TestFavoritoAbierto_\|TestMomentos_\|TestPostales\|TestNotificaciones_\|TestEventos_Moderacion\|TestIACache\|TestFavoritos'` ok; `TestModeracion_MismoTextoMismoVeredicto` ok (27,2 s) | ✅ |
| Contract | `favoritos_abiertos` en las capturas de usuarios | `-run Usuarios` ok (21,5 s) | ✅ |
| Security, Database | Sin rutas ni índices nuevos | CI del PR | ⏳ |
| Observabilidad | Campo nuevo de log sin chocar con los filtros | `moderacion_sin_modelo` sin `estado`; filtros de `observabilidad.tf` sin cambio | ✅ |
| SDD | `check_sdd` OK y `Memoria.md` al día | `Memoria.md` con la sección NV-106 | ✅ |
