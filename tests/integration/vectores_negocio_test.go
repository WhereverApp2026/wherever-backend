package integration

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/WhereverApp2026/wherever-backend/internal/http/middleware"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/alta"
	"github.com/WhereverApp2026/wherever-backend/internal/negocios/panel"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/authtest"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/iatest"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios"
)

// conVectores conecta al alta y al panel del Env el refresco de un solo negocio (nv-100), con el
// recálculo real contra el servidor local de embeddings, como en cmd/api/alta.go.
func conVectores(t *testing.T, env *authtest.Env) *iatest.ServidorVectores {
	t.Helper()
	rec, srv := recalculador(t, env, 80)
	db := env.Mongo.DB()
	svc := negocios.NewService(negocios.NewRepository(db), usuarios.NewRepository(db), slog.New(slog.NewTextHandler(io.Discard, nil))).WithEmbeddings(rec)
	env.Alta.WithVectores(svc)
	env.Panel.WithVectores(svc)
	return srv
}

func TestVectores_AprobarEditarPausarYBaja(t *testing.T) {
	env := authEnv(t)
	srv := conVectores(t, env)
	ctx := context.Background()
	admin := authtest.ClaimsDe(env.CreateAdmin(t, "admin-vec@wherever.test").ID.Hex(), middleware.RoleAdmin)
	u := env.CreateUser(t, "duena-vec@wherever.test")
	duena := authtest.Comerciante(u)
	enRevision := env.AltaEnRevision(t, u, "Cafe Prueba QA")
	id := mustOID(t, enRevision.ID)
	assert.NotContains(t, vectoresGuardados(t, env), id, "en revisión no tiene vector")

	// Aprobar deja su documento en vectores_negocios con una sola llamada.
	aprobado, err := env.Alta.Decidir(ctx, admin, enRevision.ID, enRevision.Version, alta.DecisionRequest{Decision: alta.DecisionAprobar})
	require.NoError(t, err)
	v, ok := vectoresGuardados(t, env)[id]
	require.True(t, ok, "aprobar calcula el vector")
	assert.Equal(t, "gemini/gemini-embedding-2", v.Modelo)
	assert.Equal(t, 1, srv.Llamadas())

	// Un cambio que no toca el texto no llama; uno de descripción sí y cambia la versión.
	tel := "+52 55 1234 5678"
	perfil, err := env.Panel.Perfil(ctx, duena, enRevision.ID, aprobado.Version, panel.PerfilRequest{Telefono: &tel})
	require.NoError(t, err)
	assert.Equal(t, 1, srv.Llamadas())
	desc := "Café de especialidad y pan dulce"
	perfil, err = env.Panel.Perfil(ctx, duena, enRevision.ID, perfil.Version, panel.PerfilRequest{Descripcion: &desc})
	require.NoError(t, err)
	assert.Equal(t, 2, srv.Llamadas())
	assert.NotEqual(t, v.Version, vectoresGuardados(t, env)[id].Version)

	// Pausar lo borra; reanudar lo vuelve a calcular.
	pausar, reanudar := true, false
	_, err = env.Panel.Pausa(ctx, duena, enRevision.ID, panel.PausaRequest{Pausado: &pausar})
	require.NoError(t, err)
	assert.NotContains(t, vectoresGuardados(t, env), id, "pausado no sale en búsquedas")
	_, err = env.Panel.Pausa(ctx, duena, enRevision.ID, panel.PausaRequest{Pausado: &reanudar})
	require.NoError(t, err)
	assert.Contains(t, vectoresGuardados(t, env), id)
	assert.Equal(t, 3, srv.Llamadas())

	// La baja lo borra sin llamar al proveedor.
	require.NoError(t, env.Panel.Baja(ctx, duena, enRevision.ID, panel.BajaRequest{Confirmacion: perfil.Nombre}))
	assert.NotContains(t, vectoresGuardados(t, env), id)
	assert.Equal(t, 3, srv.Llamadas())
}

// Si el proveedor falla, la aprobación sale igual y el negocio espera al siguiente recálculo.
func TestVectores_FallaDelProveedorNoCambiaLaAprobacion(t *testing.T) {
	env := authEnv(t)
	srv := conVectores(t, env)
	srv.Responder(http.StatusInternalServerError)
	ctx := context.Background()
	admin := authtest.ClaimsDe(env.CreateAdmin(t, "admin-vec-falla@wherever.test").ID.Hex(), middleware.RoleAdmin)
	enRevision := env.AltaEnRevision(t, env.CreateUser(t, "duena-vec-falla@wherever.test"), "Cafe sin vector")

	out, err := env.Alta.Decidir(ctx, admin, enRevision.ID, enRevision.Version, alta.DecisionRequest{Decision: alta.DecisionAprobar})
	require.NoError(t, err)
	assert.Equal(t, negocios.StatusApproved, out.Estado)
	assert.NotContains(t, vectoresGuardados(t, env), mustOID(t, enRevision.ID))
}
