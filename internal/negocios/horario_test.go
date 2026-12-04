package negocios

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/shared/pagination"
)

// at es una hora local de Ciudad de México. 2026-11-09 es lunes (dia 1).
func at(t *testing.T, day, hour, minute int) time.Time {
	t.Helper()
	loc, err := time.LoadLocation(zonaHoraria)
	require.NoError(t, err)
	return time.Date(2026, 11, 8+day, hour, minute, 0, 0, loc)
}

func TestHorario_OpenAt(t *testing.T) {
	simple := deriveScheduleMin([]Horario{{Dia: 1, Abre: "09:00", Cierra: "18:00"}})
	split := deriveScheduleMin([]Horario{
		{Dia: 1, Abre: "08:00", Cierra: "12:00"},
		{Dia: 1, Abre: "16:00", Cierra: "22:00"},
	})
	overnight := deriveScheduleMin([]Horario{{Dia: 5, Abre: "20:00", Cierra: "03:00"}}) // viernes
	cases := []struct {
		name    string
		windows []VentanaMin
		now     time.Time
		want    bool
	}{
		{"tramo simple abierto", simple, at(t, 1, 12, 0), true},
		{"dos tramos, entre ambos cerrado", split, at(t, 1, 14, 0), false},
		{"dos tramos, segundo abierto", split, at(t, 1, 21, 59), true},
		{"cruce de medianoche, sábado de madrugada", overnight, at(t, 6, 2, 30), true},
		{"cruce de medianoche, viernes noche", overnight, at(t, 5, 23, 0), true},
		{"día sin servicio", simple, at(t, 2, 12, 0), false},
		{"borde exacto de apertura incluido", simple, at(t, 1, 9, 0), true},
		{"borde exacto de cierre excluido", simple, at(t, 1, 18, 0), false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, OpenAt(tc.windows, tc.now))
		})
	}
}

func TestHorario_UsesMexicoCityNotUTC(t *testing.T) {
	windows := deriveScheduleMin([]Horario{{Dia: 1, Abre: "09:00", Cierra: "10:00"}})
	// 15:30 UTC del lunes son 09:30 en Ciudad de México.
	assert.True(t, OpenAt(windows, time.Date(2026, 11, 9, 15, 30, 0, 0, time.UTC)))
	assert.False(t, OpenAt(windows, time.Date(2026, 11, 9, 9, 30, 0, 0, time.UTC)))
}

func TestHorario_FilterMatchesRule(t *testing.T) {
	elem := func(cond bson.D) bson.D {
		return bson.D{{Key: "horario_min", Value: bson.D{{Key: "$elemMatch", Value: cond}}}}
	}
	want := bson.E{Key: "$or", Value: bson.A{
		elem(bson.D{
			{Key: "dia", Value: 0},
			{Key: "desde", Value: bson.D{{Key: "$lte", Value: 75}}},
			{Key: "hasta", Value: bson.D{{Key: "$gt", Value: 75}}},
		}),
		// Ayer de domingo es sábado; su ventana debe pasar de 1440 + 75.
		elem(bson.D{
			{Key: "dia", Value: 6},
			{Key: "hasta", Value: bson.D{{Key: "$gt", Value: 75 + minutosDia}}},
		}),
	}}
	assert.Equal(t, want, openAtFilter(at(t, 0, 1, 15))) // domingo 01:15
}

func TestLugaresCursor_RoundTripAndOrderMismatch(t *testing.T) {
	signer, err := pagination.NewSigner([]byte("solo_para_pruebas_cursor_no_usar_en_entornos_0789"))
	require.NoError(t, err)
	s := (&Service{}).WithCursor(signer)
	id := bson.NewObjectID()
	dist := 1234.5678901234
	row := placeRow{Business: Business{ID: id, AveragePrice: 150, Rating: Calificacion{Promedio: 4.7}}, DistanceM: &dist}
	enc := func(order string) string {
		raw, err := s.encodeCursor("lugares:x", order, row)
		require.NoError(t, err)
		return raw
	}

	got, err := s.decodeCursor("lugares:x", enc(OrderDistance), OrderDistance)
	require.NoError(t, err)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, dist, got.Value)

	got, err = s.decodeCursor("lugares:x", enc(OrderPrice), OrderPrice)
	require.NoError(t, err)
	assert.Equal(t, 150, got.Value)

	_, err = s.decodeCursor("lugares:x", enc(OrderRating), OrderPrice)
	require.Error(t, err)
	_, err = s.decodeCursor("lugares:y", enc(OrderRating), OrderRating)
	require.Error(t, err, "cursor de otra búsqueda")
	_, err = s.decodeCursor("lugares:x", "%%%", OrderRating)
	require.Error(t, err)
	none, err := s.decodeCursor("lugares:x", "", OrderRating)
	require.NoError(t, err)
	assert.Nil(t, none)
}

