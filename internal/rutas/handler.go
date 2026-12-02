package rutas

import (
	"errors"
	"time"

	"github.com/gofiber/fiber/v2"

	"github.com/WhereverApp2026/wherever-backend/internal/http/middleware"
	"github.com/WhereverApp2026/wherever-backend/internal/planes"
	"github.com/WhereverApp2026/wherever-backend/internal/shared/apperr"
)

// Límite por persona (docs/rate-limit-matrix.md): `rate:ruta:{usuario}`, ventana fija.
const (
	PolicyRuta  = "ruta"
	LimiteRuta  = 60
	VentanaRuta = time.Hour
)

// Handler traduce HTTP ↔ Servicio. No toca la base ni atrapa pánicos (test de arquitectura).
type Handler struct {
	svc    *Servicio
	active fiber.Handler
}

// NewHandler recibe el servicio por constructor.
func NewHandler(svc *Servicio) *Handler { return &Handler{svc: svc} }

// WithActiveGuard agrega usuarios.RequireActive.
func (h *Handler) WithActiveGuard(guard fiber.Handler) *Handler {
	h.active = guard
	return h
}

// Routes registra GET /api/v1/geo/ruta. Cumple httpapi.Module.
func (h *Handler) Routes(v1 fiber.Router, limiter *middleware.Limiter) {
	chain := []fiber.Handler{middleware.RequireAuth()}
	if limiter != nil {
		chain = append(chain, limiter.WindowUser(PolicyRuta, LimiteRuta, VentanaRuta))
	}
	if h.active != nil {
		chain = append(chain, h.active)
	}
	v1.Get("/geo/ruta", append(chain, h.ruta)...)
}

func (h *Handler) ruta(c *fiber.Ctx) error {
	modo, desde, hasta, err := Validar(c.Query("modo"), c.Query("desde"), c.Query("hasta"))
	if err != nil {
		return err
	}
	// La ruta empieza en la ubicación de la persona: nada de cachés compartidas.
	c.Set(fiber.HeaderCacheControl, "no-store")
	return c.JSON(h.svc.Ruta(c.UserContext(), modo, desde, hasta))
}

// Validar lee la consulta: `modo` vacío = a_pie; puntos «lat,lng» a no más de
// DistanciaMaximaKm en línea recta. Cualquier falla = 422 con sus campos.
func Validar(modo, desdeS, hastaS string) (string, Punto, Punto, error) {
	if modo == "" {
		modo = planes.MobilityWalk
	}
	var campos []apperr.FieldError
	if !ModoValido(modo) {
		campos = append(campos, apperr.FieldError{Field: "modo", Message: "usa a_pie, auto, bicicleta o transporte_publico"})
	}
	desde, err := ParsePunto(desdeS)
	if err != nil {
		campos = append(campos, apperr.FieldError{Field: "desde", Message: mensajePunto(err)})
	}
	hasta, err2 := ParsePunto(hastaS)
	if err2 != nil {
		campos = append(campos, apperr.FieldError{Field: "hasta", Message: mensajePunto(err2)})
	}
	if len(campos) > 0 {
		return "", Punto{}, Punto{}, apperr.Validation("parámetros inválidos", campos...)
	}
	if DistanciaKm(desde, hasta) > DistanciaMaximaKm {
		return "", Punto{}, Punto{}, apperr.Validation("los puntos están a más de 100 km",
			apperr.FieldError{Field: "hasta", Message: "a más de 100 km en línea recta"})
	}
	return modo, desde, hasta, nil
}

func mensajePunto(err error) string {
	if errors.Is(err, ErrRango) {
		return "coordenada fuera de rango"
	}
	return "usa lat,lng en grados"
}
