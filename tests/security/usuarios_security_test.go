package security

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.mongodb.org/mongo-driver/v2/bson"

	"github.com/WhereverApp2026/wherever-backend/internal/auth"
	"github.com/WhereverApp2026/wherever-backend/internal/platform/mailer"
	"github.com/WhereverApp2026/wherever-backend/internal/privacidad"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/validation"
	"github.com/WhereverApp2026/wherever-backend/internal/testutil/authtest"
	"github.com/WhereverApp2026/wherever-backend/internal/usuarios"
)

// Pruebas de seguridad de usuarios (spec nv-05 "Security/Usuarios 8").

var sensitive = []string{"password_hash", "telefono_hash", "google_id", "argon2id", authtest.Password}

func registration(email, birth string) map[string]any {
	return map[string]any{
		"nombre": "Ana", "fecha_nacimiento": birth, "correo": email, "password": authtest.Password,
		"acepta_terminos": true, "version_terminos": "2026-10",
	}
}

func signUp(t *testing.T, app *fiber.App, email string) string {
	t.Helper()
	r := send(t, app, http.MethodPost, "/api/v1/usuarios", registration(email, "1995-05-17"), "")
	require.Equal(t, http.StatusCreated, r.status, r.body)
	var body map[string]any
	require.NoError(t, json.Unmarshal([]byte(r.body), &body))
	return str(t, body["access_token"])
}

func TestUsuariosSecurity_NoSensitiveFieldInResponses(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	r := send(t, app, http.MethodPost, "/api/v1/usuarios", registration(victim, "1995-05-17"), "")
	require.Equal(t, http.StatusCreated, r.status)
	access := signUp(t, app, "otra@wherever.test")
	send(t, app, http.MethodPut, "/api/v1/usuarios/yo/telefono", map[string]string{"telefono": "+5215512345678"}, access)

	for name, resp := range map[string]reply{
		"registro":   r,
		"yo":         send(t, app, http.MethodGet, "/api/v1/usuarios/yo", nil, access),
		"correo":     send(t, app, http.MethodPut, "/api/v1/usuarios/yo/correo", map[string]string{"correo_nuevo": "nueva@wherever.test", "password": authtest.Password}, access),
		"telefono":   send(t, app, http.MethodPut, "/api/v1/usuarios/yo/telefono", map[string]string{"telefono": "+5215512345679"}, access),
		"gustos":     send(t, app, http.MethodPut, "/api/v1/usuarios/yo/gustos", map[string]any{"categorias": []string{"a", "b", "c"}}, access),
		"privacidad": send(t, app, http.MethodPatch, "/api/v1/usuarios/yo/privacidad", map[string]bool{"datos_uso": true}, access),
	} {
		for _, s := range sensitive {
			assert.NotContains(t, resp.body, s, name)
		}
	}
}

func TestUsuariosSecurity_PhoneAndPasswordNeverInLogs(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	access := signUp(t, app, victim)
	send(t, app, http.MethodPut, "/api/v1/usuarios/yo/telefono", map[string]string{"telefono": "+5215598765432"}, access)
	send(t, app, http.MethodPut, "/api/v1/usuarios/yo/telefono", map[string]string{"telefono": "5598765432"}, access)

	logs := env.Logs.String()
	require.NotEmpty(t, logs)
	assert.NotContains(t, logs, "5598765432")
	assert.NotContains(t, logs, authtest.Password)
}

func TestUsuariosSecurity_RegisterAndEmailCheckAreRateLimited(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	for i := range 5 {
		require.Equal(t, http.StatusCreated, send(t, app, http.MethodPost, "/api/v1/usuarios", registration("r"+string(rune('a'+i))+"@wherever.test", "1995-05-17"), "").status)
	}
	sixth := send(t, app, http.MethodPost, "/api/v1/usuarios", registration("sexto@wherever.test", "1995-05-17"), "")
	assert.Equal(t, http.StatusTooManyRequests, sixth.status)
	assert.NotEmpty(t, sixth.headers.Get("Retry-After"))

	var last reply
	for range 21 {
		last = send(t, app, http.MethodGet, "/api/v1/usuarios/correo-disponible?correo=x%40wherever.test", nil, "")
	}
	assert.Equal(t, http.StatusTooManyRequests, last.status, "20 por minuto por IP")
}

// No hay ruta que reciba el id de otra persona: todo es /yo y sale del `sub` firmado.
func TestUsuariosSecurity_OneUserCannotEditAnother(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	ana := signUp(t, app, victim)
	beto := signUp(t, app, "beto@wherever.test")

	r := send(t, app, http.MethodPatch, "/api/v1/usuarios/yo/privacidad", map[string]any{"ubicacion": true, "id": "otro", "usuario_id": "otro"}, beto)
	require.Equal(t, http.StatusOK, r.status)

	var anaProfile map[string]any
	require.NoError(t, json.Unmarshal([]byte(send(t, app, http.MethodGet, "/api/v1/usuarios/yo", nil, ana).body), &anaProfile))
	assert.Equal(t, victim, anaProfile["correo"])
	privacy, ok := anaProfile["privacidad"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, false, privacy["ubicacion"], "el cambio de Beto no toca a Ana")
}

