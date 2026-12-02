# plan.md — NV-103 Dominio nuevo de OpenRouteService

1. Mapeo
- `internal/rutas/ors.go` (`ORSURL`), `internal/rutas/ors_url_test.go`, `configs/.env.example`, `infra/aws-dev/README.md`, `Memoria.md`.

2. Guardarraíles
- Mismo proveedor y mismas rutas; la llave solo en `Authorization`. Sin variables ni índices.

3. Secuencia
1. Cambiar `ORSURL` y fijarla con un Unit.
2. `.env.example`, README de infraestructura, spec y `Memoria.md`.

4. Verificación
- build, vet, Unit y lint en Docker `golang:1.27.3`; el resto en el CI del PR.
