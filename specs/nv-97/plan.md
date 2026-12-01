# plan.md — NV-97 `plan_id` de los momentos para quien puede abrir el plan

1. Mapeo
- `internal/postales/momentos.go` (`planAbierto`, `planDeAmistad`, `planDePagina`, `respuestaMomento`), `internal/postales/dto.go`, `docs/endpoints.md`.

2. Guardarraíles
- Sin rutas, índices, variables ni formas nuevas; las reglas copian `planes.Service.Get`.

3. Secuencia
1. Regla de lectura del plan en postales.
2. Prueba de integración.
3. Documentos y `Memoria.md`.

4. Verificación
- build, vet, Unit y lint en local (Docker `golang:1.27.3`); Integration, Contract y Security de momentos y postales en Docker; el resto en el CI del PR.
