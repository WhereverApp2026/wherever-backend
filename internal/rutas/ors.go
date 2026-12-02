package rutas

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"
)

// ORSURL es la API pública de OpenRouteService. HeiGIT la movió aquí: `api.openrouteservice.org`
// responde 410 desde el 2026-11-24 (spec nv-103).
const ORSURL = "https://api.heigit.org/openrouteservice"

// Plazo es el tiempo máximo de una consulta a ORS (spec nv-102).
const Plazo = 5 * time.Second

// limiteCuerpo acota lo que se lee de la respuesta: una ruta de 100 km en auto pesa unos cientos
// de KB.
const limiteCuerpo = 4 << 20

// Errores del proveedor. ErrSinRuta es del pedido (un punto lejos de toda calle) y no pausa a
// ORS; los demás sí.
var (
	ErrSinRuta   = errors.New("rutas: el proveedor no encontró ruta")
	ErrCuota     = errors.New("rutas: cuota del proveedor agotada")
	ErrProveedor = errors.New("rutas: respuesta inválida del proveedor")
)

// estadoError guarda el estado HTTP de ORS para el log.
type estadoError struct {
	causa  error
	estado int
}

func (e *estadoError) Error() string { return fmt.Sprintf("%s: estado %d", e.causa, e.estado) }

func (e *estadoError) Unwrap() error { return e.causa }

// Proveedor calcula la ruta de un perfil entre dos puntos. Lo implementa ORS.
type Proveedor interface {
	Ruta(ctx context.Context, perfil string, desde, hasta Punto) (Ruta, error)
}

// ORS consulta `POST /v2/directions/{perfil}/geojson` con la llave en `Authorization`, nunca en
// la URL. A ORS solo viajan las dos coordenadas.
type ORS struct {
	base  string
	llave string
	http  *http.Client
}

// NewORS recibe la llave y la URL base (vacía = ORSURL).
func NewORS(llave, base string) *ORS {
	if base == "" {
		base = ORSURL
	}
	return &ORS{base: base, llave: llave, http: &http.Client{Timeout: Plazo}}
}

type pedidoORS struct {
	Coordinates  [][2]float64 `json:"coordinates"`
	Language     string       `json:"language"`
	Instructions bool         `json:"instructions"`
	Units        string       `json:"units"`
}

type respuestaORS struct {
	Features []struct {
		Geometry struct {
			Coordinates [][]float64 `json:"coordinates"`
		} `json:"geometry"`
		Properties struct {
			Summary struct {
				Distance float64 `json:"distance"`
				Duration float64 `json:"duration"`
			} `json:"summary"`
			Segments []struct {
				Steps []struct {
					Distance    float64 `json:"distance"`
					Duration    float64 `json:"duration"`
					Type        int     `json:"type"`
					Instruction string  `json:"instruction"`
					WayPoints   []int   `json:"way_points"`
				} `json:"steps"`
			} `json:"segments"`
		} `json:"properties"`
	} `json:"features"`
}

// Ruta pide la ruta en español con indicaciones. GeoJSON da la línea como [lng, lat] sin
// codificar; aquí se voltea a [lat, lng].
func (o *ORS) Ruta(ctx context.Context, perfil string, desde, hasta Punto) (Ruta, error) {
	cuerpo, err := json.Marshal(pedidoORS{
		Coordinates: [][2]float64{{desde.Lng, desde.Lat}, {hasta.Lng, hasta.Lat}},
		Language:    "es", Instructions: true, Units: "m",
	})
	if err != nil {
		return Ruta{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.base+"/v2/directions/"+perfil+"/geojson", bytes.NewReader(cuerpo))
	if err != nil {
		return Ruta{}, err
	}
	req.Header.Set("Authorization", o.llave)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/geo+json, application/json")
	resp, err := o.http.Do(req)
	if err != nil {
		return Ruta{}, err
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusTooManyRequests:
		return Ruta{}, &estadoError{causa: ErrCuota, estado: resp.StatusCode}
	case resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound:
		return Ruta{}, &estadoError{causa: ErrSinRuta, estado: resp.StatusCode}
	case resp.StatusCode != http.StatusOK:
		return Ruta{}, &estadoError{causa: ErrProveedor, estado: resp.StatusCode}
	}
	var body respuestaORS
	if err := json.NewDecoder(io.LimitReader(resp.Body, limiteCuerpo)).Decode(&body); err != nil {
		return Ruta{}, fmt.Errorf("%w: %w", ErrProveedor, err)
	}
	return convertir(body)
}

func convertir(body respuestaORS) (Ruta, error) {
	if len(body.Features) == 0 || len(body.Features[0].Geometry.Coordinates) < 2 {
		return Ruta{}, fmt.Errorf("%w: sin geometría", ErrProveedor)
	}
	f := body.Features[0]
	geo := make([][2]float64, 0, len(f.Geometry.Coordinates))
	for _, c := range f.Geometry.Coordinates {
		if len(c) < 2 {
			return Ruta{}, fmt.Errorf("%w: punto inválido", ErrProveedor)
		}
		geo = append(geo, [2]float64{redondear5(c[1]), redondear5(c[0])})
	}
	pasos := []Paso{}
	for _, seg := range f.Properties.Segments {
		for _, st := range seg.Steps {
			p := Paso{
				Instruccion: st.Instruction, DistanciaM: int(math.Round(st.Distance)), DuracionS: int(math.Round(st.Duration)),
				Maniobra: Maniobra(st.Type), Punto: geo[0],
			}
			if len(st.WayPoints) > 0 && st.WayPoints[0] >= 0 && st.WayPoints[0] < len(geo) {
				p.Punto = geo[st.WayPoints[0]]
			}
			pasos = append(pasos, p)
		}
	}
	return Ruta{
		Fuente: FuenteORS, DistanciaM: int(math.Round(f.Properties.Summary.Distance)),
		DuracionS: int(math.Round(f.Properties.Summary.Duration)), Geometria: geo, Pasos: pasos,
	}, nil
}

// redondear5 deja 5 decimales (~1 m): basta para dibujar y achica la respuesta.
func redondear5(v float64) float64 { return math.Round(v*1e5) / 1e5 }
