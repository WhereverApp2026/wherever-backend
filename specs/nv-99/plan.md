# plan.md — NV-99 Página del enlace de «Exportar mis datos»

1. Mapeo
- `internal/usuarios/account/export_page.go` (página, script, estilo y handler), `internal/usuarios/account/handler.go` (ruta), `internal/http/middleware/security_headers.go` (`PageCSP`), `internal/platform/mailer/link.go` (`ExportPagePath`), `docs/endpoints.md`, `docs/seguridad.md`.

2. Guardarraíles
- Una ruta pública nueva sin datos; la CSP se relaja solo para esa página y solo con hashes. Sin índices ni variables.

3. Secuencia
1. `PageCSP` en middleware.
2. Página y ruta en `account`; el enlace del correo hacia ella.
3. Pruebas Unit, Integration y Security; documentos y `Memoria.md`.

4. Verificación
- build, vet, Unit y lint en local (Docker `golang:1.27.3`); Integration de usuarios y correo y Security de usuarios en Docker; el resto en el CI del PR.
