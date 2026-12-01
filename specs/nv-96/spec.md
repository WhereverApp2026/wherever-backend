# NV-96 — Configuración de reservas en «Mis negocios»

## 1. Objetivo
El dueño no tenía forma de leer su configuración de reservas: `PUT /negocios/{id}/reservas-config` pide el objeto completo, pero ninguna ruta de lectura del dueño lo devolvía (solo `PATCH /negocios/{id}` como respuesta de una edición). La app, al guardar el cupo, mandaba valores por defecto (anticipo 0, cancelación flexible, confirmación automática) y borraba lo que el dueño tenía; si había apagado las reservas, se volvían a encender. Esta spec agrega `reservas_config` a la respuesta del negocio del alta, que es la que lee `GET /negocios/mios`. **Origen**: issue #164 (móvil). **Depende de**: NV-55 (alta), NV-56 (panel y reservas-config).

## 2. Alcance / No-alcance
- **Dentro:** campo `reservas_config` en la respuesta del negocio del alta (`NegocioResponse`), pruebas y documentos.
- **Fuera:** cambiar `PUT /negocios/{id}/reservas-config` a parcial (sigue completo, con `If-Match`).

## 3. Contratos API
| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| GET | `/api/v1/negocios/mios` → `{items[negocio del alta]}`; cada negocio trae `reservas_config` (`negocios.ReservasConfig`, igual que en `PATCH /negocios/{id}`) o `null` si aún no se guarda | JWT comerciante | global | 200/401/403 |

- El campo siempre va en la respuesta (`null` antes de guardar). Como `NegocioResponse` es la misma forma del alta, también aparece en crear, los pasos del alta, enviar a revisión y la decisión del administrador; no lleva datos sensibles.

## 4. Modelo de datos
Sin cambios: se lee `negocios.reservas_config`, que ya existe. Sin índices nuevos.

## 5. Seguridad
- Solo el dueño (comerciante) ve `/negocios/mios`, y solo sus negocios. La configuración no tiene datos personales ni del expediente.

## 6. Tests / Gates
- **Integration:** `tests/integration/negocios_panel_test.go` (`TestNegociosPanel_ReservasConfigYQR`): `null` antes de guardar; después de `PUT`, `/negocios/mios` devuelve la configuración completa (cupo, confirmación, `permite_cambios`).
- **Contract:** `negocios/alta_crear_201` recapturado con `reservas_config: null` (único cambio de forma).

## 7. Plan de entrega
Sin índices ni variables. La app ya lee el campo; no requiere cambio en el móvil.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-01), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
