# plan.md — NV-96 Configuración de reservas en «Mis negocios»

1. Mapeo
- `internal/negocios/alta/dto.go` (`NegocioResponse` y `negocioResponse`), `docs/endpoints.md`, contrato `negocios/alta_crear_201`.

2. Guardarraíles
- Sin rutas, índices ni variables; un solo campo nuevo, siempre presente.

3. Secuencia
1. Campo en la respuesta.
2. Prueba de integración y recaptura del contrato.
3. Documentos y `Memoria.md`.

4. Verificación
- build, vet, Unit y lint en local (Docker `golang:1.27.3`); Integration y Contract de negocios en Docker; el resto en el CI del PR.
