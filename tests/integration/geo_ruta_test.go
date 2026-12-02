package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/rutas"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/authtest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/rutastest"
)

// Rutas paso a paso (nv-102) contra el doble de OpenRouteService.
const rutaGeo = "/api/v1/geo/ruta?desde=19.432608,-99.133209&hasta=19.435226,-99.141223"

func newGeoRuta(t *testing.T, email string) (*authtest.Env, string) {
	t.Helper()
	env := authEnv(t)
	env.ClearRateLimits(t)
	env.Rutas.Reset()
	return env, registerHTTP(t, env.App(), email)
}

func TestGeoRuta_ORSConPasosEnEspanol(t *testing.T) {
	env, token := newGeoRuta(t, "ruta-feliz@example.com")
	resp := sendJSON(t, env.App(), http.MethodGet, rutaGeo+"&modo=auto", nil, token)
	requireStatus(t, resp, http.StatusOK)
	assert.Equal(t, "no-store", resp.Header.Get("Cache-Control"))
	out := decode(t, resp)
	assert.Equal(t, rutas.FuenteORS, out["fuente"])
	assert.Equal(t, "auto", out["modo"])
	assert.InDelta(t, 1235, out["distancia_m"], 0)
	geo, _ := out["geometria"].([]any)
	require.Len(t, geo, 3)
	assert.Equal(t, []any{19.4326, -99.1332}, geo[0], "[lat, lng]")
	pasos, _ := out["pasos"].([]any)
	require.Len(t, pasos, 3)
	primero, ok := pasos[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Diríjase al este por Avenida Juárez", primero["instruccion"])

	pedidos := env.ORS.Pedidos()
	require.Len(t, pedidos, 1)
	assert.Equal(t, "driving-car", pedidos[0].Perfil)
	assert.Equal(t, rutastest.Llave, pedidos[0].Autorizacion)
	assert.Empty(t, pedidos[0].Consulta)

	requireStatus(t, sendJSON(t, env.App(), http.MethodGet, rutaGeo+"&modo=auto", nil, token), http.StatusOK)
	assert.Len(t, env.ORS.Pedidos(), 1, "la segunda sale de la caché")
}

func TestGeoRuta_ORSCaidoResponde200Estimada(t *testing.T) {
	env, token := newGeoRuta(t, "ruta-respaldo@example.com")
	env.ORS.Fallar(http.StatusServiceUnavailable)
	resp := sendJSON(t, env.App(), http.MethodGet, rutaGeo, nil, token)
	requireStatus(t, resp, http.StatusOK)
	out := decode(t, resp)
	assert.Equal(t, rutas.FuenteEstimada, out["fuente"])
	assert.Equal(t, "a_pie", out["modo"], "sin modo = a pie")
	assert.Equal(t, []any{}, out["pasos"])
	assert.Len(t, out["geometria"], 2, "línea recta")
	assert.Positive(t, out["duracion_s"])
	assert.Contains(t, env.Logs.String(), "ruta_estimada")
	assert.NotContains(t, env.Logs.String(), "19.4326", "sin coordenadas en el log")
	assert.NotContains(t, env.Logs.String(), rutastest.Llave)
}

func TestGeoRuta_TransportePublicoSeEstimaSinLlamarAORS(t *testing.T) {
	env, token := newGeoRuta(t, "ruta-transporte@example.com")
	out := decode(t, sendJSON(t, env.App(), http.MethodGet, rutaGeo+"&modo=transporte_publico", nil, token))
	assert.Equal(t, rutas.FuenteEstimada, out["fuente"])
	assert.Equal(t, "transporte_publico", out["modo"])
	assert.Empty(t, env.ORS.Pedidos())
}

func TestGeoRuta_SinTokenEs401(t *testing.T) {
	env, _ := newGeoRuta(t, "ruta-401@example.com")
	requireStatus(t, sendJSON(t, env.App(), http.MethodGet, rutaGeo, nil, ""), http.StatusUnauthorized)
	assert.Empty(t, env.ORS.Pedidos())
}

func TestGeoRuta_CoordenadasMalasEs422(t *testing.T) {
	env, token := newGeoRuta(t, "ruta-422@example.com")
	for _, q := range []string{
		"",
		"?desde=19.43,-99.13",
		"?desde=91,-99.13&hasta=19.43,-99.14",
		"?desde=19.43&hasta=19.43,-99.14",
		"?desde=19.43,-99.13&hasta=19.43,-99.14&modo=avion",
		"?desde=19.4326,-99.1332&hasta=20.6597,-103.3496", // a más de 100 km
	} {
		requireStatus(t, sendJSON(t, env.App(), http.MethodGet, "/api/v1/geo/ruta"+q, nil, token), http.StatusUnprocessableEntity)
	}
	assert.Empty(t, env.ORS.Pedidos())
}

func TestGeoRuta_LimitePorPersona(t *testing.T) {
	env, token := newGeoRuta(t, "ruta-limite@example.com")
	for range rutas.LimiteRuta {
		requireStatus(t, sendJSON(t, env.App(), http.MethodGet, rutaGeo, nil, token), http.StatusOK)
	}
	over := sendJSON(t, env.App(), http.MethodGet, rutaGeo, nil, token)
	requireStatus(t, over, http.StatusTooManyRequests)
	assert.NotEmpty(t, over.Header.Get("Retry-After"))

	otra := registerHTTP(t, env.App(), "ruta-limite-otra@example.com")
	requireStatus(t, sendJSON(t, env.App(), http.MethodGet, rutaGeo, nil, otra), http.StatusOK)
}

// Nada de la ruta se guarda: ni la consulta ni las coordenadas llegan a MongoDB.
func TestGeoRuta_NoGuardaCoordenadas(t *testing.T) {
	env, token := newGeoRuta(t, "ruta-privacidad@example.com")
	requireStatus(t, sendJSON(t, env.App(), http.MethodGet, rutaGeo, nil, token), http.StatusOK)
	names, err := env.Mongo.DB().ListCollectionNames(t.Context(), bson.D{})
	require.NoError(t, err)
	for _, name := range names {
		n, err := env.Mongo.DB().Collection(name).CountDocuments(t.Context(), bson.D{{Key: "$or", Value: bson.A{
			bson.D{{Key: "desde", Value: bson.D{{Key: "$exists", Value: true}}}},
			bson.D{{Key: "geometria", Value: bson.D{{Key: "$exists", Value: true}}}},
		}}})
		require.NoError(t, err)
		assert.Zero(t, n, name)
	}
}

// Una ruta cuesta la lectura autenticada más la ventana por persona: la caché y el tope diario
// viven en memoria y no gastan comandos de Redis.
func TestPresupuestoRedis_RutaNV102(t *testing.T) {
	env, token := newGeoRuta(t, "ruta-presupuesto@example.com")
	app := env.App()
	read := commandsOf(t, func() {
		requireStatus(t, sendJSON(t, app, http.MethodGet, "/api/v1/usuarios/yo", nil, token), http.StatusOK)
	})
	window := commandsOf(t, func() {
		requireStatus(t, sendJSON(t, app, http.MethodGet, "/api/v1/personas/buscar?q=nadie", nil, token), http.StatusOK)
	}) - read
	require.Positive(t, window)
	assert.Equal(t, read+window, commandsOf(t, func() {
		requireStatus(t, sendJSON(t, app, http.MethodGet, rutaGeo, nil, token), http.StatusOK)
	}), "ORS")
	env.ORS.Fallar(http.StatusTooManyRequests)
	assert.Equal(t, read+window, commandsOf(t, func() {
		requireStatus(t, sendJSON(t, app, http.MethodGet, rutaGeo+"&modo=bicicleta", nil, token), http.StatusOK)
	}), "respaldo")
}
