package integration

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/amistades"
	"github.com/WhereverApp2026/wherever-backend/internal/reservas"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios"
)

// nv-104: Ana borra su cuenta y desaparece en el momento: ni en MongoDB ni en Neo4j, fuera de
// la lista de amigos de Beto, y su perfil le da a Beto el mismo 404 que una cuenta que nunca
// existió.
func TestBorradoInmediato_ExamigoVeUsuarioNoEncontrado(t *testing.T) {
	env, ana, beto, _ := amigosAceptados(t)
	app := env.App()
	drain(t, env, grafoWorker(env, neo4jDriver))
	require.Equal(t, []string{beto.id()}, neighbors(t, ana.id(), "AMIGO_DE"))

	resp := sendJSON(t, app, http.MethodDelete, "/api/v1/usuarios/yo", map[string]string{"confirmacion": "ELIMINAR"}, ana.token)
	require.Equal(t, http.StatusNoContent, resp.StatusCode, readAll(t, resp))

	_, err := env.Users.FindByID(context.Background(), ana.user.ID)
	assert.ErrorIs(t, err, usuarios.ErrNotFound, "MongoDB: sin documento")
	n, err := env.Mongo.DB().Collection(amistades.Collection).CountDocuments(context.Background(),
		bson.D{{Key: "$or", Value: bson.A{bson.D{{Key: "de", Value: ana.user.ID}}, bson.D{{Key: "para", Value: ana.user.ID}}}}})
	require.NoError(t, err)
	assert.Zero(t, n, "la amistad se borra")
	drain(t, env, grafoWorker(env, neo4jDriver))
	assert.Zero(t, countGraph(t, "MATCH (u:Usuario {id: '"+ana.id()+"'}) RETURN count(u) AS total"), "Neo4j: sin nodo")
	assert.Empty(t, neighbors(t, beto.id(), "AMIGO_DE"))

	names, _ := listar(t, app, beto, "")
	assert.NotContains(t, names, "ana_grafo", "ya no está en la lista de amigos")

	gone := sendJSON(t, app, http.MethodGet, "/api/v1/personas/"+ana.id(), nil, beto.token)
	never := sendJSON(t, app, http.MethodGet, "/api/v1/personas/"+bson.NewObjectID().Hex(), nil, beto.token)
	assert.Equal(t, http.StatusNotFound, gone.StatusCode)
	assert.Equal(t, sinTraza(t, never), sinTraza(t, gone), "el mismo 404 que una cuenta que nunca existió")
}

// sinTraza decodifica el error sin `traza_id`, que cambia en cada petición.
func sinTraza(t *testing.T, resp *http.Response) map[string]any {
	t.Helper()
	body := decode(t, resp)
	delete(body, "traza_id")
	return body
}

// nv-104: quien tiene un negocio con reservas activas por delante no borra su cuenta (409
// `reservas_futuras`, como la baja del negocio); sin ellas, el negocio se da de baja con la cuenta.
func TestBorradoInmediato_ComercianteConReservasFuturas(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	ctx := context.Background()
	u := env.CreateUser(t, "duena-borrado@wherever.test")
	b := env.AltaPublicada(t, u, "Café que se va")
	token := merchantToken(t, u.ID, "jti-borrado")
	oid, err := bson.ObjectIDFromHex(b.ID)
	require.NoError(t, err)
	reserva := bson.D{{Key: "_id", Value: bson.NewObjectID()}, {Key: "negocio_id", Value: oid}, {Key: "usuario_id", Value: bson.NewObjectID()},
		{Key: "fecha_hora", Value: time.Now().UTC().Add(48 * time.Hour)}, {Key: "estado", Value: reservas.EstadoConfirmada}}
	_, err = env.Mongo.DB().Collection(reservas.Collection).InsertOne(ctx, reserva)
	require.NoError(t, err)

	resp := sendJSON(t, app, http.MethodDelete, "/api/v1/usuarios/yo", map[string]string{"confirmacion": "ELIMINAR"}, token)
	requireStatus(t, resp, http.StatusConflict)
	assert.Contains(t, readAll(t, resp), "reservas_futuras")
	stored, err := env.Users.FindByID(ctx, u.ID)
	require.NoError(t, err)
	assert.Equal(t, usuarios.StatusActive, stored.Status, "la cuenta sigue igual")

	_, err = env.Mongo.DB().Collection(reservas.Collection).UpdateOne(ctx, bson.D{{Key: "negocio_id", Value: oid}},
		bson.D{{Key: "$set", Value: bson.D{{Key: "estado", Value: reservas.EstadoCancelada}}}})
	require.NoError(t, err)
	requireStatus(t, sendJSON(t, app, http.MethodDelete, "/api/v1/usuarios/yo", map[string]string{"confirmacion": "ELIMINAR"}, token), http.StatusNoContent)
	_, err = env.Users.FindByID(ctx, u.ID)
	assert.ErrorIs(t, err, usuarios.ErrNotFound)
	requireStatus(t, sendJSON(t, app, http.MethodGet, "/api/v1/lugares/"+b.ID, nil, ""), http.StatusNotFound)
}
