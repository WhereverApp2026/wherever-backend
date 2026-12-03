# plan.md — NV-105 Alta de negocio sin revisión del administrador

1. Mapeo
- `internal/negocios/alta/{service,handler,dto,datos}.go` (`Publicar`, `despuesDePublicar`; fuera `EnviarRevision`, `Cola`, `Decidir`, `decidirCambios`, `ColaItem`, `ColaQuery`, `DecisionRequest`, `CambiosResponse`), `internal/negocios/panel/{service,datos,dto}.go` (`identidadSet`, `datosSet`, `revisarTextos`; fuera `cambios_pendientes`), `internal/negocios/{model,panel,alta_repository,repository,datos}.go` (fuera `CambiosPendientes`, `Queue`, `ix_revision`; `RevisarTextos`), `internal/negocios/migracion_repository.go`, `scripts/publicar-pendientes`, `cmd/api/{alta,main}.go`, `internal/testutil/authtest/{alta,authtest}.go` (`AltaPublicada`), `internal/notificaciones/model.go`, `docs/endpoints.md`, `docs/rate-limit-matrix.md`.

2. Guardarraíles
- Se exige lo mismo para publicar que para enviar a revisión; la moderación de fotos no cambia.
- `/admin/moderacion`, la lectura del expediente, la importación y el Sello no se tocan.
- La migración es idempotente y por defecto solo cuenta.

3. Secuencia
1. `Publicar` y retiro de la cola y la decisión.
2. Perfil al momento y retiro de `cambios_pendientes`.
3. Palabras bloqueadas en nombre y descripción.
4. Migración, índice, pruebas, contrato, documentos y `Memoria.md`.

4. Verificación
- build, vet, Unit y golangci-lint en local; Integration, Security, Database y Contract de lo cambiado en Docker `golang:1.27.3` con `-p 1`; el resto en el CI del PR.
