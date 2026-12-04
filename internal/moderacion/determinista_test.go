package moderacion_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WhereverApp2026/wherever-backend/internal/ia"
	"github.com/WhereverApp2026/wherever-backend/internal/moderacion"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/iatest"
)

// cacheMemoria cumple ia.Cache en memoria; Redis real va en Integration.
type cacheMemoria struct {
	mu    sync.Mutex
	datos map[string][]byte
	vida  time.Duration
	falla error
}

func nuevaCache() *cacheMemoria { return &cacheMemoria{datos: map[string][]byte{}} }

func (c *cacheMemoria) Leer(_ context.Context, huella string) ([]byte, bool, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return nil, false, c.falla
	}
	v, ok := c.datos[huella]
	return v, ok, nil
}

func (c *cacheMemoria) Guardar(_ context.Context, huella string, valor []byte, vida time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.falla != nil {
		return c.falla
	}
	c.datos[huella], c.vida = valor, vida
	return nil
}

var errSaturado = fmt.Errorf("%w: %w: HTTP 503 UNAVAILABLE", ia.ErrProveedor, ia.ErrSaturado)

func moderadorConCache(m ia.Modelo, c ia.Cache, log *slog.Logger) *moderacion.Moderador {
	texto := moderacion.NewTextoIA(m).WithCache(c).WithEspera(time.Millisecond)
	return moderacion.New(nil, texto, moderacion.Fijas(moderacion.ReglasPorDefecto()), log)
}

func TestTextoIA_CacheMismoVeredicto(t *testing.T) {
	m := iatest.Nuevo().Responder(`{"drogas":85,"sexual":0,"odio":0,"acoso":0,"spam":0}`).
		Responder(`{"drogas":10,"sexual":0,"odio":0,"acoso":0,"spam":0}`)
	c := nuevaCache()
	mod := moderadorConCache(m, c, silencio)
	ctx := context.Background()

	primero := mod.Evaluar(ctx, moderacion.Contenido{Texto: "Te consigo de la buena"})
	segundo := mod.Evaluar(ctx, moderacion.Contenido{Texto: "  te CONSIGO   de la buena "})

	require.Equal(t, moderacion.VeredictoRechazado, primero.Veredicto)
	assert.Equal(t, primero.Veredicto, segundo.Veredicto, "el mismo texto normalizado, el mismo veredicto")
	assert.Equal(t, primero.Puntajes, segundo.Puntajes)
	require.Len(t, m.Peticiones(), 1, "el segundo sale de la caché")
	assert.True(t, m.Peticiones()[0].Determinista)
	assert.Equal(t, moderacion.VidaCacheTexto, c.vida)
	for _, v := range c.datos {
		assert.NotContains(t, string(v), "buena", "la caché guarda puntajes, no el texto")
	}
}

func TestTextoIA_ReintentaSaturado(t *testing.T) {
	m := iatest.Nuevo().Fallar(errSaturado).Responder(salidaLimpia)
	res := moderadorConCache(m, nuevaCache(), silencio).Evaluar(context.Background(), moderacion.Contenido{Texto: "Muy rico todo"})
	assert.Equal(t, moderacion.VeredictoAprobado, res.Veredicto)
	assert.Len(t, m.Peticiones(), 2)

	// Dos 503 seguidos: un solo reintento y queda en cuarentena (fail-closed).
	m = iatest.Nuevo().Fallar(errSaturado)
	res = moderadorConCache(m, nuevaCache(), silencio).Evaluar(context.Background(), moderacion.Contenido{Texto: "Muy rico todo"})
	assert.Equal(t, moderacion.VeredictoCuarentena, res.Veredicto)
	assert.Equal(t, moderacion.FallaTexto, res.Falla)
	assert.Len(t, m.Peticiones(), 2)

	// Otro error del proveedor no se reintenta.
	m = iatest.Nuevo().Fallar(ia.ErrLimiteProveedor)
	_ = moderadorConCache(m, nuevaCache(), silencio).Evaluar(context.Background(), moderacion.Contenido{Texto: "Muy rico todo"})
	assert.Len(t, m.Peticiones(), 1)
}

func TestTextoIA_SinRedisLlamaAlModelo(t *testing.T) {
	m := iatest.Nuevo().Responder(salidaLimpia)
	c := nuevaCache()
	c.falla = errors.New("redis caído")
	mod := moderadorConCache(m, c, silencio)
	for range 2 {
		assert.Equal(t, moderacion.VeredictoAprobado, mod.Evaluar(context.Background(), moderacion.Contenido{Texto: "Muy rico todo"}).Veredicto)
	}
	assert.Len(t, m.Peticiones(), 2, "sin caché cada texto llama al modelo")
}

func TestModerador_RegistraSinModelo(t *testing.T) {
	casos := map[string]struct {
		err    error
		motivo string
	}{
		"saturado": {errSaturado, "proveedor_saturado"},
		"tope":     {ia.ErrTope, ia.ResultadoTope},
		"global":   {ia.ErrLimiteGlobal, ia.ResultadoLimiteGlobal},
		"tiempo":   {ia.ErrTiempo, ia.ResultadoTiempo},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			var buf bytes.Buffer
			log := slog.New(slog.NewJSONHandler(&buf, nil))
			m := iatest.Nuevo().Fallar(c.err)
			res := moderadorConCache(m, nuevaCache(), log).Evaluar(context.Background(), moderacion.Contenido{Texto: "Texto secreto de prueba"})
			require.Equal(t, moderacion.VeredictoCuarentena, res.Veredicto)

			var linea map[string]any
			require.NoError(t, json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &linea))
			assert.Equal(t, moderacion.EventoSinModelo, linea["evento"])
			assert.Equal(t, c.motivo, linea["motivo"])
			assert.Equal(t, "cuarentena", linea["veredicto"])
			assert.Equal(t, "texto", linea["parte"])
			assert.NotContains(t, linea, "estado", "el filtro Peticiones de CloudWatch cuenta `estado`")
			assert.NotContains(t, buf.String(), "secreto")
		})
	}

	// Sin modelo configurado también queda registrado.
	var buf bytes.Buffer
	sin := moderacion.New(nil, nil, moderacion.Fijas(moderacion.ReglasPorDefecto()), slog.New(slog.NewJSONHandler(&buf, nil)))
	sin.Evaluar(context.Background(), moderacion.Contenido{Texto: "hola"})
	assert.Contains(t, buf.String(), `"motivo":"sin_servicio"`)

	// Solo reglas (mensajes directos) no es una falla: sin registro.
	buf.Reset()
	moderacion.NewSoloReglas(moderacion.Fijas(moderacion.ReglasPorDefecto()), slog.New(slog.NewJSONHandler(&buf, nil))).
		Evaluar(context.Background(), moderacion.Contenido{Texto: "hola"})
	assert.Empty(t, buf.String())
}