// El ámbito cambia con el orden, los filtros y la ubicación de la búsqueda.
func TestLugaresCursor_ScopeFollowsFilters(t *testing.T) {
	signer, err := pagination.NewSigner([]byte("solo_para_pruebas_cursor_no_usar_en_entornos_0789"))
	require.NoError(t, err)
	s := (&Service{}).WithCursor(signer)
	base := listParams{Order: OrderRating, RadiusM: DefaultRadiusM}
	a := s.listScope(ListQuery{}, base, nil)
	assert.Equal(t, a, s.listScope(ListQuery{}, base, nil))
	assert.NotEqual(t, a, s.listScope(ListQuery{ExploreFilters: ExploreFilters{MaxPrice: 2}}, base, nil))
	assert.NotEqual(t, a, s.listScope(ListQuery{ExploreFilters: ExploreFilters{Category: "cafe"}}, base, nil))
	near := base
	near.Near = &geoPoint{Lat: 19.4, Lng: -99.1}
	assert.NotEqual(t, a, s.listScope(ListQuery{}, near, nil))
	assert.NotContains(t, s.listScope(ListQuery{}, near, nil), "19.4")
}

func TestLugares_CellDegreesShrinkWithZoom(t *testing.T) {
	assert.InDelta(t, 360.0/1024/4, CellDegrees(10), 1e-12)
	assert.Greater(t, CellDegrees(10), CellDegrees(16))
}

func TestLugares_CoverAndDetailHideControlFields(t *testing.T) {
	b := Business{
		ID: bson.NewObjectID(), QRCheckin: "secreto",
		Location: Location{Type: "Point", Coordinates: []float64{-99.1, 19.4}},
		Photos:   []Foto{{URL: "b", Orden: 2}, {URL: "a", Orden: 1}},
	}
	assert.Equal(t, "a", Cover(b.Photos))
	assert.Empty(t, Cover(nil))
	d := toDetail(b, time.Now())
	assert.Equal(t, Point{Lat: 19.4, Lng: -99.1}, d.Location)
	assert.NotNil(t, d.Tags)
	assert.Equal(t, Point{}, pointOf(Location{}))
}

// nv-106: AbreEntre es la transición de cerrado a abierto dentro del rango.
func TestAbreEntre_TransicionACerradoAbierto(t *testing.T) {
	// Jueves 2026-12-03 en México (día 4).
	en := func(hhmm string) time.Time {
		tt, err := time.ParseInLocation("2006-01-02 15:04", "2026-12-03 "+hhmm, MexicoCity())
		require.NoError(t, err)
		return tt
	}
	rango := func(hhmm string) (time.Time, time.Time) { return en(hhmm).Add(-10 * time.Minute), en(hhmm) }
	jueves, miercoles := 4, 3
	cases := []struct {
		name    string
		windows []VentanaMin
		hasta   string
		want    bool
	}{
		{"abre a las 12:00, se mira a las 12:03", []VentanaMin{{Dia: jueves, Desde: 720, Hasta: 1200}}, "12:03", true},
		{"abre justo al final del rango", []VentanaMin{{Dia: jueves, Desde: 720, Hasta: 1200}}, "12:00", true},
		{"abrió hace más de 10 min", []VentanaMin{{Dia: jueves, Desde: 720, Hasta: 1200}}, "12:11", false},
		{"todavía no abre", []VentanaMin{{Dia: jueves, Desde: 720, Hasta: 1200}}, "11:59", false},
		{"24 horas no abre", []VentanaMin{{Dia: miercoles, Desde: 0, Hasta: 1440}, {Dia: jueves, Desde: 0, Hasta: 1440}}, "00:03", false},
		{"ventana pegada a otra no abre", []VentanaMin{{Dia: jueves, Desde: 600, Hasta: 720}, {Dia: jueves, Desde: 720, Hasta: 1200}}, "12:03", false},
		{"abre a medianoche tras cerrar", []VentanaMin{{Dia: miercoles, Desde: 600, Hasta: 1380}, {Dia: jueves, Desde: 0, Hasta: 120}}, "00:05", true},
		{"cruce de medianoche de ayer sigue abierto", []VentanaMin{{Dia: miercoles, Desde: 1200, Hasta: 1560}, {Dia: jueves, Desde: 0, Hasta: 120}}, "00:05", false},
		{"otro día", []VentanaMin{{Dia: miercoles, Desde: 720, Hasta: 1200}}, "12:03", false},
	}
	for _, tc := range cases {
		desde, hasta := rango(tc.hasta)
		assert.Equal(t, tc.want, AbreEntre(tc.windows, desde, hasta), tc.name)
	}
}
