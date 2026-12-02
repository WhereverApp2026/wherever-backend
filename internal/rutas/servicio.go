package rutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// Vigencias y tamaños en memoria (spec nv-102).
const (
	// Vigencia de una ruta de ORS en la caché.
	Vigencia = time.Hour
	// Pausa sin llamar a ORS tras una cuota agotada, un error del servidor o un plazo vencido:
	// con ORS caído, cada petición esperaría el plazo de 5 s.
	Pausa       = time.Minute
	maxEntradas = 512
)

// Motivos del respaldo en el log (`motivo`).
const (
	MotivoTransporte = "transporte_publico"
	MotivoSinLlave   = "sin_llave"
	MotivoPausa      = "pausa"
	MotivoLimiteDia  = "limite_dia"
	MotivoCuota      = "cuota"
	MotivoSinRuta    = "sin_ruta"
	MotivoPlazo      = "plazo"
	MotivoProveedor  = "proveedor"
)

type entrada struct {
	ruta   Ruta
	expira time.Time
}

// Servicio da la ruta con caché y tope diario en memoria por instancia: no gasta comandos de
// Redis (Upstash cobra cada uno). El tope es por instancia; ORS_LIMITE_DIA lo reparte.
type Servicio struct {
	prov      Proveedor // nil = sin llave
	limiteDia int
	plazo     time.Duration
	log       *slog.Logger
	now       func() time.Time

	mu     sync.Mutex
	cache  map[string]entrada
	dia    string
	usadas int
	pausa  time.Time
}

// NewServicio arma el servicio; prov nil (sin ORS_API_KEY) siempre estima.
func NewServicio(prov Proveedor, limiteDia int, log *slog.Logger) *Servicio {
	return &Servicio{prov: prov, limiteDia: limiteDia, plazo: Plazo, log: log, now: time.Now, cache: map[string]entrada{}}
}

// WithClock fija el reloj (pruebas).
func (s *Servicio) WithClock(now func() time.Time) *Servicio {
	s.now = now
	return s
}

// WithPlazo cambia el plazo (pruebas del proveedor lento).
func (s *Servicio) WithPlazo(d time.Duration) *Servicio {
	s.plazo = d
	return s
}

// Reset vacía la caché, el conteo del día y la pausa.
func (s *Servicio) Reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache, s.dia, s.usadas, s.pausa = map[string]entrada{}, "", 0, time.Time{}
}

// Usadas son las llamadas a ORS de hoy en esta instancia.
func (s *Servicio) Usadas() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dia != s.now().UTC().Format(time.DateOnly) {
		return 0
	}
	return s.usadas
}

func llave(modo string, a, b Punto) string {
	return fmt.Sprintf("%s|%.4f,%.4f|%.4f,%.4f", modo, a.Lat, a.Lng, b.Lat, b.Lng)
}

// Ruta nunca falla: sin ORS devuelve la estimación. Los puntos ya vienen validados.
func (s *Servicio) Ruta(ctx context.Context, modo string, desde, hasta Punto) Ruta {
	desde, hasta = desde.Redondear(), hasta.Redondear()
	perfil, ok := Perfil(modo)
	if !ok {
		return s.respaldo(ctx, modo, desde, hasta, MotivoTransporte, 0)
	}
	if s.prov == nil {
		return s.respaldo(ctx, modo, desde, hasta, MotivoSinLlave, 0)
	}
	k := llave(modo, desde, hasta)
	if r, ok := s.leer(k); ok {
		return r
	}
	if motivo := s.tomar(); motivo != "" {
		return s.respaldo(ctx, modo, desde, hasta, motivo, 0)
	}
	cctx, cancel := context.WithTimeout(ctx, s.plazo)
	defer cancel()
	r, err := s.prov.Ruta(cctx, perfil, desde, hasta)
	if err != nil {
		motivo, estado := clasificar(err)
		if motivo != MotivoSinRuta {
			s.pausar()
		}
		return s.respaldo(ctx, modo, desde, hasta, motivo, estado)
	}
	r.Modo = modo
	s.guardar(k, r)
	return r
}

// respaldo estima y lo deja en el log sin coordenadas (son la ubicación de alguien).
// Transporte público y sin llave son lo esperado: no avisan.
func (s *Servicio) respaldo(ctx context.Context, modo string, desde, hasta Punto, motivo string, estado int) Ruta {
	if motivo != MotivoTransporte && motivo != MotivoSinLlave {
		attrs := []any{slog.String("parte", "rutas"), slog.String("evento", "ruta_estimada"), slog.String("motivo", motivo), slog.String("modo", modo)}
		if estado != 0 {
			attrs = append(attrs, slog.Int("estado", estado))
		}
		s.log.WarnContext(ctx, "rutas: se estimó la ruta", attrs...)
	}
	return Estimar(modo, desde, hasta)
}

func clasificar(err error) (string, int) {
	var estado int
	var ee *estadoError
	if errors.As(err, &ee) {
		estado = ee.estado
	}
	switch {
	case errors.Is(err, ErrSinRuta):
		return MotivoSinRuta, estado
	case errors.Is(err, ErrCuota):
		return MotivoCuota, estado
	case errors.Is(err, context.DeadlineExceeded):
		return MotivoPlazo, estado
	default:
		return MotivoProveedor, estado
	}
}

// tomar cuenta una llamada del día; devuelve el motivo si no se puede llamar.
func (s *Servicio) tomar() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if now.Before(s.pausa) {
		return MotivoPausa
	}
	if hoy := now.UTC().Format(time.DateOnly); s.dia != hoy {
		s.dia, s.usadas = hoy, 0
	}
	if s.usadas >= s.limiteDia {
		return MotivoLimiteDia
	}
	s.usadas++
	return ""
}

func (s *Servicio) pausar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pausa = s.now().Add(Pausa)
}

func (s *Servicio) leer(k string) (Ruta, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.cache[k]
	if !ok || !s.now().Before(e.expira) {
		return Ruta{}, false
	}
	return e.ruta, true
}

func (s *Servicio) guardar(k string, r Ruta) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	if len(s.cache) >= maxEntradas {
		for key, e := range s.cache {
			if !now.Before(e.expira) {
				delete(s.cache, key)
			}
		}
		if len(s.cache) >= maxEntradas {
			s.cache = map[string]entrada{}
		}
	}
	s.cache[k] = entrada{ruta: r, expira: now.Add(Vigencia)}
}
