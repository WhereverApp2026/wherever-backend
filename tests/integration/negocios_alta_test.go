package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/http/middleware"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/alta"
	"github.com/WhereverApp2026/wherever-backend/internal/notificaciones"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/authtest"
)

const altaPath = "/api/v1/negocios"

func jsonRequest(t *testing.T, method, path string, body any, token string) *http.Request {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequest(method, path, bytes.NewReader(raw))
	req.Header.Set(fiber.HeaderContentType, fiber.MIMEApplicationJSON)
	if token != "" {
		req.Header.Set(fiber.HeaderAuthorization, "Bearer "+token)
	}
	return req
}

func withIfMatch(t *testing.T, app *fiber.App, method, path string, body any, token string, version int) *http.Response {
	t.Helper()
	req := jsonRequest(t, method, path, body, token)
	req.Header.Set(fiber.HeaderIfMatch, strconv.Itoa(version))
	resp, err := app.Test(req, -1)
	require.NoError(t, err)
	t.Cleanup(func() { _ = resp.Body.Close() })
	return resp
}

func TestNegociosAlta_PasoAPasoRolYTope(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	u := env.CreateUser(t, "duena-alta@wherever.test")
	access, _ := loginHTTP(t, app, u.Email)

	resp := sendJSON(t, app, http.MethodPost, altaPath, map[string]any{"nombre": "Fonda Doña Mary", "categoria": "restaurante", "descripcion": "Comida corrida"}, access)
	requireStatus(t, resp, http.StatusCreated)
	body := decode(t, resp)
	assertSnakeCase(t, body)
	assert.Equal(t, negocios.StatusDraft, body["estado"])
	assert.Equal(t, true, body["requiere_refresh"])
	id := str(t, body["id"])

	stored, err := env.Users.FindByID(context.Background(), u.ID)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{middleware.RoleConsumer, middleware.RoleMerchant}, stored.Roles, "agrega comerciante sin quitar consumidor")

	// El access viejo no trae el rol: 403 hasta el refresh.
	resp = withIfMatch(t, app, http.MethodPatch, altaPath+"/"+id+"/alta/3", map[string]any{"horarios": []map[string]any{{"dia": 1, "abre": "09:00", "cierra": "18:00"}}}, access, 1)
	requireStatus(t, resp, http.StatusForbidden)
	access, _ = loginHTTP(t, app, u.Email)

	resp = withIfMatch(t, app, http.MethodPatch, altaPath+"/"+id+"/alta/3", map[string]any{"horarios": []map[string]any{{"dia": 1, "abre": "09:00", "cierra": "18:00"}}}, access, 1)
	requireStatus(t, resp, http.StatusOK)
	body = decode(t, resp)
	assert.Equal(t, float64(3), body["paso_alta"])
	assert.Equal(t, float64(2), body["version"])

	resp = withIfMatch(t, app, http.MethodPatch, altaPath+"/"+id+"/alta/3", map[string]any{"horarios": []map[string]any{{"dia": 2, "abre": "09:00", "cierra": "18:00"}}}, access, 1)
	requireStatus(t, resp, http.StatusConflict)
	resp = sendJSON(t, app, http.MethodPatch, altaPath+"/"+id+"/alta/3", map[string]any{"horarios": []map[string]any{{"dia": 2, "abre": "09:00", "cierra": "18:00"}}}, access)
	requireStatus(t, resp, http.StatusBadRequest)
	resp = withIfMatch(t, app, http.MethodPatch, altaPath+"/"+id+"/alta/7", map[string]any{}, access, 2)
	requireStatus(t, resp, http.StatusUnprocessableEntity)

	// Tope de 3 altas abiertas.
	for _, n := range []string{"Segundo", "Tercero"} {
		resp = sendJSON(t, app, http.MethodPost, altaPath, map[string]any{"nombre": n + " local", "categoria": "cafeteria"}, access)
		requireStatus(t, resp, http.StatusCreated)
		assert.Nil(t, decode(t, resp)["requiere_refresh"], "ya tenía el rol")
	}
	resp = sendJSON(t, app, http.MethodPost, altaPath, map[string]any{"nombre": "Cuarto local", "categoria": "bar"}, access)
	requireStatus(t, resp, http.StatusConflict)

	resp = sendJSON(t, app, http.MethodGet, altaPath+"/mios", nil, access)
	requireStatus(t, resp, http.StatusOK)
	assert.Len(t, list(t, decode(t, resp)["items"]), 3)
}

