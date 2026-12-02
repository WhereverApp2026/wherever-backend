// Package rutas da indicaciones paso a paso entre dos puntos (spec nv-102) para «Cómo llegar»
// y «Navegación». Las pide a OpenRouteService desde el backend (la llave no viaja en la app),
// con caché en memoria por instancia y un tope diario por instancia. Sin llave, con el
// proveedor caído o lento, al llegar al tope o en transporte público, la ruta se estima en
// línea recta × factor de calle con las velocidades de los planes, sin 5xx.
package rutas

import (
	"errors"
	"math"
	"strconv"
	"strings"

	"github.com/WhereverApp2026/wherever-backend/internal/planes"
)

// Fuentes de una ruta.
const (
	FuenteORS      = "ors"
	FuenteEstimada = "estimada"
)

// DistanciaMaximaKm es la línea recta máxima entre los dos puntos: la app pide rutas dentro de
// una ciudad; más que esto es un error de la app o un abuso de la cuota (422).
const DistanciaMaximaKm = 100.0

// decimales de la coordenada: 4 (~11 m) es la llave de la caché y lo que viaja a ORS.
const decimales = 4

// perfiles lleva cada movilidad de los planes a su perfil de ORS. `transporte_publico` no está:
// ORS no tiene transporte público y esa movilidad siempre se estima.
var perfiles = map[string]string{
	planes.MobilityWalk: "foot-walking",
	planes.MobilityCar:  "driving-car",
	planes.MobilityBike: "cycling-regular",
}

// Perfil devuelve el perfil de ORS del modo; false si el modo se estima siempre.
func Perfil(modo string) (string, bool) {
	p, ok := perfiles[modo]
	return p, ok
}

// ModoValido dice si el modo está en el catálogo de movilidades de los planes.
func ModoValido(modo string) bool {
	_, ok := planes.DefaultVelocidades()[modo]
	return ok
}

// Punto es una coordenada en grados.
type Punto struct {
	Lat, Lng float64
}

// Errores de ParsePunto.
var (
	ErrFormato = errors.New("usa lat,lng")
	ErrRango   = errors.New("coordenada fuera de rango")
)

// ParsePunto lee «lat,lng» en grados decimales.
func ParsePunto(s string) (Punto, error) {
	latS, lngS, ok := strings.Cut(strings.TrimSpace(s), ",")
	if !ok {
		return Punto{}, ErrFormato
	}
	lat, err1 := strconv.ParseFloat(strings.TrimSpace(latS), 64)
	lng, err2 := strconv.ParseFloat(strings.TrimSpace(lngS), 64)
	if err1 != nil || err2 != nil {
		return Punto{}, ErrFormato
	}
	// !(x <= y) también rechaza NaN.
	if !(math.Abs(lat) <= 90) || !(math.Abs(lng) <= 180) {
		return Punto{}, ErrRango
	}
	return Punto{Lat: lat, Lng: lng}, nil
}

// Redondear lleva el punto a 4 decimales.
func (p Punto) Redondear() Punto {
	f := math.Pow10(decimales)
	return Punto{Lat: math.Round(p.Lat*f) / f, Lng: math.Round(p.Lng*f) / f}
}

// LatLng es el punto como [lat, lng], el orden de GeoPoint en osmdroid.
func (p Punto) LatLng() [2]float64 { return [2]float64{p.Lat, p.Lng} }

// DistanciaKm es la línea recta entre los dos puntos.
func DistanciaKm(a, b Punto) float64 { return planes.Haversine(a.Lat, a.Lng, b.Lat, b.Lng) }

// Paso es una indicación de la ruta.
type Paso struct {
	Instruccion string `json:"instruccion"`
	DistanciaM  int    `json:"distancia_m"`
	DuracionS   int    `json:"duracion_s"`
	// Maniobra es el tipo de giro para el ícono de «Navegación» (ver maniobras).
	Maniobra string `json:"maniobra"`
	// Punto es donde empieza el paso, [lat, lng].
	Punto [2]float64 `json:"punto"`
}

// Ruta es la respuesta de GET /geo/ruta.
type Ruta struct {
	Fuente     string `json:"fuente"`
	Modo       string `json:"modo"`
	DistanciaM int    `json:"distancia_m"`
	DuracionS  int    `json:"duracion_s"`
	// Geometria es la línea a dibujar, cada punto [lat, lng]; estimada = los dos extremos.
	Geometria [][2]float64 `json:"geometria"`
	Pasos     []Paso       `json:"pasos"`
}

// Estimar es la ruta de respaldo: línea recta × planes.StreetFactor con la velocidad de la
// movilidad (planes.DefaultVelocidades), sin pasos y con la línea recta como geometría.
func Estimar(modo string, desde, hasta Punto) Ruta {
	kmh, ok := planes.DefaultVelocidades()[modo]
	if !ok {
		modo, kmh = planes.MobilityWalk, planes.DefaultVelocidades()[planes.MobilityWalk]
	}
	km := DistanciaKm(desde, hasta) * planes.StreetFactor
	return Ruta{
		Fuente: FuenteEstimada, Modo: modo,
		DistanciaM: int(math.Round(km * 1000)), DuracionS: int(math.Ceil(km / kmh * 3600)),
		Geometria: [][2]float64{desde.LatLng(), hasta.LatLng()}, Pasos: []Paso{},
	}
}

// maniobras traduce el `type` de un paso de ORS (0–13).
var maniobras = []string{
	"izquierda", "derecha", "izquierda_cerrada", "derecha_cerrada", "izquierda_ligera", "derecha_ligera",
	"recto", "entrar_glorieta", "salir_glorieta", "vuelta_en_u", "llegada", "salida", "mantener_izquierda", "mantener_derecha",
}

// Maniobra traduce el tipo de paso de ORS; uno desconocido es «recto».
func Maniobra(tipo int) string {
	if tipo < 0 || tipo >= len(maniobras) {
		return "recto"
	}
	return maniobras[tipo]
}
