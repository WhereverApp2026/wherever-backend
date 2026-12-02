# NV-102 — Rutas paso a paso para «Cómo llegar» y «Navegación»

## 1. Objetivo
La app Android necesita indicaciones reales para las pantallas 65 «Cómo llegar» y 66 «Navegación». Hoy el backend no tiene proveedor de rutas: los tiempos entre paradas y al punto de encuentro se estiman con línea recta × factor de calle (`internal/planes`, `internal/grupos/extras.go`). Decisión del usuario (opción 1 de las tres del equipo de la app): **el backend llama a OpenRouteService (ORS)** para que la llave no viaje en el APK; la app pide la ruta con Retrofit y la dibuja con osmdroid.

**Depende de:** NV-04/05 (JWT y cuenta activa), NV-11 (presupuesto de Redis), NV-25 (patrón del clima: proveedor externo con caché en memoria), NV-30 (movilidades y velocidades de los planes).

## 2. Alcance / No-alcance
- **Dentro:** `GET /api/v1/geo/ruta`; cliente de ORS Directions v2; caché y tope diario en memoria por instancia; respaldo estimado; límite por persona; variables `ORS_API_KEY`, `ORS_API_URL`, `ORS_LIMITE_DIA`; doble `internal/testutil/rutastest`.
- **Fuera:** recalcular los traslados de los planes y del punto de encuentro con ORS (siguen estimados: cada plan pediría varias rutas y gastaría la cuota); rutas con más de dos puntos; transporte público real (ORS no lo tiene); búsqueda de domicilios (`/geo/direcciones` sigue diferida); seguimiento en vivo (la app recalcula pidiendo otra ruta).

## 3. Contratos API
`GET /api/v1/geo/ruta?desde=lat,lng&hasta=lat,lng&modo=a_pie|auto|bicicleta|transporte_publico` — JWT, cuenta activa, `rate:ruta:{usuario}` 60 por hora.
- `modo` usa el catálogo de movilidades de los planes; vacío = `a_pie`. Perfiles de ORS: `a_pie` → `foot-walking`, `auto` → `driving-car`, `bicicleta` → `cycling-regular`.
- **200** `{fuente, modo, distancia_m, duracion_s, geometria, pasos[{instruccion, distancia_m, duracion_s, maniobra, punto}]}`, `Cache-Control: no-store`. Distancias en metros y duraciones en segundos, enteros.
  - `fuente`: `ors` o `estimada`.
  - `geometria`: lista de puntos `[lat, lng]` (5 decimales), el orden de `GeoPoint` de osmdroid: se dibuja con `Polyline.setPoints` sin decodificar nada. Se eligió sobre la polilínea codificada porque osmdroid no trae decodificador (está en osmbonuspack) y la respuesta ya va comprimida.
  - `pasos`: instrucciones en español de ORS. `maniobra` traduce el `type` de ORS para el ícono: `izquierda`, `derecha`, `izquierda_cerrada`, `derecha_cerrada`, `izquierda_ligera`, `derecha_ligera`, `recto`, `entrar_glorieta`, `salir_glorieta`, `vuelta_en_u`, `llegada`, `salida`, `mantener_izquierda`, `mantener_derecha` (uno desconocido = `recto`). `punto` es donde empieza el paso, `[lat, lng]`, para medir la distancia a la siguiente maniobra en «Navegación».
- **Estimada** (`fuente: estimada`): línea recta × `planes.StreetFactor` (1,3) con `planes.DefaultVelocidades()` (a pie 4,5 km/h, bici 12, auto 25, transporte 18); `pasos: []` y `geometria` con los dos extremos (la app la dibuja punteada). Se da cuando:
  - `modo=transporte_publico` (decisión: 200 estimada, no 422; la app muestra el tiempo aproximado sin pasos);
  - no hay `ORS_API_KEY`;
  - ORS falla, tarda más de 5 s, da 429 o no encuentra ruta (un punto lejos de toda calle);
  - la instancia llegó a `ORS_LIMITE_DIA`.
- **422** `validacion` con `campos[]`: `desde` o `hasta` ausentes, sin la forma `lat,lng`, fuera de rango o NaN; `modo` fuera del catálogo; más de **100 km** en línea recta entre los puntos.
- **401** sin JWT o inválido; **403** cuenta en eliminación pendiente; **429** con `Retry-After` al pasar 60 por hora. Nunca 5xx por ORS.
- **Nombre:** `/geo/ruta` y no `/geo/direcciones`, que sigue reservada (diferida) para buscar domicilios.

