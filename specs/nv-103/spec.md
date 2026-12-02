# NV-103 — Dominio nuevo de OpenRouteService

## 1. Objetivo
Con `ORS_API_KEY` cargada en el servidor, `GET /api/v1/geo/ruta` seguía respondiendo `fuente: estimada`. El `WARN` `ruta_estimada` traía `motivo: proveedor` y `estado: 410`. HeiGIT retiró `api.openrouteservice.org`: está obsoleto desde el 2026-04-28 y responde 410 «Deprecated HeiGIT API URL» desde el 2026-11-24. La API sigue en `https://api.heigit.org/openrouteservice`, con las mismas rutas (`/v2/directions/{perfil}/geojson`) y la misma llave en `Authorization`.

**Depende de:** NV-102 (rutas con ORS).

## 2. Alcance / No-alcance
- **Dentro:** `rutas.ORSURL` apunta al dominio nuevo; `.env.example` e `infra/aws-dev/README.md` lo dicen; Unit que fija la URL.
- **Fuera:** cambios de contrato, del doble `rutastest`, de la caché o del tope diario.

## 3. Contratos API
Sin rutas ni formas nuevas. `GET /api/v1/geo/ruta` vuelve a dar `fuente: ors` con geometría y pasos en `a_pie`, `auto` y `bicicleta`.

## 4. Modelo de datos
Sin cambios, sin índices.

## 5. Seguridad y operación
- La llave sigue solo en la cabecera `Authorization`, por HTTPS; el dominio nuevo es del mismo proveedor (HeiGIT).
- Mitigación aplicada antes de esta spec (2026-12-02): `/wherever/dev/ORS_API_URL` (String) con el dominio nuevo en SSM y recarga de las dos instancias; el servidor es `staging`, donde la variable se acepta. Con esta spec desplegada el parámetro sobra y puede borrarse.

## 6. Tests / Gates
- **Unit:** `internal/rutas/ors_url_test.go` `TestORSURL_DominioDeHeiGIT`.
- **Integration/Security/Contract:** sin cambios; usan el doble por `ORS_API_URL`. Los corre el CI del PR.
- **Verificación real (2026-12-02):** desde la instancia a, `POST https://api.heigit.org/openrouteservice/v2/directions/{foot-walking,driving-car}/geojson` con la llave = 200; `GET /geo/ruta` en las dos instancias = `fuente: ors` (a pie 19 pasos, auto 10), transporte público estimado.

## 7. Plan de entrega
Sin índices ni variables. Tras desplegar, `GET /geo/ruta` sigue en `fuente: ors`; entonces se puede borrar `/wherever/dev/ORS_API_URL` y recargar.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-02), ejecutada el mismo día; falta la firma del revisor.