// nv-105: el alta se publica sin revisión de un administrador.
func TestNegociosAlta_PublicarConFaltantesYCompleto(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	ctx := context.Background()
	u := env.CreateUser(t, "duena-envio@wherever.test")
	cl := authtest.Comerciante(u)

	b, err := env.Alta.Crear(ctx, cl, alta.CrearRequest{Nombre: "Cafetería Luna", Categoria: "cafeteria"})
	require.NoError(t, err)
	_, err = env.Alta.Publicar(ctx, cl, b.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "validacion")

	done := env.AltaCompleta(t, u, "Cafetería Sol")
	requireStatus(t, sendJSON(t, app, http.MethodGet, "/api/v1/lugares/"+done.ID, nil, ""), http.StatusNotFound)
	sent, err := env.Alta.Publicar(ctx, cl, done.ID)
	require.NoError(t, err)
	assert.Equal(t, negocios.StatusApproved, sent.Estado)
	assert.Equal(t, negocios.StepComplete, sent.PasoAlta)
	require.NotNil(t, sent.Revision.EnviadoEn)
	assert.False(t, sent.Verificado, "nadie revisó los documentos")
	assert.True(t, sent.Documentos.INE)
	assert.True(t, sent.Documentos.Comprobante)
	requireStatus(t, sendJSON(t, app, http.MethodGet, "/api/v1/lugares/"+done.ID, nil, ""), http.StatusOK)

	_, err = env.Alta.GuardarPaso(ctx, cl, done.ID, sent.Version, alta.Paso{Numero: 4})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "alta_cerrada", "publicado se edita desde el panel")
	_, err = env.Alta.Publicar(ctx, cl, done.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "alta_cerrada", "publicar dos veces")

	notes, err := notificaciones.NewRepository(env.Mongo.DB()).ListByUser(ctx, u.ID)
	require.NoError(t, err)
	for _, n := range notes {
		assert.NotEqual(t, notificaciones.KindBusinessReviewed, n.Kind, "ya no hay revisión que avisar")
	}

	// Otro dueño ve 404.
	otro := env.CreateUser(t, "otro-envio@wherever.test")
	_, err = env.Alta.Publicar(ctx, authtest.Comerciante(otro), done.ID)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no_encontrado")
}

// Dos publicaciones a la vez: una gana y la otra 409. Un alta rechazada antes de nv-105 se publica.
func TestNegociosAlta_PublicarConcurrenteYRechazadoAntiguo(t *testing.T) {
	env := authEnv(t)
	ctx := context.Background()
	u := env.CreateUser(t, "duena-cola@wherever.test")
	cl := authtest.Comerciante(u)
	primero := env.AltaCompleta(t, u, "Primer local")

	var wg sync.WaitGroup
	codes := make([]int, 2)
	for i := range codes {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := env.Alta.Publicar(ctx, cl, primero.ID); err == nil {
				codes[i] = http.StatusOK
			} else {
				codes[i] = http.StatusConflict
			}
		}(i)
	}
	wg.Wait()
	assert.ElementsMatch(t, []int{http.StatusOK, http.StatusConflict}, codes)

	segundo := env.AltaCompleta(t, u, "Segundo local")
	_, err := env.Mongo.DB().Collection(negocios.Collection).UpdateByID(ctx, mustOID(t, segundo.ID), bson.D{{Key: "$set", Value: bson.D{
		{Key: "estado", Value: negocios.StatusRejected}, {Key: "revision.motivo_rechazo", Value: "La INE no se lee bien"}}}})
	require.NoError(t, err)
	again, err := env.Alta.Publicar(ctx, cl, segundo.ID)
	require.NoError(t, err)
	assert.Equal(t, negocios.StatusApproved, again.Estado)
	assert.Empty(t, again.Revision.MotivoRechazo)
}

func mustOID(t *testing.T, hex string) bson.ObjectID {
	t.Helper()
	id, err := bson.ObjectIDFromHex(hex)
	require.NoError(t, err)
	return id
}
