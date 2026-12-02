package rutas_test

import (
	"bytes"
	"errors"
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WhereverApp2026/wherever-backend/internal/rutas"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/apperr"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/rutastest"
)

var (
	zocalo = rutas.Punto{Lat: 19.432608, Lng: -99.133209}
	bellas = rutas.Punto{Lat: 19.435226, Lng: -99.141223}
)

func nuevo(t *testing.T, limite int) (*rutas.Servicio, *rutastest.Servidor, *time.Time, *bytes.Buffer) {
	t.Helper()
	srv := rutastest.Nuevo(t)
	now := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	var logs bytes.Buffer
	svc := rutas.NewServicio(rutas.NewORS(rutastest.Llave, srv.URL), limite, slog.New(slog.NewJSONHandler(&logs, nil))).
		WithClock(func() time.Time { return now })
	return svc, srv, &now, &logs
}

func TestPerfil_MapeaLasMovilidadesDeLosPlanes(t *testing.T) {
	for modo, perfil := range map[string]string{"a_pie": "foot-walking", "auto": "driving-car", "bicicleta": "cycling-regular"} {
		got, ok := rutas.Perfil(modo)
		assert.True(t, ok, modo)
		assert.Equal(t, perfil, got, modo)
	}
	_, ok := rutas.Perfil("transporte_publico")
	assert.False(t, ok, "ORS no tiene transporte público")
	assert.True(t, rutas.ModoValido("transporte_publico"))
	assert.False(t, rutas.ModoValido("avion"))
}

func TestParsePunto(t *testing.T) {
	p, err := rutas.ParsePunto(" 19.4326, -99.1332 ")
	require.NoError(t, err)
	assert.InDelta(t, 19.4326, p.Lat, 1e-9)
	assert.InDelta(t, -99.1332, p.Lng, 1e-9)
	for _, malo := range []string{"", "19.43", "a,b", "19.43;-99.13", "1e999,0"} {
		_, err := rutas.ParsePunto(malo)
		assert.ErrorIs(t, err, rutas.ErrFormato, malo)
	}
	for _, fuera := range []string{"91,0", "-90.0001,0", "0,180.5", "0,-181", "NaN,0"} {
		_, err := rutas.ParsePunto(fuera)
		assert.ErrorIs(t, err, rutas.ErrRango, fuera)
	}
}

func TestValidar(t *testing.T) {
	modo, desde, hasta, err := rutas.Validar("", "19.4326,-99.1332", "19.4352,-99.1412")
	require.NoError(t, err)
	assert.Equal(t, "a_pie", modo, "sin modo = a pie")
	assert.InDelta(t, 19.4326, desde.Lat, 1e-9)
	assert.InDelta(t, -99.1412, hasta.Lng, 1e-9)

	casos := map[string][3]string{
		"modo":      {"avion", "19.4,-99.1", "19.5,-99.1"},
		"desde":     {"auto", "19.4", "19.5,-99.1"},
		"hasta":     {"auto", "19.4,-99.1", "95,-99.1"},
		"distancia": {"auto", "19.4326,-99.1332", "20.6597,-103.3496"}, // CDMX a Guadalajara
	}
	for nombre, c := range casos {
		_, _, _, err := rutas.Validar(c[0], c[1], c[2])
		var ae *apperr.Error
		require.True(t, errors.As(err, &ae), nombre)
		assert.Equal(t, apperr.KindValidation, ae.Kind, nombre)
	}
}

func TestEstimar_LineaRectaPorFactorDeCalle(t *testing.T) {
	r := rutas.Estimar("a_pie", zocalo, bellas)
	assert.Equal(t, rutas.FuenteEstimada, r.Fuente)
	assert.Equal(t, "a_pie", r.Modo)
	km := rutas.DistanciaKm(zocalo, bellas) * 1.3
	assert.InDelta(t, km*1000, float64(r.DistanciaM), 1)
	assert.InDelta(t, km/4.5*3600, float64(r.DuracionS), 1)
	assert.Equal(t, [][2]float64{zocalo.LatLng(), bellas.LatLng()}, r.Geometria)
	assert.NotNil(t, r.Pasos)
	assert.Empty(t, r.Pasos)

	t18 := rutas.Estimar("transporte_publico", zocalo, bellas)
	assert.InDelta(t, km/18*3600, float64(t18.DuracionS), 1, "transporte público a 18 km/h")
}

