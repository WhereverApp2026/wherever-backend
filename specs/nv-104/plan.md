# plan.md — NV-104 Borrado de cuenta inmediato y «usuario no encontrado»

1. Mapeo
- `internal/usuarios/account/borrado.go` (`RequestDeletion`, `BloqueoBorrado`), `internal/usuarios/account/{service,handler,dto}.go`, `internal/usuarios/{repository,guard}.go` (`CanSignIn`, `NombreAnonimo`), `internal/privacidad/registry.go` (`RegisterLast`), `internal/negocios/alta/bloqueo.go`, `internal/chat/{dto,directos_dto}.go`, `internal/resenas/model.go`, `internal/platform/config/config.go` (sin `ARCO_DIAS_GRACIA`), `cmd/api/main.go`, `internal/testutil/authtest/authtest.go`, `configs/.env.example`, `docs/endpoints.md`.

2. Guardarraíles
- Sin índices ni colecciones nuevas; lo que se conserva no cambia.
- El documento del usuario es lo último que se borra, para que la falla parcial se reintente.

3. Secuencia
1. Registro con `RegisterLast` y borrado en el momento.
2. Sin login ni cancelación; 409 `reservas_futuras`.
3. Autor genérico en chat de grupo y directos.
4. Pruebas, contrato, documentos y `Memoria.md`.

4. Verificación
- build, vet, Unit y lint en local (Docker `golang:1.27.3`); Integration y Security de lo nuevo en Docker con `-p 1`; el resto en el CI del PR.
