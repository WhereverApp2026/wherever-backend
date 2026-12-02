package security

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/testutil"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/authtest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/rutastest"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios"
)

// GET /geo/ruta (nv-102): JWT y cuenta activa; la llave de ORS no sale en la respuesta ni en el log.
const geoRuta = "/api/v1/geo/ruta?desde=19.432608,-99.133209&hasta=19.435226,-99.141223&modo=a_pie"

func TestGeoRutaSecurity_TokenAusenteOInvalidoEs401(t *testing.T) {
	env := authEnv(t)
	env.ClearRateLimits(t)
	app := env.App()
	for name, token := range map[string]string{
		"sin token": "", "vencido": testutil.ExpiredToken(t), "sin firma": testutil.UnsignedToken(t), "alg none": testutil.AlgNoneToken(t),
	} {
		assert.Equal(t, http.StatusUnauthorized, send(t, app, http.MethodGet, geoRuta, nil, token).status, name)
	}
	assert.Empty(t, env.ORS.Pedidos())
}

func TestGeoRutaSecurity_CuentaPendienteEs403(t *testing.T) {
	env := authEnv(t)
	env.ClearRateLimits(t)
	app := env.App()
	u := env.CreateUser(t, "pendiente-ruta@wherever.test")
	access, _ := tokens(t, login(t, app, u.Email, authtest.Password))
	_, err := env.Users.Update(context.Background(), u.ID, bson.D{{Key: "estado", Value: usuarios.StatusPendingDeletion}})
	require.NoError(t, err)

	assert.Equal(t, http.StatusForbidden, send(t, app, http.MethodGet, geoRuta, nil, access).status)
	assert.Empty(t, env.ORS.Pedidos())
}

func TestGeoRutaSecurity_LlaveYCoordenadasNoSeFiltran(t *testing.T) {
	env := authEnv(t)
	env.ClearRateLimits(t)
	env.Rutas.Reset()
	app := env.App()
	u := env.CreateUser(t, "llave-ruta@wherever.test")
	access, _ := tokens(t, login(t, app, u.Email, authtest.Password))

	ok := send(t, app, http.MethodGet, geoRuta, nil, access)
	require.Equal(t, http.StatusOK, ok.status, ok.body)
	assert.NotContains(t, ok.body, rutastest.Llave)
	env.ORS.Fallar(http.StatusInternalServerError)
	respaldo := send(t, app, http.MethodGet, "/api/v1/geo/ruta?desde=19.401,-99.131&hasta=19.411,-99.141&modo=auto", nil, access)
	require.Equal(t, http.StatusOK, respaldo.status, "ORS caído no es 5xx")
	assert.NotContains(t, respaldo.body, rutastest.Llave)

	logs := env.Logs.String()
	assert.NotContains(t, logs, rutastest.Llave)
	assert.NotContains(t, logs, "19.4326")
	assert.NotContains(t, logs, "99.1332")
}
