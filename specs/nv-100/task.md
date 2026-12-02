# task.md — NV-100 Peticiones a Gemini sin texto y vectores de negocios aprobados desde la app

## Fase 0 — Preparación
- [x] T00 Spec en Borrador; rama `nv-100-ia-vectores` contra `main`.

## Fase 1 — Gemini sin texto
- [x] T01 `armar` sin partes vacías (al menos una parte con texto) y prueba Unit que serializa la petición.
- [x] T02 `apperr.Error.Expected`: 503 previsto por la spec como WARN.
- [x] T03 Título de plantilla en cupones; 503 esperado en reseñas.

## Fase 2 — Vectores
- [x] T04 `Recalculador.RefrescarNegocio` y `negocios.Service.RefrescarVector`.
- [x] T05 Refresco al aprobar, aprobar cambios, editar descripción o giro, pausar, reanudar, baja y ARCO.

## Fase 3 — Cierre
- [x] T06 Pruebas de integración; `docs/endpoints.md`; `Memoria.md`.
