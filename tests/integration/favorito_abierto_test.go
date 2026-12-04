package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/favoritos"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/notificaciones"
)

// nv-106: «tu favorito abrió» avisa una vez por negocio y día, con tope de 3 al día, a quien
// lo tiene en favoritos y con el interruptor encendido.
func TestFavoritoAbierto_AvisaUnaVezPorDia(t *testing.T) {
	env, app := amistadesEnv(t)
	me := seedAmigo(t, env, "fav_abierto")
	off := seedAmigo(t, env, "fav_abierto_off")
	muchos := seedAmigo(t, env, "fav_abierto_muchos")
	prefs := setNotifPrefs(t, app, off, map[string]any{"notificaciones": map[string]bool{"favoritos_abiertos": false}})
	assert.Equal(t, false, prefs["favoritos_abiertos"])
	assert.Equal(t, true, setNotifPrefs(t, app, me, map[string]any{"notificaciones": map[string]bool{"social": true}})["favoritos_abiertos"], "ausente = encendido")

	// Hoy a las 12:03 de México: abre a las 12:00 lo que tiene una ventana que empieza ahí.
	local := time.Now().In(negocios.MexicoCity())
	noon := time.Date(local.Year(), local.Month(), local.Day(), 12, 3, 0, 0, local.Location()).UTC()
	hoy := int(local.Weekday())
	ayer := (hoy + 6) % 7
	abre := []negocios.VentanaMin{{Dia: hoy, Desde: 720, Hasta: 1200}}
	specs := []placeSpec{
		{slug: "fav-abre", windows: abre},
		{slug: "fav-24h", windows: []negocios.VentanaMin{{Dia: ayer, Desde: 0, Hasta: 1440}, {Dia: hoy, Desde: 0, Hasta: 1440}}},
		{slug: "fav-contigua", windows: []negocios.VentanaMin{{Dia: hoy, Desde: 600, Hasta: 720}, {Dia: hoy, Desde: 720, Hasta: 1200}}},
		{slug: "fav-pausado", windows: abre, state: negocios.StatusPaused},
	}
	for i := range 5 {
		specs = append(specs, placeSpec{slug: "fav-tope-" + string(rune('a'+i)), windows: abre})
	}
	places := insertPlaces(t, env, specs)
	favorito := func(who amigo, b negocios.Business) {
		_, err := env.Mongo.DB().Collection(favoritos.Collection).InsertOne(context.Background(), favoritos.Favorite{
			ID: bson.NewObjectID(), UserID: who.user.ID, Type: favoritos.TypeBusiness, TargetID: b.ID,
			Summary: favoritos.Summary{Name: b.Name}, CreatedAt: time.Now().UTC()})
		require.NoError(t, err)
	}
	for _, b := range places[:4] {
		favorito(me, b)
	}
	favorito(off, places[0])
	for _, b := range places[4:] {
		favorito(muchos, b)
	}

	task := favoritos.NewAvisoAbierto(favoritos.NewRepository(env.Mongo.DB()), negocios.NewRepository(env.Mongo.DB()), env.Avisos)
	n, err := task.Avisar(context.Background(), noon.Add(-6*time.Hour)) // 06:03: fuera de horario
	require.NoError(t, err)
	assert.Zero(t, n)
	for range 2 { // dos barridos (o las dos instancias): una sola reserva en MongoDB
		_, err = task.Avisar(context.Background(), noon)
		require.NoError(t, err)
	}
	_, err = task.Avisar(context.Background(), noon.Add(5*time.Minute))
	require.NoError(t, err)

	assert.Equal(t, int64(1), cuantosAvisos(t, env, me, notificaciones.KindFavoriteOpen), "solo el que abre; ni 24 h, ni contigua, ni pausado")
	assert.Zero(t, cuantosAvisos(t, env, off, notificaciones.KindFavoriteOpen), "interruptor apagado")
	assert.Equal(t, int64(favoritos.AbiertoPorDia), cuantosAvisos(t, env, muchos, notificaciones.KindFavoriteOpen), "tope por día")

	items := list(t, notifCall(t, app, http.MethodGet, notifPath, nil, me.token, http.StatusOK)["items"])
	var aviso map[string]any
	for _, it := range items {
		if o := obj(t, it); o["tipo"] == notificaciones.KindFavoriteOpen {
			aviso = o
		}
	}
	require.NotNil(t, aviso)
	assert.Nil(t, aviso["categoria"], "solo en «todo»")
	datos := obj(t, aviso["datos"])
	assert.Equal(t, []string{"negocio_id"}, keysOf(datos), "solo el id del negocio")
	assert.Equal(t, places[0].ID.Hex(), datos["negocio_id"])
}
