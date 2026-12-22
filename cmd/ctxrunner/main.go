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

	"github.com/ctxos/ctx-runner/internal/config"
	gh "github.com/ctxos/ctx-runner/internal/github"
	"github.com/ctxos/ctx-runner/internal/runner"
	"github.com/ctxos/ctx-runner/internal/runtime/dockercli"
	"github.com/ctxos/ctx-runner/internal/webhook"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("configuration error", "error", err)
		os.Exit(2)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
	secretDir := cfg.SecretDir
	if err := os.MkdirAll(secretDir, 0o700); err != nil {
		logger.Error("cannot create secret directory", "error", err)
		os.Exit(2)
	}
	if err := os.Chmod(secretDir, 0o700); err != nil {
		logger.Error("cannot secure secret directory", "error", err)
		os.Exit(2)
	}

	tokenProvider := gh.NewRegistrationClient(cfg.GitHubAPIURL, cfg.GitHubToken, nil)
	runtime := dockercli.New(cfg.DockerBinary, cfg.SecretDir)
	provisioner := runner.NewProvisioner(tokenProvider, runtime, runner.ProvisionerConfig{
		Image:         cfg.RunnerImage,
		RequiredLabel: cfg.RunnerLabel,
		AllowedLabels: cfg.AllowedRunnerLabels,
		AllowedRepos:  cfg.AllowedRepositories,
		CPUs:          cfg.RunnerCPUs,
		Memory:        cfg.RunnerMemory,
		PidsLimit:     cfg.RunnerPidsLimit,
		MaxConcurrent: cfg.MaxConcurrentRunners,
		RunnerWorkdir: cfg.RunnerWorkdir,
		Logger:        logger,
	})

	deduper := webhook.NewMemoryDeliveryStore(24 * time.Hour)
	handler := webhook.NewHandler(cfg.WebhookSecret, deduper, provisioner, logger)
	mux := http.NewServeMux()
	mux.Handle("POST /webhooks/github", handler)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok\n"))
	})

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           securityHeaders(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("server shutdown failed", "error", err)
		}
	}()

	logger.Info("CtxRunner manager starting", "port", cfg.Port, "runner_image", cfg.RunnerImage)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("HTTP server failed", "error", err)
		os.Exit(1)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
