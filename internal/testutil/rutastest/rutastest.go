// Package rutastest es un servidor local que imita OpenRouteService Directions v2 (interfaz
// externa, nv-102). Las pruebas usan el cliente real contra él y cambian su estado, su demora o
// su falla. Nunca toca la API real.
package rutastest

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

// Llave es la llave de prueba: solo vale contra este doble.
const Llave = "llave-ors-del-doble" // #nosec G101 -- llave del doble, no de ORS

// Pedido es lo que el doble recibió en una llamada.
type Pedido struct {
	Perfil        string
	Autorizacion  string
	Consulta      string
	Coordenadas   [][2]float64
	Idioma        string
	Instrucciones bool
}

// Servidor imita `POST /v2/directions/{perfil}/geojson`.
type Servidor struct {
	URL string

	mu      sync.Mutex
	estado  int
	tardar  time.Duration
	pedidos []Pedido
}

// Nuevo arranca el servidor respondiendo 200; se cierra al terminar la prueba.
func Nuevo(t testing.TB) *Servidor {
	t.Helper()
	s := &Servidor{estado: http.StatusOK}
	srv := httptest.NewServer(http.HandlerFunc(s.responder))
	t.Cleanup(srv.Close)
	s.URL = srv.URL
	return s
}

// Fallar responde con ese estado (429, 500, 404…).
func (s *Servidor) Fallar(estado int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.estado = estado
}

// Tardar demora cada respuesta.
func (s *Servidor) Tardar(d time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tardar = d
}

// Reiniciar vuelve a 200 sin demora y olvida los pedidos.
func (s *Servidor) Reiniciar() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.estado, s.tardar, s.pedidos = http.StatusOK, 0, nil
}

// Pedidos son las llamadas recibidas, en orden.
func (s *Servidor) Pedidos() []Pedido {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Pedido(nil), s.pedidos...)
}

type cuerpo struct {
	Coordinates  [][2]float64 `json:"coordinates"`
	Language     string       `json:"language"`
	Instructions bool         `json:"instructions"`
}

// leer valida la ruta y el cuerpo como ORS; false = 400.
func leer(r *http.Request) (string, cuerpo, bool) {
	perfil, ok := strings.CutPrefix(r.URL.Path, "/v2/directions/")
	perfil, geo := strings.CutSuffix(perfil, "/geojson")
	var c cuerpo
	if !ok || !geo || r.Method != http.MethodPost || json.NewDecoder(r.Body).Decode(&c) != nil || len(c.Coordinates) != 2 {
		return "", cuerpo{}, false
	}
	return perfil, c, true
}

func (s *Servidor) responder(w http.ResponseWriter, r *http.Request) {
	perfil, c, ok := leer(r)
	if !ok {
		http.Error(w, `{"error":{"code":2000,"message":"pedido inválido"}}`, http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	s.pedidos = append(s.pedidos, Pedido{
		Perfil: perfil, Autorizacion: r.Header.Get("Authorization"), Consulta: r.URL.RawQuery,
		Coordenadas: c.Coordinates, Idioma: c.Language, Instrucciones: c.Instructions,
	})
	estado, tardar := s.estado, s.tardar
	s.mu.Unlock()
	if tardar > 0 {
		select {
		case <-time.After(tardar):
		case <-r.Context().Done():
			return
		}
	}
	if r.Header.Get("Authorization") != Llave {
		estado = http.StatusForbidden
	}
	if estado != http.StatusOK {
		http.Error(w, `{"error":"falla del doble"}`, estado)
		return
	}
	w.Header().Set("Content-Type", "application/geo+json;charset=UTF-8")
	_ = json.NewEncoder(w).Encode(ruta(c.Coordinates[0], c.Coordinates[1]))
}

// ruta arma una respuesta GeoJSON como la de ORS: tres puntos (salida, esquina, llegada) y tres
// pasos en español. Las coordenadas van como ORS, [lng, lat].
func ruta(a, b [2]float64) map[string]any {
	esquina := [2]float64{b[0], a[1]}
	paso := func(dist, dur float64, tipo int, texto string, desde, hasta int) map[string]any {
		return map[string]any{"distance": dist, "duration": dur, "type": tipo, "instruction": texto, "name": "-", "way_points": []int{desde, hasta}}
	}
	return map[string]any{
		"type": "FeatureCollection",
		"features": []any{map[string]any{
			"type": "Feature",
			"properties": map[string]any{
				"summary": map[string]any{"distance": 1234.5, "duration": 987.6},
				"segments": []any{map[string]any{
					"distance": 1234.5, "duration": 987.6,
					"steps": []any{
						paso(800.2, 640.1, 11, "Diríjase al este por Avenida Juárez", 0, 1),
						paso(434.3, 347.5, 1, "Gire a la derecha por Calle Madero", 1, 2),
						paso(0, 0, 10, "Ha llegado a su destino", 2, 2),
					},
				}},
				"way_points": []int{0, 2},
			},
			"geometry": map[string]any{"type": "LineString", "coordinates": [][2]float64{a, esquina, b}},
		}},
	}
}
