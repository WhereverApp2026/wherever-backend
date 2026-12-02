package contract

import (
	"net/http"
	"testing"

	"github.com/WhereverApp2026/wherever-backend/internal/http/middleware"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/config"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/authtest"
)

// TestContract_GeoRuta fija las formas de nv-102: la ruta de ORS, la estimada y el 422.
func TestContract_GeoRuta(t *testing.T) {
	env := authtest.New(t, mongoClient, redisClient, testutil.Config(config.EnvProd))
	app := env.App()
	u := env.CreateUser(t, "ruta-contrato@wherever.test")
	token := testutil.ValidTokenFor(t, u.ID.Hex(), "jti-ruta-contrato", middleware.RoleConsumer)
	const ruta = "/api/v1/geo/ruta?desde=19.432608,-99.133209&hasta=19.435226,-99.141223"

	status, body := call(t, app, http.MethodGet, ruta+"&modo=auto", nil, token)
	check(t, "geo/ruta_ors_200", status, body)
	status, body = call(t, app, http.MethodGet, ruta+"&modo=transporte_publico", nil, token)
	check(t, "geo/ruta_estimada_200", status, body)
	status, body = call(t, app, http.MethodGet, "/api/v1/geo/ruta?desde=91,0&hasta=19.43,-99.14", nil, token)
	check(t, "geo/ruta_422", status, body)
}