func TestManiobra(t *testing.T) {
	assert.Equal(t, "derecha", rutas.Maniobra(1))
	assert.Equal(t, "llegada", rutas.Maniobra(10))
	assert.Equal(t, "recto", rutas.Maniobra(99))
	assert.Equal(t, "recto", rutas.Maniobra(-1))
}

func TestServicio_RutaDeORSEnEspanolYConLaLlaveEnLaCabecera(t *testing.T) {
	svc, srv, _, _ := nuevo(t, 10)
	r := svc.Ruta(t.Context(), "bicicleta", zocalo, bellas)

	assert.Equal(t, rutas.FuenteORS, r.Fuente)
	assert.Equal(t, "bicicleta", r.Modo)
	assert.Equal(t, 1235, r.DistanciaM)
	assert.Equal(t, 988, r.DuracionS)
	require.Len(t, r.Geometria, 3)
	assert.Equal(t, [2]float64{19.4326, -99.1332}, r.Geometria[0], "[lat, lng] con los 4 decimales que viajaron")
	require.Len(t, r.Pasos, 3)
	assert.Equal(t, "Gire a la derecha por Calle Madero", r.Pasos[1].Instruccion)
	assert.Equal(t, "derecha", r.Pasos[1].Maniobra)
	assert.Equal(t, r.Geometria[1], r.Pasos[1].Punto)

	pedidos := srv.Pedidos()
	require.Len(t, pedidos, 1)
	p := pedidos[0]
	assert.Equal(t, "cycling-regular", p.Perfil)
	assert.Equal(t, rutastest.Llave, p.Autorizacion)
	assert.Empty(t, p.Consulta, "la llave nunca va en la URL")
	assert.Equal(t, "es", p.Idioma)
	assert.True(t, p.Instrucciones)
	assert.Equal(t, [][2]float64{{-99.1332, 19.4326}, {-99.1412, 19.4352}}, p.Coordenadas, "solo las dos coordenadas, [lng, lat] redondeadas")
}

func TestServicio_CacheUnaHora(t *testing.T) {
	svc, srv, now, _ := nuevo(t, 10)
	svc.Ruta(t.Context(), "a_pie", zocalo, bellas)
	cerca := rutas.Punto{Lat: zocalo.Lat + 0.00002, Lng: zocalo.Lng}
	assert.Equal(t, rutas.FuenteORS, svc.Ruta(t.Context(), "a_pie", cerca, bellas).Fuente)
	assert.Len(t, srv.Pedidos(), 1, "misma celda de 4 decimales = caché")

	svc.Ruta(t.Context(), "auto", zocalo, bellas)
	assert.Len(t, srv.Pedidos(), 2, "otro modo, otra llave")

	*now = now.Add(rutas.Vigencia)
	svc.Ruta(t.Context(), "a_pie", zocalo, bellas)
	assert.Len(t, srv.Pedidos(), 3, "vencida")
}

func TestServicio_RespaldoSinLlamarAORS(t *testing.T) {
	srv := rutastest.Nuevo(t)
	var logs bytes.Buffer
	sinLlave := rutas.NewServicio(nil, 10, slog.New(slog.NewJSONHandler(&logs, nil)))
	assert.Equal(t, rutas.FuenteEstimada, sinLlave.Ruta(t.Context(), "a_pie", zocalo, bellas).Fuente)

	svc, srv2, _, _ := nuevo(t, 10)
	r := svc.Ruta(t.Context(), "transporte_publico", zocalo, bellas)
	assert.Equal(t, rutas.FuenteEstimada, r.Fuente)
	assert.Equal(t, "transporte_publico", r.Modo)
	assert.Empty(t, srv.Pedidos())
	assert.Empty(t, srv2.Pedidos())
	assert.Empty(t, logs.String(), "sin llave y transporte público son lo esperado: sin aviso")
}

