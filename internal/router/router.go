package router

import (
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/intechsysdev/eva-api-go/internal/handler"
	"github.com/intechsysdev/eva-api-go/internal/middleware"
)

// New builds and returns the HTTP router with middleware and route definitions.
func New(
	logger *slog.Logger,
	healthHandler *handler.HealthHandler,
	bridgeHandler *handler.BridgeHandler,
	callbackHandler *handler.CallbackHandler,
) http.Handler {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.Recoverer(logger))
	r.Use(middleware.RequestLogger(logger))

	r.Get("/health", healthHandler.Health)

	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/sync", bridgeHandler.Sync)
	})

	// Callback de WhatsApp (Gupshup) -> API de EVA (NewVersion). Misma ruta que en
	// NewVersion, para que en Gupshup solo cambie el servidor; chi distingue
	// mayusculas, por eso tambien se registra en minusculas.
	for _, ruta := range []string{"/api/WhatsApp/callback", "/api/whatsapp/callback"} {
		r.Get(ruta, callbackHandler.Verify)
		r.Post(ruta, callbackHandler.Callback)
	}

	return r
}
