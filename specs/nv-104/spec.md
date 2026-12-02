# NV-104 — Borrado de cuenta inmediato y «usuario no encontrado»

## 1. Objetivo
El equipo pidió que eliminar la cuenta sea instantáneo (sin los 30 días de gracia de NV-05) y que quien tenía relación con la cuenta borrada la vea como «usuario no encontrado», como en Instagram. **Depende de**: NV-05 (registro de `Purger` y trabajo nocturno), NV-56 (baja del negocio con `reservas_futuras`), NV-57 y NV-87 (chat de grupo y directos), NV-62 (reseñas anónimas).

## 2. Alcance / No-alcance
- **Dentro:** borrado en el momento con todos los `Purger`; reintento nocturno de lo que falle; sin login ni cancelación; 409 para el comerciante con reservas futuras; 404 uniforme del perfil; autor genérico en el chat de grupo y en las conversaciones directas.
- **Fuera:** cambiar qué se conserva (reseñas anónimas con texto y calificación, `pagos` y `liquidaciones` 5 años por el CFF, mensajes de chat vaciados como «Mensaje eliminado»); cerrar la cuenta Express de Stripe Connect (queda en Stripe, ver §5); las pantallas de la app.

## 3. Contratos API
| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| DELETE | `/api/v1/usuarios/yo` con `{confirmacion: "ELIMINAR"}` → **204 sin cuerpo** (antes 202 `{eliminar_en}`) | JWT, dueño | global | 204/400/401/403/409/422 |
| POST | `/api/v1/usuarios/yo/cancelar-eliminacion` → **se retira** | — | — | — |
| GET | `/api/v1/personas/{id}` de una cuenta borrada o en borrado → el mismo 404 «persona no encontrada» que un id que nunca existió (el código ya lo hacía; ahora se prueba con un examigo) | JWT | perfil | 404 |
| GET | `/api/v1/grupos/{id}/mensajes` → mensaje de autor borrado: `autor{nombre: "Usuario de Wherever"}` sin `id` ni `foto_url` (antes sin `autor`) | JWT | global | 200 |
| GET | `/api/v1/conversaciones` → con la otra cuenta borrada: `otro{nombre: "Usuario de Wherever"}` sin `id` ni foto (antes `otro: null`) | JWT | global | 200 |

Reglas:
1. **Orden del borrado:** (a) `estado: eliminacion_pendiente` con `eliminar_en = ahora`; desde ese instante la cuenta no inicia sesión (el mismo 401 que credenciales inválidas) ni sale en búsquedas, sugerencias, perfiles ni como autor, porque todas esas consultas piden `estado: activo`; (b) cierra todas las sesiones y revoca los JWT vivos; (c) corre los `Purger` con un contexto que no se corta si la app se desconecta. El documento de `usuarios` se borra al final (`Registry.RegisterLast`) y solo si los demás módulos terminaron bien.
2. **Falla parcial:** la respuesta sigue siendo 204; se registra `evento: borrado_incompleto` y la cuenta queda marcada, así que el trabajo nocturno (`DueForDeletion`, `eliminar_en ≤ ahora`) la reintenta cada noche hasta terminar. Repetir `DELETE /usuarios/yo` con un token aún vivo también reintenta (204).
3. **Comerciante:** si algún negocio no eliminado suyo tiene reservas activas (`bloqueada`, `pendiente`, `confirmada`) desde ahora, 409 `reservas_futuras` y no se toca nada, igual que `DELETE /negocios/{id}` (NV-56). Sin reservas futuras, el `Purger` de `negocios_alta` da de baja sus negocios (dejan de verse y avisan a los observadores) y el del expediente borra INE, comprobante y CLABE.
4. **Lo conservado:** reseñas con texto y calificación quedan sin autor ni fotos (`autor{nombre_usuario: "Usuario de Wherever"}`, NV-62); los mensajes del chat de grupo y directos quedan vacíos como «Mensaje eliminado», con el autor genérico en el de grupo; momentos, postales, planes, comentarios y reacciones se borran (NV-05/63/83). Ningún autor genérico lleva id navegable.
5. **Sin gracia:** se retiran `ARCO_DIAS_GRACIA`, `CancelDeletion` y la ruta de cancelar.

## 4. Modelo de datos
Sin colecciones ni índices nuevos. `usuarios.estado = eliminacion_pendiente` pasa a significar «borrado en curso» y `eliminar_en` la hora del pedido; usa el índice existente `ix_eliminacion`.

## 5. Seguridad
- No se revela que la cuenta existió: perfil 404 idéntico, login 401 idéntico, autor genérico sin id.
- Solo la propia cuenta: el `sub` del JWT; sin token = 401; cuenta bloqueada = 403.
- El log del borrado incompleto lleva el módulo y el error, nunca correo ni nombre.
- **Stripe Connect:** la cuenta Express queda en Stripe con su saldo; Stripe sigue pagando lo pendiente a la CLABE registrada y la persona entra a su panel de Stripe con su correo. En Wherever el negocio queda dado de baja (`eliminado_en`) y `pagos`/`liquidaciones` se conservan 5 años sin datos personales. Cerrar también la cuenta de Stripe iría en otra spec.

## 6. Tests / Gates
- **Unit:** `internal/privacidad/registry_test.go` (`TestRegistry_LastRunsOnlyWhenEverythingElseSucceeded`, `TestRegistry_LastRunsAfterTheOthers`); `internal/usuarios/repository_test.go` (`TestCanSignIn`); `internal/chat/dto_test.go` y `internal/chat/directos_test.go` (autor genérico sin id).
- **Integration:** `tests/integration/borrado_inmediato_test.go` (`TestBorradoInmediato_ExamigoVeUsuarioNoEncontrado`: sin documento en MongoDB ni amistad, sin nodo en Neo4j, fuera de la lista de amigos y el mismo 404 que un id inexistente; `TestBorradoInmediato_ComercianteConReservasFuturas`: 409 y después 204 con el negocio dado de baja); `tests/integration/usuarios_test.go` (`TestUsuarios_DeleteIsImmediate`: 204, sesión revocada 401, login igual que una cuenta inexistente); `tests/integration/usuarios_service_test.go` (`TestUsuariosService_DeletionNeedsELIMINARAndIsImmediate` y reintento nocturno de una cuenta marcada); `tests/integration/chat_test.go` (autor genérico tras la purga).
- **Security:** `tests/security/usuarios_security_test.go` (`TestUsuariosSecurity_DeletionInvalidatesOldTokens`, `TestUsuariosSecurity_DeletionInProgressOnlyRetries`, `TestUsuariosSecurity_DeletionOnlyOwnAccount`).
- **Contract:** `usuarios/eliminar_204` reemplaza a `usuarios/eliminar_202`; se retira `usuarios/cancelar_eliminacion_200`.

## 7. Plan de entrega
- Quitar `ARCO_DIAS_GRACIA` del `.env` de las dos instancias es opcional (ya no se lee).
- Las cuentas que hoy estén en `eliminacion_pendiente` con fecha futura se borran cuando venza su fecha, como antes. Para adelantarlas: poner `eliminar_en` en la fecha actual en MongoDB y esperar al trabajo nocturno.
- La app móvil debe aceptar 204 en el borrado, quitar «Cancelar eliminación» y mostrar el autor genérico (resumen en el PR).

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-02), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
