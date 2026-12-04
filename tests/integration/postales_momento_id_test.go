package integration

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WhereverApp2026/wherever-backend/internal/moderacion"
	"github.com/WhereverApp2026/wherever-backend/internal/postales"
)

// nv-106: el dueño abre su momento desde Perfil → Publicaciones. Reproduce los casos de la
// prueba en teléfono (postal publicada como momento, editada y con la imagen en revisión): el
// dueño nunca recibe 404 y la postal trae `momento_id`; los demás no lo ven.
func TestPostales_MomentoIDDelDueno(t *testing.T) {
	s := nuevoPostales(t)
	yo, amiga := seedAmigo(t, s.env, "momento-id"), seedAmigo(t, s.env, "momento-id-amiga")
	befriend(t, s.env, yo, amiga)

	sola := crearPostal(t, s, yo, cuerpoPostal(fotoPublicada(t, s, yo), postales.VisAmigos))
	postal := crearPostal(t, s, yo, cuerpoPostal(fotoPublicada(t, s, yo), postales.VisAmigos))
	m := pcall(t, s.app, http.MethodPost, momentosPath, map[string]any{"postal_id": postal, "visibilidad": "amigos", "texto": "Primera vez"}, yo.token, http.StatusCreated)
	mid := str(t, m["id"])

	// Lista del perfil: solo la publicada como momento trae `momento_id`.
	items := list(t, pcall(t, s.app, http.MethodGet, postalesPath, nil, yo.token, http.StatusOK)["items"])
	require.Len(t, items, 2)
	porID := map[string]map[string]any{}
	for _, it := range items {
		o := obj(t, it)
		porID[str(t, o["id"])] = o
	}
	assert.Equal(t, mid, porID[postal]["momento_id"])
	assert.NotContains(t, porID[sola], "momento_id")

	// Detalle de la postal y del momento para el dueño.
	assert.Equal(t, mid, pcall(t, s.app, http.MethodGet, postalesPath+"/"+postal, nil, yo.token, http.StatusOK)["momento_id"])
	pcall(t, s.app, http.MethodGet, momentosPath+"/"+mid, nil, yo.token, http.StatusOK)

	// Momento editado con texto en revisión: el dueño lo sigue abriendo; la amiga no.
	s.env.ModeradorPostales.Fijar(moderacion.VeredictoCuarentena)
	ed := pcall(t, s.app, http.MethodPatch, momentosPath+"/"+mid, map[string]any{"texto": "texto dudoso"}, yo.token, http.StatusOK, ifm(1)...)
	assert.Equal(t, postales.MomentoEnModeracion, ed["estado"])
	pcall(t, s.app, http.MethodGet, momentosPath+"/"+mid, nil, yo.token, http.StatusOK)
	pcall(t, s.app, http.MethodGet, momentosPath+"/"+mid, nil, amiga.token, http.StatusNotFound)
	s.env.ModeradorPostales.Fijar(moderacion.VeredictoAprobado)

	// Postal editada con una imagen en revisión: el dueño la ve con `momento_id`.
	p := pcall(t, s.app, http.MethodPatch, postalesPath+"/"+postal, map[string]any{"imagen_id": fotoDudosa(t, s, yo)}, yo.token, http.StatusOK, ifm(1)...)
	assert.Equal(t, postales.EstadoEnModeracion, p["estado"])
	assert.Equal(t, mid, p["momento_id"])
	got := pcall(t, s.app, http.MethodGet, postalesPath+"/"+postal, nil, yo.token, http.StatusOK)
	assert.Equal(t, mid, got["momento_id"])
	pcall(t, s.app, http.MethodGet, momentosPath+"/"+mid, nil, yo.token, http.StatusOK)
	pcall(t, s.app, http.MethodGet, postalesPath+"/"+postal, nil, amiga.token, http.StatusNotFound)

	// Otra persona con permiso no recibe `momento_id`.
	assert.NotContains(t, pcall(t, s.app, http.MethodGet, postalesPath+"/"+sola, nil, amiga.token, http.StatusOK), "momento_id")

	// Borrada: 404 para el dueño, como antes (la app debe recargar la pestaña).
	pcall(t, s.app, http.MethodDelete, postalesPath+"/"+postal, nil, yo.token, http.StatusNoContent, ifm(2)...)
	pcall(t, s.app, http.MethodGet, postalesPath+"/"+postal, nil, yo.token, http.StatusNotFound)
	pcall(t, s.app, http.MethodGet, momentosPath+"/"+mid, nil, yo.token, http.StatusNotFound)
}
