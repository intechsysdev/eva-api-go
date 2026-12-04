package handler

import (
	"bytes"
	"crypto/subtle"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"github.com/intechsysdev/eva-api-go/internal/config"
	"github.com/intechsysdev/eva-api-go/internal/service"
)

// CallbackHandler recibe el callback de WhatsApp que envia Gupshup y lo pasa
// al API de EVA (NewVersion) con el mismo payload.
type CallbackHandler struct {
	forwarder *service.CallbackForwarder
	cfg       config.CallbackConfig
	logger    *slog.Logger
}

// NewCallbackHandler crea el handler del callback.
func NewCallbackHandler(forwarder *service.CallbackForwarder, cfg config.CallbackConfig, logger *slog.Logger) *CallbackHandler {
	return &CallbackHandler{forwarder: forwarder, cfg: cfg, logger: logger}
}

// Verify responde 200 a la verificacion de la URL que hace Gupshup al registrarla.
func (h *CallbackHandler) Verify(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Callback reenvia el payload al API de EVA y devuelve a Gupshup su misma respuesta.
func (h *CallbackHandler) Callback(w http.ResponseWriter, r *http.Request) {
	if h.cfg.Token != "" {
		recibido := r.URL.Query().Get("token")
		if subtle.ConstantTimeCompare([]byte(recibido), []byte(h.cfg.Token)) != 1 {
			h.logger.Warn("callback_token_invalido", slog.String("remote", r.RemoteAddr))
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "token invalido"})
			return
		}
	}

	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, h.cfg.MaxBodyBytes))
	if err != nil {
		h.logger.Warn("callback_payload_invalido", slog.Any("error", err))
		writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "payload demasiado grande o ilegible"})
		return
	}

	// Gupshup puede probar la URL con un POST vacio: se acepta sin reenviar, porque
	// el API de EVA responde 400 a un cuerpo vacio y Gupshup rechazaria la URL.
	if len(bytes.TrimSpace(body)) == 0 {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	inicio := time.Now()
	res, err := h.forwarder.Forward(r.Context(), body, r.Header.Get("Content-Type"))
	if err != nil {
		if errors.Is(err, service.ErrSinDestino) {
			// Igual que Seguridad.API: 200 para que Gupshup no reintente sin fin un
			// callback que no tiene a donde ir.
			h.logger.Warn("callback_sin_destino",
				slog.Any("error", err),
				slog.String("payload", recortar(body, 2000)),
				slog.String("request_id", middleware.GetReqID(r.Context())))
			writeJSON(w, http.StatusOK, map[string]string{"error": err.Error()})
			return
		}
		// El API de EVA no respondio: 502 para que Gupshup reintente.
		h.logger.Error("callback_reenvio_fallido",
			slog.Any("error", err),
			slog.Duration("duration", time.Since(inicio)),
			slog.String("request_id", middleware.GetReqID(r.Context())))
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "no se pudo entregar el callback al API de EVA"})
		return
	}

	nivel := slog.LevelInfo
	if res.StatusCode >= http.StatusBadRequest {
		nivel = slog.LevelWarn
	}
	atributos := []any{
		slog.String("destino", res.Destino),
		slog.String("country_code", res.CountryCode),
		slog.Int("status", res.StatusCode),
		slog.Duration("duration", time.Since(inicio)),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	}
	if nivel == slog.LevelWarn {
		atributos = append(atributos,
			slog.String("respuesta", recortar(res.Body, 1000)),
			slog.String("payload", recortar(body, 2000)))
	}
	h.logger.Log(r.Context(), nivel, "callback_reenviado", atributos...)

	if res.ContentType != "" {
		w.Header().Set("Content-Type", res.ContentType)
	}
	w.WriteHeader(res.StatusCode)
	_, _ = w.Write(res.Body)
}

func recortar(b []byte, maximo int) string {
	if len(b) <= maximo {
		return string(b)
	}
	return string(b[:maximo]) + "..."
}
