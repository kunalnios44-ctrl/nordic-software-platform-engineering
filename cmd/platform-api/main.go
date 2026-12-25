package main

import (
	"context"
	"errors"
	"log"
	"net"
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
	auditLogger := audit.NewLogger(logger)
	// No policy rules are configured yet; the evaluator therefore denies
	// every policy request until a real loader is introduced.
	evaluator := policy.NewEvaluator(nil, auditLogger)

	readiness := api.NewReadiness()
	handler := api.NewHandler(evaluator, readiness)
	authenticator := auth.NewTokenAuthenticator(
		cfg.AuthToken,
		auth.Principal{ID: serviceName, Roles: []string{adminRole}},
	)
	router := api.NewRouter(handler, authenticator, adminRole)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           router,
		ReadHeaderTimeout: cfg.ReadTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		log.Fatalf("listen HTTP server: %v", err)
	}
	serverErrors := make(chan error, 1)
	readiness.SetReady()
	go func() {
		logger.Info("starting HTTP server", "address", cfg.HTTPAddr, "environment", cfg.Environment)
		serverErrors <- server.Serve(listener)
	}()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Error("HTTP server failed", "error", err)
		}
	case <-ctx.Done():
		logger.Info("shutdown signal received")
	}

	// Stop advertising this instance before draining in-flight requests.
	readiness.SetNotReady()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "error", err)
		if closeErr := server.Close(); closeErr != nil {
			logger.Error("force close failed", "error", closeErr)
		}
	}
}
