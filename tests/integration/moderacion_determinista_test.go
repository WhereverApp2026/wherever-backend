package integration

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WhereverApp2026/wherever-backend/internal/ia"
	"github.com/WhereverApp2026/wherever-backend/internal/moderacion"
	"github.com/WhereverApp2026/wherever-backend/internal/postales"
)

// nv-106: el mismo texto da el mismo veredicto aunque el modelo cambie de opinión o deje de
// responder. Es el caso de staging: `PATCH /momentos/{id}` daba 422 con el modelo y 200 (en
// revisión) cuando Gemini respondía 503.
func TestModeracion_MismoTextoMismoVeredicto(t *testing.T) {
	s := nuevoPostales(t)
	texto := moderacion.NewTextoIA(s.env.Guardia).WithCache(ia.NewCacheRedis(s.env.Redis)).WithEspera(10 * time.Millisecond)
	s.env.Postales.WithModeracion(moderacion.New(nil, texto, s.env.Moderacion, s.env.Log), s.env.Moderacion)
	t.Cleanup(func() {
		s.env.Postales.WithModeracion(s.env.ModeradorPostales, s.env.Moderacion)
		s.env.IA.Reset()
	})
	s.env.IA.Reset()
	s.env.IA.Responder(`{"drogas":0,"sexual":0,"odio":0,"acoso":0,"spam":5}`)

	yo := seedAmigo(t, s.env, "determinista")
	postal := crearPostal(t, s, yo, cuerpoPostal(fotoPublicada(t, s, yo), postales.VisPrivada))
	m := pcall(t, s.app, http.MethodPost, momentosPath, map[string]any{"postal_id": postal, "visibilidad": "privada"}, yo.token, http.StatusCreated)
	mid := str(t, m["id"])
	require.NotEmpty(t, s.env.IA.Peticiones(), "el texto de la postal pasa por el modelo")
	assert.True(t, s.env.IA.Peticiones()[0].Determinista, "la moderación pide temperatura 0")

	// Con el modelo: rechazado. Luego el modelo cambiaría de puntaje y después da 503.
	frase := "Te consigo de la buena en la entrada"
	s.env.IA.Reset()
	s.env.IA.Responder(`{"drogas":92,"sexual":0,"odio":0,"acoso":0,"spam":0}`)
	s.env.IA.Responder(`{"drogas":10,"sexual":0,"odio":0,"acoso":0,"spam":0}`)
	pcall(t, s.app, http.MethodPatch, momentosPath+"/"+mid, map[string]any{"texto": frase}, yo.token, http.StatusUnprocessableEntity, ifm(1)...)
	require.Len(t, s.env.IA.Peticiones(), 1)

	// Mismo texto con otras mayúsculas y espacios: el mismo 422 desde la caché, sin llamar.
	otra := "  " + strings.ToUpper(frase) + "  "
	pcall(t, s.app, http.MethodPatch, momentosPath+"/"+mid, map[string]any{"texto": otra}, yo.token, http.StatusUnprocessableEntity, ifm(1)...)
	s.env.IA.Reset()
	s.env.IA.Fallar(fmt.Errorf("%w: %w: HTTP 503 UNAVAILABLE", ia.ErrProveedor, ia.ErrSaturado))
	pcall(t, s.app, http.MethodPatch, momentosPath+"/"+mid, map[string]any{"texto": frase}, yo.token, http.StatusUnprocessableEntity, ifm(1)...)
	assert.Empty(t, s.env.IA.Peticiones(), "la caché responde sin el modelo")

	// Texto nuevo con el modelo saturado: un reintento y, si sigue sin responder, en revisión
	// (fail-closed), nunca aprobado.
	nuevo := "Muy rica la comida"
	ed := pcall(t, s.app, http.MethodPatch, momentosPath+"/"+mid, map[string]any{"texto": nuevo}, yo.token, http.StatusOK, ifm(1)...)
	assert.Equal(t, postales.MomentoEnModeracion, ed["estado"])
	assert.Len(t, s.env.IA.Peticiones(), 2, "un solo reintento ante 503")

	// Saturado una vez y luego responde: se aprueba y queda en caché.
	tercero := "Buen lugar para ir en familia"
	s.env.IA.Reset()
	s.env.IA.Fallar(fmt.Errorf("%w: %w: HTTP 503 UNAVAILABLE", ia.ErrProveedor, ia.ErrSaturado))
	s.env.IA.Responder(`{"drogas":0,"sexual":0,"odio":0,"acoso":0,"spam":0}`)
	ed = pcall(t, s.app, http.MethodPatch, momentosPath+"/"+mid, map[string]any{"texto": tercero}, yo.token, http.StatusOK, ifm(2)...)
	assert.Equal(t, postales.MomentoPublicado, ed["estado"])
	assert.Len(t, s.env.IA.Peticiones(), 2)
}
