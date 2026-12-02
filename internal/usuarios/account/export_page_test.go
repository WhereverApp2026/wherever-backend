package account

import (
	"crypto/sha256"
	"encoding/base64"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExportPage_CSPAllowsExactlyTheEmbeddedScript(t *testing.T) {
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	app.Get("/p", exportPageHandler)

	resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/p", nil), -1)
	require.NoError(t, err)
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)

	assert.Equal(t, http.StatusOK, resp.StatusCode)
	assert.Equal(t, "no-store", resp.Header.Get(fiber.HeaderCacheControl))
	assert.Contains(t, string(body), "<script>"+exportPageScript+"</script>", "el hash se calcula sobre el texto exacto")
	assert.Contains(t, string(body), "<style>"+exportPageStyle+"</style>")
	sum := sha256.Sum256([]byte(exportPageScript))
	assert.Contains(t, resp.Header.Get(fiber.HeaderContentSecurityPolicy), "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'")
}

func TestExportPage_ScriptRedeemsOnClickWithoutTheTokenInTheURL(t *testing.T) {
	assert.Contains(t, exportPageScript, "addEventListener('click'", "el canje espera al botón: un precargador no gasta el token")
	assert.Contains(t, exportPageScript, "history.replaceState", "el fragmento sale de la barra y del historial")
	assert.Contains(t, exportPageScript, "fetch('/api/v1/usuarios/exportaciones/descargar'")
	assert.Contains(t, exportPageScript, "body: JSON.stringify({ token: token })")
	assert.NotContains(t, exportPageScript, "console.", "el token nunca va a la consola")
	assert.NotContains(t, exportPageScript, "?token", "ni a la URL")
}
