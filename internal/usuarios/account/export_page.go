package account

import (
	"github.com/gofiber/fiber/v2"

	"github.com/WhereverApp2026/wherever-backend/internal/http/middleware"
)

// Página que abre el enlace del correo de «Exportar mis datos» (nv-99). El token viene en el
// fragmento (`#token=`), que el navegador no manda al servidor: lo canjea este script con
// `POST /usuarios/exportaciones/descargar` y entrega el JSON como archivo. El canje espera al
// botón, para que un precargador de enlaces del correo no gaste el token de un solo uso. Al
// cargar, el script quita el fragmento de la barra de direcciones y del historial.
const (
	exportPageStyle = `body{font-family:system-ui,sans-serif;max-width:32rem;margin:3rem auto;padding:0 1rem;` +
		`line-height:1.5;color:#1b1b1f}button{font:inherit;padding:.75rem 1.5rem;border:0;border-radius:.5rem;` +
		`background:#1b1b1f;color:#fff;cursor:pointer}button:disabled{opacity:.5;cursor:default}` +
		`@media (prefers-color-scheme:dark){body{background:#121214;color:#eee}button{background:#eee;color:#121214}}`

	exportPageScript = `(function () {
  var token = new URLSearchParams(location.hash.slice(1)).get('token') || '';
  if (location.hash) { history.replaceState(null, '', location.pathname); }
  var boton = document.getElementById('descargar');
  var estado = document.getElementById('estado');
  function terminar(texto) { token = ''; boton.hidden = true; estado.textContent = texto; }
  function reintentar(texto) { boton.disabled = false; estado.textContent = texto; }
  if (!token) {
    terminar('Este enlace está incompleto. Ábrelo completo desde el correo o pide otra copia en la app de Wherever.');
    return;
  }
  boton.hidden = false;
  boton.addEventListener('click', function () {
    boton.disabled = true;
    estado.textContent = 'Preparando tu archivo…';
    fetch('/api/v1/usuarios/exportaciones/descargar', {
      method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ token: token }),
      credentials: 'omit', cache: 'no-store', referrerPolicy: 'no-referrer'
    }).then(function (r) {
      if (r.ok) {
        return r.blob().then(function (datos) {
          var url = URL.createObjectURL(datos);
          var enlace = document.createElement('a');
          enlace.href = url;
          enlace.download = 'mis-datos-wherever.json';
          document.body.appendChild(enlace);
          enlace.click();
          enlace.remove();
          setTimeout(function () { URL.revokeObjectURL(url); }, 60000);
          terminar('Listo: se descargó «mis-datos-wherever.json». Por seguridad el enlace ya no sirve; si necesitas otra copia, pídela en la app.');
        });
      }
      if (r.status === 429) { return reintentar('Demasiados intentos. Espera un minuto y vuelve a tocar el botón.'); }
      if (r.status === 400 || r.status === 410 || r.status === 422) {
        return terminar('Este enlace venció o ya se usó. Pide otra copia de tus datos en la app de Wherever.');
      }
      reintentar('No pudimos preparar tu archivo. Intenta de nuevo en unos minutos.');
    }).catch(function () { reintentar('No hay conexión. Revisa tu internet y vuelve a intentar.'); });
  });
})();`

	exportPage = `<!doctype html><html lang="es"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1"><meta name="referrer" content="no-referrer">` +
		`<title>Tus datos de Wherever</title><style>` + exportPageStyle + `</style></head>` +
		`<body><h1>Tus datos de Wherever</h1><p>Descarga la copia de tus datos que pediste. El enlace sirve una sola vez.</p>` +
		`<button id="descargar" type="button" hidden>Descargar mis datos</button><p id="estado" role="status"></p>` +
		`<noscript><p>Activa JavaScript para descargar tus datos.</p></noscript>` +
		`<script>` + exportPageScript + `</script></body></html>`
)

// exportPageCSP deja correr solo el script y el estilo de arriba (por su hash) y el `fetch` al
// mismo origen; se calcula del contenido, así que no se desfasa al editarlos.
var exportPageCSP = middleware.PageCSP(exportPageScript, exportPageStyle)

// exportPageHandler sirve la página pública; no lee el token ni datos de la cuenta.
func exportPageHandler(c *fiber.Ctx) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set(fiber.HeaderContentSecurityPolicy, exportPageCSP)
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	return c.Status(fiber.StatusOK).SendString(exportPage)
}