func TestUsuariosSecurity_ExportLinkWorksOnce(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	access := signUp(t, app, victim)
	require.Equal(t, http.StatusAccepted, send(t, app, http.MethodPost, "/api/v1/usuarios/yo/exportar", nil, access).status)
	_, err := env.Job.RunOnce(t.Context())
	require.NoError(t, err)
	link, ok := env.Mail.Last(victim, mailer.KindExport)
	require.True(t, ok)

	first := send(t, app, http.MethodPost, "/api/v1/usuarios/exportaciones/descargar", map[string]string{"token": link.Token}, "")
	second := send(t, app, http.MethodPost, "/api/v1/usuarios/exportaciones/descargar", map[string]string{"token": link.Token}, "")
	forged := send(t, app, http.MethodPost, "/api/v1/usuarios/exportaciones/descargar", map[string]string{"token": strings.Repeat("B", 43)}, "")

	assert.Equal(t, http.StatusOK, first.status)
	assert.Equal(t, http.StatusBadRequest, second.status)
	assert.Equal(t, http.StatusBadRequest, forged.status)
	assert.NotContains(t, env.Logs.String(), link.Token)

	var doc privacidad.Export
	require.NoError(t, env.Mongo.DB().Collection(privacidad.ExportsCollection).FindOne(t.Context(), bson.D{}).Decode(&doc))
	assert.Empty(t, doc.Data, "el archivo con datos personales se borra al descargarlo")
	assert.Equal(t, privacidad.ExportDownloaded, doc.Status)
}

// El enlace de descarga vence a las 24 h aunque no se haya usado.
func TestUsuariosSecurity_ExportLinkExpiresAfter24h(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	access := signUp(t, app, victim)
	require.Equal(t, http.StatusAccepted, send(t, app, http.MethodPost, "/api/v1/usuarios/yo/exportar", nil, access).status)
	_, err := env.Job.RunOnce(t.Context())
	require.NoError(t, err)
	link, ok := env.Mail.Last(victim, mailer.KindExport)
	require.True(t, ok)

	var token struct {
		ExpiresAt time.Time `bson:"expira_en"`
		CreatedAt time.Time `bson:"creado_en"`
	}
	require.NoError(t, env.Mongo.DB().Collection(auth.TokensCollection).FindOne(t.Context(), bson.D{{Key: "tipo", Value: string(mailer.KindExport)}}).Decode(&token))
	assert.InDelta(t, (24 * time.Hour).Seconds(), token.ExpiresAt.Sub(token.CreatedAt).Seconds(), 1, "vida del enlace")

	user, err := env.Users.FindByEmail(t.Context(), victim)
	require.NoError(t, err)
	env.ExpireLinks(t, user.ID)
	expired := send(t, app, http.MethodPost, "/api/v1/usuarios/exportaciones/descargar", map[string]string{"token": link.Token}, "")
	assert.Equal(t, http.StatusBadRequest, expired.status, "vencido no descarga")
}

// Al eliminar la cuenta se cierran las sesiones: el JWT y el refresh de antes ya no sirven.
func TestUsuariosSecurity_DeletionInvalidatesOldTokens(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	r := send(t, app, http.MethodPost, "/api/v1/usuarios", registration(victim, "1995-05-17"), "")
	access, refresh := tokens(t, reply{status: http.StatusOK, body: r.body})

	require.Equal(t, http.StatusNoContent, send(t, app, http.MethodDelete, "/api/v1/usuarios/yo", map[string]string{"confirmacion": "ELIMINAR"}, access).status)

	assert.Equal(t, http.StatusUnauthorized, send(t, app, http.MethodGet, "/api/v1/usuarios/yo", nil, access).status)
	assert.Equal(t, http.StatusUnauthorized, send(t, app, http.MethodPost, "/api/v1/auth/refresh", map[string]string{"refresh_token": refresh}, "").status)
}

// nv-104: con el borrado en curso (quedó a medias) la cuenta no inicia sesión; un token que siguiera
// vivo solo alcanza GET /yo y repetir el borrado, que lo termina; todo lo demás con sesión = 403.
func TestUsuariosSecurity_DeletionInProgressOnlyRetries(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	live := signUp(t, app, victim)
	user, err := env.Users.FindByEmail(t.Context(), victim)
	require.NoError(t, err)
	_, err = env.Users.MarkForDeletion(t.Context(), user.ID, time.Now().UTC())
	require.NoError(t, err)

	assert.Equal(t, http.StatusUnauthorized, login(t, app, victim, authtest.Password).status, "ya no inicia sesión")
	for name, r := range map[string]reply{
		"PATCH /yo":     send(t, app, http.MethodPatch, "/api/v1/usuarios/yo", map[string]string{"nombre": "Otra"}, live),
		"PUT gustos":    send(t, app, http.MethodPut, "/api/v1/usuarios/yo/gustos", map[string]any{"categorias": []string{"a", "b", "c"}}, live),
		"POST exportar": send(t, app, http.MethodPost, "/api/v1/usuarios/yo/exportar", nil, live),
		"GET sesiones":  send(t, app, http.MethodGet, "/api/v1/auth/sesiones", nil, live),
		"PUT password":  send(t, app, http.MethodPut, "/api/v1/auth/password", map[string]string{"password_actual": authtest.Password, "password_nuevo": "NuevaClave9"}, live),
	} {
		assert.Equal(t, http.StatusForbidden, r.status, name)
	}
	require.Equal(t, http.StatusNoContent, send(t, app, http.MethodDelete, "/api/v1/usuarios/yo", map[string]string{"confirmacion": "ELIMINAR"}, live).status, "repetir el borrado lo termina")
	_, err = env.Users.FindByID(t.Context(), user.ID)
	assert.ErrorIs(t, err, usuarios.ErrNotFound)
	assert.Equal(t, http.StatusUnauthorized, send(t, app, http.MethodGet, "/api/v1/usuarios/yo", nil, live).status)
}

