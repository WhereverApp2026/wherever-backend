# plan.md — NV-106 Favorito abierto, momento propio desde el perfil y moderación de texto estable

1. Mapeo
- Punto 1: `internal/negocios/horario.go` (`AbreEntre`) y `internal/negocios/aperturas.go` (`Aperturas`), `internal/favoritos/avisos.go` (tarea `AvisoAbierto`, `UsuariosDe`), `internal/notificaciones/{model,categoria,agrupador}.go` (`KindFavoriteOpen`, interruptor, `OnceTope`), `internal/usuarios/repository.go` y `internal/usuarios/account/{dto,service}.go` (`favoritos_abiertos`), `cmd/api/avisos.go`.
- Punto 2: `internal/postales/{dto,postales,repository}.go` (`momento_id` del dueño).
- Punto 3: `internal/ia/{modelo,gemini,guardia}.go` (`Determinista`, `ErrSaturado`), `internal/moderacion/{texto,moderacion}.go` (caché, reintento, registro), `cmd/api/resenas.go` (caché al conectar).

2. Guardarraíles
- Fail-closed intacto: sin modelo y sin caché, el texto queda en revisión.
- Sin índices, variables ni migraciones nuevas; sin Redis para el aviso.
- `momento_id` solo al dueño; `/personas` con la cuenta propia sigue 404.

3. Secuencia
1. Spec con el diseño del aviso (lo valida Osmar).
2. `momento_id` y su prueba de integración (reproduce el caso).
3. Moderación determinista.
4. Aviso de favorito abierto.
5. Pruebas, contrato, `docs/endpoints.md`, `Memoria.md`.

4. Verificación
- build, vet, Unit y golangci-lint en local; Integration y Contract de lo cambiado en Docker `golang:1.27.3` con `-p 1`; el resto en el CI del PR.
