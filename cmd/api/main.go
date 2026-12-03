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

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router.New(logger, healthHandler, bridgeHandler),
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
