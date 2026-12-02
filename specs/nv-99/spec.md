# NV-99 — Página del enlace de «Exportar mis datos»

## 1. Objetivo
El correo de la exportación (D-2, nv-05/nv-06) llevaba a `{APP_LINK_BASE}/exportacion#token=…`, una ruta que el servidor no atiende (404): nadie podía descargar su copia de datos desde el correo. Esta spec agrega la página que canjea el enlace. **Depende de**: NV-05 (exportación), NV-06 (correo), NV-98 (mismo patrón de página pública bajo `/api/v1`).

## 2. Alcance / No-alcance
- **Dentro:** `GET /api/v1/usuarios/exportaciones/pagina` con su script; CSP propia de la página; el enlace del correo hacia ella.
- **Fuera:** cambios a `POST /usuarios/exportaciones/descargar` (forma, límites, errores); App Links.

## 3. Contratos API
| Método | Ruta | Auth | Rate | Códigos |
|---|---|---|---|---|
| GET | `/api/v1/usuarios/exportaciones/pagina` → página HTML con el botón «Descargar mis datos» | pública | global | 200 |

- El correo arma `{APP_LINK_BASE}/api/v1/usuarios/exportaciones/pagina#token=…` (`mailer.ExportPagePath`).
- El script lee el token del fragmento, lo quita de la barra (`history.replaceState`) y, al tocar el botón, hace `POST /api/v1/usuarios/exportaciones/descargar` con `{token}`; 200 = descarga `mis-datos-wherever.json` (Blob + enlace); 400/410/422 = «el enlace venció o ya se usó»; 429 = «espera un minuto»; otro error o sin red = reintentar.

## 4. Modelo de datos
Sin cambios ni índices nuevos.

## 5. Seguridad
- El token no llega al servidor al abrir la página (fragmento), no va en la URL del canje (va en el cuerpo), sale de la barra y del historial al cargar, no se escribe en la consola y se olvida tras el canje.
- El canje espera al botón: un precargador de enlaces del correo no gasta el token de un solo uso.
- CSP de la página (`middleware.PageCSP`): `default-src 'none'; script-src 'sha256-…'; style-src 'sha256-…'; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'`. Los hashes se calculan del contenido embebido, sin `unsafe-inline` ni CDN. El resto de rutas sigue con la estricta.
- `Cache-Control: no-store`; `<meta name="referrer" content="no-referrer">` y `referrerPolicy: 'no-referrer'` en el `fetch`.
- Compresión: la página y el `POST` de descarga no llevan tokens en la respuesta, así que siguen como antes (comprimibles). El `POST` devuelve datos personales de quien tiene el enlace, pero no refleja nada que un tercero controle, que es lo que necesita un ataque de tamaño (BREACH).

## 6. Tests / Gates
- **Unit:** `internal/usuarios/account/export_page_test.go` (el hash de la CSP corresponde al script exacto de la página; el canje espera al clic y el token no va a la URL ni a la consola); `internal/http/middleware/security_headers_test.go` `TestPageCSP_OnlyTheEmbeddedScriptAndStyle`; `internal/platform/mailer` (`TestLinks_TokenGoesInTheFragment`, `FuzzLinkToken`) con la ruta nueva.
- **Integration:** `tests/integration/usuarios_test.go` `TestUsuarios_PaginaDeExportacion` (200 HTML, `no-store`, CSP nueva, sin sesión); `tests/integration/mailer_test.go` (el correo real en Mailpit apunta a `mailer.ExportPagePath`).
- **Security:** `tests/security/usuarios_security_test.go` `TestUsuariosSecurity_PaginaDeExportacionCSP` (CSP exacta, sin reflejar la consulta, `DENY` y `nosniff`).

## 7. Plan de entrega
Sin índices ni variables. Tras desplegar, `curl -I {APP_LINK_BASE}/api/v1/usuarios/exportaciones/pagina` = 200. Los enlaces enviados antes del despliegue (vigentes 24 h) siguen apuntando a `/exportacion`: quien lo necesite pide otra copia desde la app.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-01), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
