package service

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/intechsysdev/eva-api-go/internal/config"
)

// ErrSinDestino indica que no hay URL configurada para el callback.
var ErrSinDestino = errors.New("no hay API de EVA configurada para este callback")

// CallbackResult es la respuesta del API de EVA, que se devuelve tal cual a Gupshup.
type CallbackResult struct {
	StatusCode  int
	Body        []byte
	ContentType string
	Destino     string
	CountryCode string
}

// CallbackForwarder reenvia el callback de WhatsApp (Gupshup) al API de EVA
// (NewVersion). Gupshup no acepta la IP de los servidores de EVA, asi que este
// servicio corre en otro servidor y hace de puente sin tocar el payload.
type CallbackForwarder struct {
	cfg    config.CallbackConfig
	client *http.Client
	logger *slog.Logger
}

// NewCallbackForwarder crea el puente con su propio cliente HTTP.
func NewCallbackForwarder(cfg config.CallbackConfig, logger *slog.Logger) *CallbackForwarder {
	return &CallbackForwarder{
		cfg:    cfg,
		client: &http.Client{Timeout: cfg.Timeout},
		logger: logger,
	}
}

// Forward envia el cuerpo recibido, byte por byte, al API de EVA que corresponde
// al indicativo del pais. No deserializa ni vuelve a serializar el payload.
func (f *CallbackForwarder) Forward(ctx context.Context, body []byte, contentType string) (*CallbackResult, error) {
	countryCode := CountryCode(body)
	base := f.cfg.DefaultURL
	if ruta, ok := f.cfg.Routes[countryCode]; ok {
		base = ruta
	}
	if base == "" {
		return nil, fmt.Errorf("%w (country_code=%q)", ErrSinDestino, countryCode)
	}

	destino := base + f.cfg.Path
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/json"
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, destino, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("armar la solicitud a %s: %w", destino, err)
	}
	req.Header.Set("Content-Type", contentType)
	req.Header.Set("Accept", "application/json")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llamar a %s: %w", destino, err)
	}
	defer resp.Body.Close()

	respuesta, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return &CallbackResult{
		StatusCode:  resp.StatusCode,
		Body:        respuesta,
		ContentType: resp.Header.Get("Content-Type"),
		Destino:     destino,
		CountryCode: countryCode,
	}, nil
}

// CountryCode lee el indicativo del pais del payload de Gupshup, en los mismos
// lugares que lo busca Seguridad.API: payload.sender.country_code,
// payload.payload.sender.country_code, payload.payload.country_code y
// payload.country_code. Acepta texto o numero. Vacio si no esta o el JSON no se lee.
func CountryCode(body []byte) string {
	var raiz map[string]any
	decoder := json.NewDecoder(bytes.NewReader(body))
	decoder.UseNumber()
	if err := decoder.Decode(&raiz); err != nil {
		return ""
	}

	payload := objeto(raiz, "payload")
	interno := objeto(payload, "payload")
	for _, valor := range []string{
		texto(objeto(payload, "sender"), "country_code"),
		texto(objeto(interno, "sender"), "country_code"),
		texto(interno, "country_code"),
		texto(payload, "country_code"),
	} {
		if valor != "" {
			return strings.TrimPrefix(valor, "+")
		}
	}
	return ""
}

func objeto(m map[string]any, clave string) map[string]any {
	if m == nil {
		return nil
	}
	if v, ok := m[clave].(map[string]any); ok {
		return v
	}
	return nil
}

func texto(m map[string]any, clave string) string {
	if m == nil {
		return ""
	}
	switch v := m[clave].(type) {
	case string:
		return strings.TrimSpace(v)
	case json.Number:
		return v.String()
	default:
		return ""
	}
}