func TestServicio_FallasDeORSEstimanYPausan(t *testing.T) {
	for _, c := range []struct {
		estado int
		motivo string
		pausa  bool
	}{
		{http.StatusTooManyRequests, rutas.MotivoCuota, true},
		{http.StatusInternalServerError, rutas.MotivoProveedor, true},
		{http.StatusForbidden, rutas.MotivoProveedor, true},
		{http.StatusNotFound, rutas.MotivoSinRuta, false},
	} {
		svc, srv, now, logs := nuevo(t, 10)
		srv.Fallar(c.estado)
		r := svc.Ruta(t.Context(), "auto", zocalo, bellas)
		assert.Equal(t, rutas.FuenteEstimada, r.Fuente, c.estado)
		assert.Equal(t, "auto", r.Modo)
		assert.Contains(t, logs.String(), `"motivo":"`+c.motivo+`"`, c.estado)
		assert.NotContains(t, logs.String(), "19.43", "sin coordenadas en el log")

		srv.Reiniciar()
		otra := svc.Ruta(t.Context(), "auto", zocalo, bellas)
		if c.pausa {
			assert.Equal(t, rutas.FuenteEstimada, otra.Fuente, "en pausa no se llama: %d", c.estado)
			assert.Empty(t, srv.Pedidos())
			*now = now.Add(rutas.Pausa)
			assert.Equal(t, rutas.FuenteORS, svc.Ruta(t.Context(), "auto", zocalo, bellas).Fuente, "tras la pausa")
		} else {
			assert.Equal(t, rutas.FuenteORS, otra.Fuente, "un punto sin calle no pausa a ORS")
		}
	}
}

func TestServicio_ORSLentoEstima(t *testing.T) {
	svc, srv, _, logs := nuevo(t, 10)
	svc.WithPlazo(50 * time.Millisecond)
	srv.Tardar(time.Second)
	assert.Equal(t, rutas.FuenteEstimada, svc.Ruta(t.Context(), "a_pie", zocalo, bellas).Fuente)
	assert.Contains(t, logs.String(), `"motivo":"plazo"`)
}

func TestServicio_TopeDiarioPorInstancia(t *testing.T) {
	svc, srv, now, logs := nuevo(t, 2)
	destinos := []rutas.Punto{{Lat: 19.41, Lng: -99.13}, {Lat: 19.42, Lng: -99.13}, {Lat: 19.44, Lng: -99.13}}
	assert.Equal(t, rutas.FuenteORS, svc.Ruta(t.Context(), "a_pie", zocalo, destinos[0]).Fuente)
	assert.Equal(t, rutas.FuenteORS, svc.Ruta(t.Context(), "a_pie", zocalo, destinos[1]).Fuente)
	assert.Equal(t, rutas.FuenteEstimada, svc.Ruta(t.Context(), "a_pie", zocalo, destinos[2]).Fuente)
	assert.Equal(t, rutas.FuenteORS, svc.Ruta(t.Context(), "a_pie", zocalo, destinos[0]).Fuente, "la caché no gasta cuota")
	assert.Len(t, srv.Pedidos(), 2)
	assert.Equal(t, 2, svc.Usadas())
	assert.Contains(t, logs.String(), `"motivo":"limite_dia"`)

	*now = time.Date(2026, 12, 2, 0, 0, 1, 0, time.UTC)
	assert.Equal(t, 0, svc.Usadas())
	assert.Equal(t, rutas.FuenteORS, svc.Ruta(t.Context(), "a_pie", zocalo, destinos[2]).Fuente, "día nuevo (UTC)")
}