## 4. Modelo de datos
Sin colecciones ni índices. Nada de la ruta se guarda en MongoDB.

## 5. Seguridad y operación
- **Llave:** `ORS_API_KEY` (SecureString en SSM `/wherever/dev/ORS_API_KEY`) viaja solo en la cabecera `Authorization`, nunca en la URL. El logger oculta las llaves de ORS en cualquier texto (prefijo de organización en hexadecimal o dentro del JSON en base64). `ORS_API_URL` solo para el doble; en prod no se acepta.
- **Privacidad:** a ORS solo viajan las dos coordenadas, redondeadas a 4 decimales (~11 m). No se registran coordenadas en el log (solo `modo`, `motivo` y `estado`).
- **Caché:** en memoria por instancia (no en Redis: Upstash cobra cada comando), llave = modo + puntos a 4 decimales, 1 h, 512 entradas. Se eligieron 4 decimales y no 3 (~110 m): con 3, una ruta a pie podía empezar a una cuadra de la persona; el uso que más se repite (reabrir la pantalla o recalcular desde el mismo lugar) sigue acertando.
- **Tope global:** `ORS_LIMITE_DIA` llamadas por día UTC **por instancia**, en memoria (800 por defecto: con las dos instancias, 1600 = 80 % de las 2000 diarias del plan gratuito). Solo las llamadas reales a ORS cuentan; la caché no. Se descartó el contador en Redis: serían 3 comandos más por ruta sin caché (hasta ~144 000 al mes) sobre la cuota de 500 000, y pasarse no cuesta dinero: ORS responde 429 y cae en el respaldo.
- **Pausa:** tras 429, 5xx, 401/403 o plazo vencido no se llama a ORS por 1 min (con ORS caído, cada petición esperaría 5 s). 400/404 (punto sin calle) no pausa.
- **Log:** `WARN` `evento: ruta_estimada` con `motivo` (`cuota`, `proveedor`, `plazo`, `sin_ruta`, `pausa`, `limite_dia`). Sin llave y transporte público no avisan por petición; sin llave avisa una vez al arrancar.
- **Red:** las instancias ya salen por 443.

## 6. Tests / Gates
- **Unit:** `internal/rutas/rutas_test.go` (`TestPerfil_*`, `TestParsePunto`, `TestValidar`, `TestEstimar_*`, `TestManiobra`, `TestServicio_*`: llave en la cabecera y no en la URL, español con instrucciones, caché, respaldo por estado, pausa, plazo y tope diario); `internal/platform/logger` `TestLogger_LlaveDeORSDentroDeUnTextoSeOculta`; `TestEnvExample_IsValid` con las llaves nuevas.
- **Integration:** `tests/integration/geo_ruta_test.go` (`TestGeoRuta_ORSConPasosEnEspanol`, `TestGeoRuta_ORSCaidoResponde200Estimada`, `TestGeoRuta_TransportePublicoSeEstimaSinLlamarAORS`, `TestGeoRuta_SinTokenEs401`, `TestGeoRuta_CoordenadasMalasEs422`, `TestGeoRuta_LimitePorPersona`, `TestGeoRuta_NoGuardaCoordenadas`, `TestPresupuestoRedis_RutaNV102`: una ruta = lectura autenticada + ventana, con ORS y con respaldo).
- **Security:** `tests/security/geo_ruta_security_test.go` (401 con token ausente, vencido, sin firma o `alg none`; 403 cuenta pendiente; ni la llave ni las coordenadas en la respuesta o el log).
- **Contract:** `tests/contract/geo_ruta_contract_test.go` (`geo/ruta_ors_200`, `geo/ruta_estimada_200`, `geo/ruta_422`).

## 7. Plan de entrega
1. El usuario crea la cuenta de OpenRouteService y carga la llave en SSM (SecureString) `/wherever/dev/ORS_API_KEY`; `deploy-env.sh` lee `/wherever/dev/` por ruta, así que basta con reiniciar la API (o desplegar) para que la tome.
2. Sin la llave, la ruta responde `fuente: estimada` y la app funciona igual (sin pasos).
3. Tras activarla: `GET /api/v1/geo/ruta` con `modo=a_pie` debe dar `fuente: ors`; en CloudWatch, `evento: ruta_estimada` solo ante fallas.

## Aprobación
- **Estado:** 🚧 Borrador (2026-12-01), ejecutada el mismo día; falta la firma del revisor.
- **Revisores:** Osmar Reséndiz (pendiente de aprobar)
- [ ] Revisor 1 — fecha:
- [ ] CHECKLIST_PR.md OK
- [x] Sin conflicto con constitución