// Borrar la cuenta solo toca la propia: el token de Ana no borra a Beto, y sin token = 401.
func TestUsuariosSecurity_DeletionOnlyOwnAccount(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	ana := signUp(t, app, victim)
	signUp(t, app, "beto@wherever.test")

	assert.Equal(t, http.StatusUnauthorized, send(t, app, http.MethodDelete, "/api/v1/usuarios/yo", map[string]string{"confirmacion": "ELIMINAR"}, "").status)
	require.Equal(t, http.StatusNoContent, send(t, app, http.MethodDelete, "/api/v1/usuarios/yo", map[string]string{"confirmacion": "ELIMINAR"}, ana).status)

	beto, err := env.Users.FindByEmail(t.Context(), "beto@wherever.test")
	require.NoError(t, err)
	assert.Equal(t, usuarios.StatusActive, beto.Status, "la otra cuenta sigue intacta")
	_, err = env.Users.FindByEmail(t.Context(), victim)
	assert.ErrorIs(t, err, usuarios.ErrNotFound)
}

func TestUsuariosSecurity_AdulthoodByUTCDate(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	today := time.Now().UTC()

	minor := send(t, app, http.MethodPost, "/api/v1/usuarios", registration(victim, today.AddDate(-18, 0, 1).Format(validation.DateLayout)), "")
	adult := send(t, app, http.MethodPost, "/api/v1/usuarios", registration(victim, today.AddDate(-18, 0, 0).Format(validation.DateLayout)), "")

	assert.Equal(t, http.StatusUnprocessableEntity, minor.status)
	assert.Contains(t, minor.body, "fecha_nacimiento")
	assert.Equal(t, http.StatusCreated, adult.status, "cumple 18 hoy (UTC)")
}

func TestUsuariosSecurity_InjectionInQueryAndEmailIsHarmless(t *testing.T) {
	env := authEnv(t)
	app := env.App()
	signUp(t, app, victim)

	operator := send(t, app, http.MethodPost, "/api/v1/usuarios", map[string]any{
		"nombre": "X", "fecha_nacimiento": "1995-05-17", "correo": map[string]any{"$ne": nil}, "password": authtest.Password,
		"acepta_terminos": true, "version_terminos": "1",
	}, "")
	assert.Equal(t, http.StatusBadRequest, operator.status, "un objeto en lugar de texto no llega a MongoDB")

	for _, path := range []string{
		"/api/v1/usuarios/correo-disponible?correo[$ne]=x",
		"/api/v1/usuarios/correo-disponible?correo=%7B%22%24ne%22%3Anull%7D",
	} {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		resp, err := app.Test(req, -1)
		require.NoError(t, err)
		_ = resp.Body.Close()
		assert.Equal(t, http.StatusUnprocessableEntity, resp.StatusCode, path)
	}
	q := send(t, app, http.MethodGet, "/api/v1/ciudades/autocompletar?q=.%2A%7C%28", nil, "")
	assert.Equal(t, http.StatusOK, q.status)
	assert.Equal(t, "[]", strings.TrimSpace(q.body), "el texto se busca literal, no como regex")
}

// La página del enlace de exportación (nv-99) no devuelve nada de la URL y su CSP solo deja
// correr su propio script (por hash) y el fetch al mismo origen: sin unsafe-inline ni otros
// orígenes, y sin marcos.
func TestUsuariosSecurity_PaginaDeExportacionCSP(t *testing.T) {
	env := authEnv(t)
	r := send(t, env.App(), http.MethodGet, mailer.ExportPagePath+"?token=NO-VUELVE-EN-LA-PAGINA", nil, "")
	require.Equal(t, http.StatusOK, r.status)
	assert.NotContains(t, r.body, "NO-VUELVE-EN-LA-PAGINA")
	csp := r.headers.Get("Content-Security-Policy")
	assert.Regexp(t, `^default-src 'none'; script-src 'sha256-[A-Za-z0-9+/]{43}='; style-src 'sha256-[A-Za-z0-9+/]{43}='; `+
		`connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'$`, csp)
	assert.Equal(t, "DENY", r.headers.Get("X-Frame-Options"))
	assert.Equal(t, "nosniff", r.headers.Get("X-Content-Type-Options"))
}
