package integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"
	mongodriver "go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
)

// nv-105: lo que esperaba al administrador antes del despliegue se publica o se aplica, una sola
// vez, y el índice de la cola se retira.
func TestPublicarPendientes_MigraUnaSolaVez(t *testing.T) {
	env := authEnv(t)
	ctx := context.Background()
	db := env.Mongo.DB()
	col := db.Collection(negocios.Collection)
	u := env.CreateUser(t, "duena-migracion@wherever.test")

	enRevision := mustOID(t, env.AltaCompleta(t, u, "Esperaba revisión").ID)
	_, err := col.UpdateByID(ctx, enRevision, bson.D{{Key: "$set", Value: bson.D{{Key: "estado", Value: negocios.StatusReview}}}})
	require.NoError(t, err)
	baja := mustOID(t, env.AltaCompleta(t, u, "Dado de baja").ID)
	_, err = col.UpdateByID(ctx, baja, bson.D{{Key: "$set", Value: bson.D{{Key: "estado", Value: negocios.StatusReview}, {Key: "eliminado_en", Value: time.Now()}}}})
	require.NoError(t, err)
	publicado := mustOID(t, env.AltaPublicada(t, u, "Nombre Viejo").ID)
	_, err = col.UpdateByID(ctx, publicado, bson.D{{Key: "$set", Value: bson.D{{Key: "cambios_pendientes", Value: bson.D{
		{Key: "campos", Value: bson.A{"nombre", "whatsapp"}}, {Key: "nombre", Value: "Nombre Nuevo"}, {Key: "whatsapp", Value: "+527731234567"},
		{Key: "enviado_en", Value: time.Now()}}}}}})
	require.NoError(t, err)
	_, err = col.Indexes().CreateOne(ctx, mongodriver.IndexModel{Keys: bson.D{{Key: "estado", Value: 1}, {Key: "revision.enviado_en", Value: 1}},
		Options: options.Index().SetName(negocios.IndiceRevisionRetirado)})
	require.NoError(t, err)

	repo := negocios.NewRepository(db)
	now := time.Now().UTC().Truncate(time.Millisecond)
	prueba, err := repo.PublicarPendientes(ctx, now, false)
	require.NoError(t, err)
	assert.Equal(t, 1, prueba.EnRevision, "la baja no se publica")
	assert.Equal(t, 1, prueba.CambiosPendientes)
	assert.True(t, prueba.IndiceRetirado)
	assert.Empty(t, prueba.Publicados, "sin -aplicar no cambia nada")
	got, err := repo.FindByID(ctx, enRevision)
	require.NoError(t, err)
	assert.Equal(t, negocios.StatusReview, got.State)

	st, err := repo.PublicarPendientes(ctx, now, true)
	require.NoError(t, err)
	assert.Equal(t, []bson.ObjectID{enRevision}, st.Publicados)
	assert.Equal(t, 1, st.CambiosAplicados)
	got, err = repo.FindByID(ctx, enRevision)
	require.NoError(t, err)
	assert.Equal(t, negocios.StatusApproved, got.State)
	assert.Equal(t, negocios.StepComplete, got.Step)
	got, err = repo.FindByID(ctx, baja)
	require.NoError(t, err)
	assert.Equal(t, negocios.StatusReview, got.State)
	got, err = repo.FindByID(ctx, publicado)
	require.NoError(t, err)
	assert.Equal(t, "Nombre Nuevo", got.Name)
	assert.Equal(t, "nombre nuevo", got.NormalizedName)
	assert.Equal(t, "+527731234567", got.WhatsApp)
	n, err := col.CountDocuments(ctx, bson.D{{Key: "cambios_pendientes", Value: bson.D{{Key: "$exists", Value: true}}}})
	require.NoError(t, err)
	assert.Zero(t, n)

	otra, err := repo.PublicarPendientes(ctx, now, true)
	require.NoError(t, err)
	assert.Equal(t, negocios.MigracionStats{}, otra, "idempotente")
}
