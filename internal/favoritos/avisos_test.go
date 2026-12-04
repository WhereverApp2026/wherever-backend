package favoritos

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/notificaciones"
)

func enMexico(t *testing.T, s string) time.Time {
	t.Helper()
	tt, err := time.ParseInLocation("2006-01-02 15:04", s, negocios.MexicoCity())
	require.NoError(t, err)
	return tt.UTC()
}

func TestAvisoAbierto_HorarioDeAviso(t *testing.T) {
	assert.False(t, EnHorarioAbierto(enMexico(t, "2026-12-04 06:59")))
	assert.True(t, EnHorarioAbierto(enMexico(t, "2026-12-04 07:00")))
	assert.True(t, EnHorarioAbierto(enMexico(t, "2026-12-04 21:59")))
	assert.False(t, EnHorarioAbierto(enMexico(t, "2026-12-04 22:00")))
	assert.Equal(t, notificaciones.KindFavoriteOpen, (&AvisoAbierto{}).Name())
}

func TestAvisoAbierto_LlavesPorDia(t *testing.T) {
	id := bson.NewObjectID()
	// 23:30 de México ya es el día siguiente en UTC; la llave usa el día de México.
	objeto, dia := LlavesAbierto(id, enMexico(t, "2026-12-04 23:30"))
	assert.Equal(t, "negocio:"+id.Hex()+":2026-12-04", objeto)
	assert.Equal(t, "dia:2026-12-04", dia)
	otro, _ := LlavesAbierto(id, enMexico(t, "2026-12-05 09:00"))
	assert.NotEqual(t, objeto, otro, "al día siguiente vuelve a avisar")
}
