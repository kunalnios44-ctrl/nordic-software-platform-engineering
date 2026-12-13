package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/api"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/audit"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/auth"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/config"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/internal/policy"
	"github.com/kunalnios44-ctrl/nordic-software-platform-engineering/pkg/logging"
)

const (
	serviceName = "platform-api"
	adminRole   = "platform-admin"
)

func main() {
	cfg, err := config.Load(serviceName)
	if err != nil {
		log.Fatalf("load configuration: %v", err)
	}

	logger := logging.New(cfg.ServiceName, cfg.LogLevel, os.Stdout)
	slogLogger := logger

	auditLogger := audit.NewLogger(slogLogger)
	// No policy rules are configured yet. The evaluator therefore denies
	// every policy request until real rules are supplied by a future loader.
	evaluator := policy.NewEvaluator(nil, auditLogger)
	handler := api.NewHandler(evaluator)

	authenticator := auth.NewTokenAuthenticator(
		cfg.AuthToken,
		auth.Principal{
			ID:    serviceName,
			Roles: []string{adminRole},
		},
	)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.Health)
	mux.Handle(
		"POST /v1/policies/evaluate",
		api.AuthAndRoleMiddleware(authenticator, adminRole)(
			http.HandlerFunc(handler.EvaluatePolicy),
		),
	)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           api.RequestIDMiddleware(mux),
		ReadHeaderTimeout: cfg.ReadTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serverErrors := make(chan error, 1)
	go func() {
		logger.Info("starting HTTP server", "address", cfg.HTTPAddr, "environment", cfg.Environment)
		serverErrors <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("HTTP server failed: %v", err)
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		if closeErr := server.Close(); closeErr != nil {
			logger.Error("force close failed", "error", closeErr)
		}
	}
}
