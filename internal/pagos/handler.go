package pagos

import (
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/WhereverApp2026/wherever-backend/internal/http/middleware"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/apperr"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/validation"
)

// POST /reservas/{id}/pago: política `pagos` de docs/rate-limit-matrix.md, 10 por hora por usuario.
const (
	politicaPagos = "pagos"
	limitePagos   = 10
	ventanaPagos  = time.Hour
)

var (
	uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
	errCuerpo   = errors.New("cuerpo con más de un valor JSON")
)

// Handler traduce HTTP ↔ service. No toca la base ni atrapa pánicos (test de arquitectura).
type Handler struct {
	svc       *Service
	validator *validation.Validator
	active    fiber.Handler
}

// NewHandler recibe el service y el validador por constructor.
func NewHandler(svc *Service, v *validation.Validator) *Handler {
	return &Handler{svc: svc, validator: v}
}

// WithActiveGuard agrega usuarios.RequireActive a las rutas con token.
func (h *Handler) WithActiveGuard(guard fiber.Handler) *Handler {
	h.active = guard
	return h
}

// Routes registra las rutas de nv-60. Cumple httpapi.Module.
func (h *Handler) Routes(v1 fiber.Router, limiter *middleware.Limiter) {
	with := func(first fiber.Handler, fn fiber.Handler) []fiber.Handler {
		out := []fiber.Handler{first}
		if h.active != nil {
			out = append(out, h.active)
		}
		return append(out, fn)
	}
	consumidor := middleware.RequireRoles(middleware.RoleConsumer)
	dueno := middleware.RequireRoles(middleware.RoleMerchant)

	cobrar := with(consumidor, h.cobrar)
	if limiter != nil {
		cobrar = append([]fiber.Handler{limiter.WindowUser(politicaPagos, limitePagos, ventanaPagos)}, cobrar...)
	}
	v1.Post("/reservas/:id/pago", cobrar...)
	v1.Post("/webhooks/stripe", h.webhook)
	v1.Get("/pagos/:id/estado", with(consumidor, h.estado)...)
	v1.Get("/negocios/:id/reservas/:rid/cobro", with(dueno, h.cobro)...)
	v1.Post("/negocios/:id/cobros/conectar", with(dueno, h.conectar)...)
	v1.Get("/negocios/:id/saldo", with(dueno, h.saldo)...)
	v1.Get("/negocios/:id/liquidaciones", with(dueno, h.liquidaciones)...)
	v1.Get("/negocios/:id/cobros", with(dueno, h.cobros)...)
	v1.Get("/cobros/regreso", regreso)
}

// RutaRegreso es la ruta completa de la página de regreso, para armar las URL de Stripe.
const RutaRegreso = "/api/v1/cobros/regreso"

// Páginas a donde regresa el registro de Stripe (nv-98). Sin datos del negocio ni estilos: la
// CSP global es `default-src 'none'`.
const (
	paginaListo = `<!doctype html><html lang="es"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1"><title>Wherever</title></head>` +
		`<body><h1>¡Listo!</h1><p>Terminaste el registro de cobros. Vuelve a la app de Wherever: ` +
		`en unos minutos tus cobros aparecerán activos.</p></body></html>`
	paginaReintentar = `<!doctype html><html lang="es"><head><meta charset="utf-8">` +
		`<meta name="viewport" content="width=device-width, initial-scale=1"><title>Wherever</title></head>` +
		`<body><h1>El enlace venció</h1><p>Vuelve a la app de Wherever y toca «Conectar cobros» otra vez ` +
		`para seguir con tu registro.</p></body></html>`
)

// regreso es la página pública de `return_url` (`?resultado=listo`) y `refresh_url` del
// registro de Stripe; cualquier otro valor muestra la de reintentar.
func regreso(c *fiber.Ctx) error {
	page := paginaReintentar
	if c.Query("resultado") == "listo" {
		page = paginaListo
	}
	c.Set(fiber.HeaderCacheControl, "no-store")
	c.Set(fiber.HeaderContentType, fiber.MIMETextHTMLCharsetUTF8)
	return c.Status(fiber.StatusOK).SendString(page)
}

func claims(c *fiber.Ctx) *middleware.Claims {
	cl, _ := middleware.ClaimsFrom(c)
	return cl
}

func send(c *fiber.Ctx, v any) error {
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.Status(fiber.StatusOK).JSON(v)
}

func (h *Handler) cobrar(c *fiber.Ctx) error {
	llave := strings.TrimSpace(c.Get("Idempotency-Key"))
	if !uuidPattern.MatchString(llave) {
		return apperr.BadRequest("falta la cabecera Idempotency-Key (UUID)")
	}
	var req CobrarRequest
	if err := DecodeEstricto(c.Body(), &req); err != nil {
		return apperr.BadRequest("cuerpo JSON inválido")
	}
	out, err := h.svc.Cobrar(c.UserContext(), claims(c), c.Params("id"), strings.ToLower(llave))
	if err != nil {
		return err
	}
	return send(c, out)
}

// webhook lee el cuerpo crudo: la firma se verifica antes de interpretar el JSON.
func (h *Handler) webhook(c *fiber.Ctx) error {
	if err := h.svc.Webhook(c.UserContext(), c.Body(), c.Get("Stripe-Signature")); err != nil {
		return err
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"recibido": true})
}

func (h *Handler) estado(c *fiber.Ctx) error {
	out, err := h.svc.Estado(c.UserContext(), claims(c), c.Params("id"))
	if err != nil {
		return err
	}
	return send(c, out)
}

func (h *Handler) cobro(c *fiber.Ctx) error {
	out, err := h.svc.Cobro(c.UserContext(), claims(c), c.Params("id"), c.Params("rid"))
	if err != nil {
		return err
	}
	return send(c, out)
}

func (h *Handler) conectar(c *fiber.Ctx) error {
	var req struct{}
	if err := DecodeEstricto(c.Body(), &req); err != nil {
		return apperr.BadRequest("cuerpo JSON inválido")
	}
	out, err := h.svc.Conectar(c.UserContext(), claims(c), c.Params("id"))
	if err != nil {
		return err
	}
	return send(c, out)
}

func (h *Handler) saldo(c *fiber.Ctx) error {
	out, err := h.svc.Saldo(c.UserContext(), claims(c), c.Params("id"))
	if err != nil {
		return err
	}
	return send(c, out)
}

func (h *Handler) liquidaciones(c *fiber.Ctx) error {
	q := NewLiquidacionesQuery()
	if err := c.QueryParser(&q); err != nil {
		return apperr.BadRequest("parámetros inválidos")
	}
	if err := h.validator.Struct(q); err != nil {
		return err
	}
	out, err := h.svc.Liquidaciones(c.UserContext(), claims(c), c.Params("id"), q)
	if err != nil {
		return err
	}
	return send(c, out)
}

func (h *Handler) cobros(c *fiber.Ctx) error {
	q := NewCobrosQuery()
	if err := c.QueryParser(&q); err != nil {
		return apperr.BadRequest("parámetros inválidos")
	}
	if err := h.validator.Struct(q); err != nil {
		return err
	}
	out, err := h.svc.Cobros(c.UserContext(), claims(c), c.Params("id"), q)
	if err != nil {
		return err
	}
	return send(c, out)
}
