package moderacion_test

import (
	"bytes"
	"context"
	"log/slog"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/WhereverApp2026/wherever-backend/internal/moderacion"
)

// nv-101: los mensajes directos se moderan solo con reglas; sin modelo no es una falla.
func TestSoloReglas_TextoLimpioSeApruebaSinAviso(t *testing.T) {
	var logs bytes.Buffer
	mod := moderacion.NewSoloReglas(moderacion.Fijas(moderacion.ReglasPorDefecto()), slog.New(slog.NewJSONHandler(&logs, nil)))
	res := mod.Evaluar(context.Background(), moderacion.Contenido{Texto: "¿Vamos por tacos el sábado?"})
	require.Equal(t, moderacion.VeredictoAprobado, res.Veredicto)
	require.Empty(t, res.Falla)
	require.Empty(t, logs.String(), "sin WARN por mensaje")
}

func TestSoloReglas_PalabraBloqueadaRechaza(t *testing.T) {
	mod := moderacion.NewSoloReglas(moderacion.Fijas(moderacion.ReglasPorDefecto()), silencio)
	res := mod.Evaluar(context.Background(), moderacion.Contenido{Texto: "Vendo mota barata"})
	require.Equal(t, moderacion.VeredictoRechazado, res.Veredicto)
}

func TestSoloReglas_SinReglasSigueCerrado(t *testing.T) {
	mod := moderacion.NewSoloReglas(nil, silencio)
	res := mod.Evaluar(context.Background(), moderacion.Contenido{Texto: "Hola"})
	require.Equal(t, moderacion.VeredictoCuarentena, res.Veredicto)
	require.Equal(t, moderacion.FallaReglas, res.Falla)
}
