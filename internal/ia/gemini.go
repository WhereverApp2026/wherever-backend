package ia

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// GeminiURLBase es la API REST pública de Gemini. Las pruebas la cambian por un servidor local.
const GeminiURLBase = "https://generativelanguage.googleapis.com/v1beta"

const (
	geminiMaxTokens   = 1024
	geminiTemperatura = 0.2
	// geminiTemperaturaFija es la de una petición Determinista (nv-106).
	geminiTemperaturaFija = 0.0
	geminiMaxRespuesta    = 1 << 20
	geminiTimeoutDefault  = 25 * time.Second
)

// GeminiConfig configura el adaptador. La llave sale de GEMINI_API_KEY (SSM en AWS).
type GeminiConfig struct {
	APIKey   string
	ModeloID string
	Timeout  time.Duration
	// URLBase vacía usa GeminiURLBase.
	URLBase string
	// Cliente vacío usa uno propio; el plazo lo pone el contexto.
	Cliente *http.Client
}

// Gemini habla con generateContent y pide salida JSON con esquema.
type Gemini struct {
	endpoint string
	apiKey   string
	modelo   string
	timeout  time.Duration
	cliente  *http.Client
}

// NewGemini valida la configuración y arma el adaptador.
func NewGemini(cfg GeminiConfig) (*Gemini, error) {
	if cfg.APIKey == "" || cfg.ModeloID == "" {
		return nil, errors.New("ia: Gemini necesita llave y modelo")
	}
	base := cfg.URLBase
	if base == "" {
		base = GeminiURLBase
	}
	if cfg.Timeout <= 0 {
		cfg.Timeout = geminiTimeoutDefault
	}
	cliente := cfg.Cliente
	if cliente == nil {
		cliente = &http.Client{}
	}
	return &Gemini{
		endpoint: strings.TrimRight(base, "/") + "/models/" + url.PathEscape(cfg.ModeloID) + ":generateContent",
		apiKey:   cfg.APIKey,
		modelo:   cfg.ModeloID,
		timeout:  cfg.Timeout,
		cliente:  cliente,
	}, nil
}

// Nombre identifica proveedor y modelo.
func (g *Gemini) Nombre() string { return "gemini/" + g.modelo }

type geminiParte struct {
	Text    string `json:"text,omitempty"`
	Thought bool   `json:"thought,omitempty"`
}

type geminiContenido struct {
	Role  string        `json:"role,omitempty"`
	Parts []geminiParte `json:"parts"`
}

type geminiPeticion struct {
	SystemInstruction geminiContenido   `json:"systemInstruction"`
	Contents          []geminiContenido `json:"contents"`
	GenerationConfig  map[string]any    `json:"generationConfig"`
}

type geminiRespuesta struct {
	Candidates []struct {
		Content      geminiContenido `json:"content"`
		FinishReason string          `json:"finishReason"`
	} `json:"candidates"`
	PromptFeedback struct {
		BlockReason string `json:"blockReason"`
	} `json:"promptFeedback"`
	UsageMetadata struct {
		PromptTokenCount     int `json:"promptTokenCount"`
		CandidatesTokenCount int `json:"candidatesTokenCount"`
		ThoughtsTokenCount   int `json:"thoughtsTokenCount"`
	} `json:"usageMetadata"`
}

type geminiError struct {
	Error struct {
		Status  string `json:"status"`
		Details []struct {
			Type       string `json:"@type"`
			RetryDelay string `json:"retryDelay"`
		} `json:"details"`
	} `json:"error"`
}

// Generar hace una llamada. El texto del usuario va anonimizado y en su propia parte del
// turno de usuario; las instrucciones van solo en systemInstruction.
func (g *Gemini) Generar(ctx context.Context, pet Peticion) (Respuesta, error) {
	cuerpo, err := json.Marshal(g.armar(pet))
	if err != nil {
		return Respuesta{}, fmt.Errorf("%w: esquema no serializable", ErrProveedor)
	}
	datos, duracion, err := postGemini(ctx, g.cliente, g.endpoint, g.apiKey, cuerpo, g.timeout)
	if err != nil {
		return Respuesta{Duracion: duracion}, err
	}
	r, err := leerRespuesta(datos)
	r.Duracion = duracion
	return r, err
}

// postGemini manda un cuerpo JSON a la API de Gemini y devuelve el cuerpo de un 200. La llave
// va en un encabezado, nunca en la URL, para que no aparezca en errores ni logs.
func postGemini(ctx context.Context, cliente *http.Client, endpoint, apiKey string, cuerpo []byte, plazo time.Duration) ([]byte, time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, plazo)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(cuerpo))
	if err != nil {
		return nil, 0, fmt.Errorf("%w: petición inválida", ErrProveedor)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", apiKey)

	inicio := time.Now()
	resp, err := cliente.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, time.Since(inicio), ErrTiempo
		}
		return nil, time.Since(inicio), fmt.Errorf("%w: sin conexión", ErrProveedor)
	}
	defer func() { _ = resp.Body.Close() }()
	datos, err := io.ReadAll(io.LimitReader(resp.Body, geminiMaxRespuesta))
	duracion := time.Since(inicio)
	if err != nil {
		if ctx.Err() != nil {
			return nil, duracion, ErrTiempo
		}
		return nil, duracion, fmt.Errorf("%w: respuesta cortada", ErrProveedor)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, duracion, errorDeEstado(resp, datos)
	}
	return datos, duracion, nil
}

