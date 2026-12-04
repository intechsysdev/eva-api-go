package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/intechsysdev/eva-api-go/internal/client/source"
	"github.com/intechsysdev/eva-api-go/internal/client/target"
	"github.com/intechsysdev/eva-api-go/internal/config"
	"github.com/intechsysdev/eva-api-go/internal/handler"
	"github.com/intechsysdev/eva-api-go/internal/router"
	"github.com/intechsysdev/eva-api-go/internal/service"
)

func main() {
	cfg := config.Load()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: cfg.LogLevel,
	}))
	slog.SetDefault(logger)

	// External API clients
	sourceClient := source.NewClient(cfg.SourceAPI)
	targetClient := target.NewClient(cfg.TargetAPI)

	// Services & handlers
	syncService := service.NewSyncService(sourceClient, targetClient, logger)
	healthHandler := handler.NewHealthHandler()
	bridgeHandler := handler.NewBridgeHandler(syncService)

	// Puente del callback de WhatsApp hacia el API de EVA (NewVersion).
	callbackForwarder := service.NewCallbackForwarder(cfg.Callback, logger)
	callbackHandler := handler.NewCallbackHandler(callbackForwarder, cfg.Callback, logger)
	if cfg.Callback.DefaultURL == "" && len(cfg.Callback.Routes) == 0 {
		logger.Warn("callback_sin_configurar", slog.String("detalle", "defina CALLBACK_TARGET_URL o CALLBACK_ROUTES"))
	} else {
		logger.Info("callback_configurado",
			slog.String("destino_por_defecto", cfg.Callback.DefaultURL),
			slog.Any("rutas_por_pais", cfg.Callback.Routes),
			slog.String("path", cfg.Callback.Path),
			slog.Bool("con_token", cfg.Callback.Token != ""))
	}

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(logger, healthHandler, bridgeHandler, callbackHandler),
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server_starting", slog.String("port", cfg.Port), slog.String("env", cfg.AppEnv))
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server_error", slog.Any("error", err))
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("server_shutting_down")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("server_forced_shutdown", slog.Any("error", err))
	}
	logger.Info("server_stopped")
}
