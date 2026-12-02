# plan.md — NV-100 Peticiones a Gemini sin texto y vectores de negocios aprobados desde la app

1. Mapeo
- Falla 1: `internal/ia/gemini.go` (`armar`), `internal/cupones/estadisticas.go` (`Sugerir`, `TituloPlantilla`), `internal/resenas/negocio.go` (`Sugerir`), `internal/shared/apperr/apperr.go` (`Expected`, `AsExpected`), `internal/http/middleware/errors.go` (`WriteError`).
- Falla 2: `internal/embeddings/recalcular.go` (`RefrescarNegocio`), `internal/embeddings/repository.go` (`Fuente`, `Version`, `Borrar`), `internal/negocios/service.go` (`Embeddings`, `Vectores`, `RefrescarVector`), `internal/negocios/alta/service.go` y `privacy.go`, `internal/negocios/panel/service.go`, `cmd/api/alta.go`.

2. Guardarraíles
- Sin rutas, índices ni variables nuevas. El refresco va con su propio plazo (10 s) y sin la cancelación de la petición, como `refreshEmbeddings`; una falla solo se registra.
- Refresco de un solo negocio: a lo más una llamada al proveedor, y ninguna si la versión no cambió.

3. Secuencia
1. `armar` sin partes vacías y su prueba Unit.
2. 503 esperado como WARN; plantilla de título en cupones.
3. `RefrescarNegocio` y sus llamadas desde el alta, el panel y ARCO.
4. Pruebas de integración, `docs/endpoints.md` y `Memoria.md`.

4. Verificación
- build, vet, Unit y golangci-lint en local (Docker `golang:1.27.3`); Integration de vectores, negocios, cupones, reseñas, embeddings y semántica en Docker; el resto en el CI del PR.