// sinDatos va como única parte cuando no hay contexto ni texto del usuario: Gemini rechaza con
// 400 un turno sin partes o con una parte sin `text` (nv-100).
const sinDatos = "Sin datos adicionales."

// armar arma el cuerpo. Una parte vacía viaja como `{}` (por el omitempty) y Gemini la rechaza
// con 400, así que el contexto y el texto del usuario solo entran si traen algo.
func (g *Gemini) armar(pet Peticion) geminiPeticion {
	partes := make([]geminiParte, 0, 2)
	if strings.TrimSpace(pet.Contexto) != "" {
		partes = append(partes, geminiParte{Text: pet.Contexto})
	}
	if texto := Anonimizar(pet.TextoUsuario); strings.TrimSpace(texto) != "" {
		partes = append(partes, geminiParte{Text: texto})
	}
	if len(partes) == 0 {
		partes = append(partes, geminiParte{Text: sinDatos})
	}
	maxTokens := pet.MaxTokens
	if maxTokens <= 0 {
		maxTokens = geminiMaxTokens
	}
	temperatura := geminiTemperatura
	if pet.Determinista {
		temperatura = geminiTemperaturaFija
	}
	return geminiPeticion{
		SystemInstruction: geminiContenido{Parts: []geminiParte{{Text: pet.Instrucciones}}},
		Contents:          []geminiContenido{{Role: "user", Parts: partes}},
		GenerationConfig: map[string]any{
			"responseMimeType":   "application/json",
			"responseJsonSchema": pet.Esquema,
			"maxOutputTokens":    maxTokens,
			"temperature":        temperatura,
		},
	}
}

func leerRespuesta(datos []byte) (Respuesta, error) {
	var gr geminiRespuesta
	if err := json.Unmarshal(datos, &gr); err != nil {
		return Respuesta{}, fmt.Errorf("%w: sobre ilegible", ErrRespuestaInvalida)
	}
	r := Respuesta{
		TokensEntrada: gr.UsageMetadata.PromptTokenCount,
		TokensSalida:  gr.UsageMetadata.CandidatesTokenCount + gr.UsageMetadata.ThoughtsTokenCount,
	}
	if gr.PromptFeedback.BlockReason != "" {
		return r, fmt.Errorf("%w: %s", ErrBloqueada, gr.PromptFeedback.BlockReason)
	}
	if len(gr.Candidates) == 0 {
		return r, fmt.Errorf("%w: sin candidatos", ErrRespuestaInvalida)
	}
	c := gr.Candidates[0]
	switch c.FinishReason {
	case "STOP", "":
	case "MAX_TOKENS":
		return r, fmt.Errorf("%w: salida truncada", ErrRespuestaInvalida)
	default:
		return r, fmt.Errorf("%w: %s", ErrBloqueada, c.FinishReason)
	}
	var texto strings.Builder
	for _, p := range c.Content.Parts {
		if !p.Thought {
			texto.WriteString(p.Text)
		}
	}
	salida := bytes.TrimSpace([]byte(texto.String()))
	if !json.Valid(salida) {
		return r, fmt.Errorf("%w: no es JSON", ErrRespuestaInvalida)
	}
	r.JSON = salida
	return r, nil
}

// errorDeEstado traduce el código HTTP. Solo se conserva el estado del proveedor, no el cuerpo.
func errorDeEstado(resp *http.Response, datos []byte) error {
	var ge geminiError
	_ = json.Unmarshal(datos, &ge)
	switch resp.StatusCode {
	case http.StatusTooManyRequests:
		return &LimiteError{Espera: espera(resp.Header.Get("Retry-After"), ge)}
	case http.StatusRequestTimeout, http.StatusGatewayTimeout:
		return ErrTiempo
	case http.StatusBadGateway, http.StatusServiceUnavailable:
		return fmt.Errorf("%w: %w: HTTP %d %s", ErrProveedor, ErrSaturado, resp.StatusCode, ge.Error.Status)
	default:
		return fmt.Errorf("%w: HTTP %d %s", ErrProveedor, resp.StatusCode, ge.Error.Status)
	}
}

func espera(cabecera string, ge geminiError) time.Duration {
	if s, err := strconv.Atoi(strings.TrimSpace(cabecera)); err == nil && s > 0 {
		return time.Duration(s) * time.Second
	}
	for _, d := range ge.Error.Details {
		if d.RetryDelay == "" {
			continue
		}
		if dur, err := time.ParseDuration(d.RetryDelay); err == nil && dur > 0 {
			return dur
		}
	}
	return 0
}
