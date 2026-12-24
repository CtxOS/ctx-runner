package config

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port                 string
	WebhookSecret        string
	GitHubToken          string
	GitHubAPIURL         string
	RunnerImage          string
	RunnerLabel          string
	AllowedRunnerLabels  map[string]struct{}
	AllowedRepositories  map[string]struct{}
	SecretDir            string
	DockerBinary         string
	RunnerCPUs           float64
	RunnerMemory         string
	RunnerPidsLimit      int
	MaxConcurrentRunners int
	RunnerWorkdir        string
	LogLevel             slog.Level
}

func Load() (Config, error) {
	cfg := Config{
		Port:          env("PORT", "8080"),
		WebhookSecret: strings.TrimSpace(os.Getenv("WEBHOOK_SECRET")),
		GitHubToken:   strings.TrimSpace(os.Getenv("GITHUB_TOKEN")),
		GitHubAPIURL:  env("GITHUB_API_URL", "https://api.github.com"),
		RunnerImage:   strings.TrimSpace(os.Getenv("RUNNER_IMAGE")),
		RunnerLabel:   env("RUNNER_LABEL", "ctxrunner"),
		SecretDir:     env("SECRET_DIR", "/var/lib/ctxrunner/secrets"),
		DockerBinary:  env("DOCKER_BINARY", "docker"),
		RunnerMemory:  env("RUNNER_MEMORY", "4g"),
		RunnerWorkdir: env("RUNNER_WORKDIR", "_work"),
	}
	if cfg.WebhookSecret == "" || cfg.GitHubToken == "" || cfg.RunnerImage == "" {
		return Config{}, errors.New("WEBHOOK_SECRET, GITHUB_TOKEN, and RUNNER_IMAGE are required")
	}
	if strings.Contains(cfg.RunnerImage, " ") || strings.Contains(cfg.RunnerImage, "\n") {
		return Config{}, errors.New("RUNNER_IMAGE must be a single image reference")
	}
	portNumber, portErr := strconv.Atoi(cfg.Port)
	if portErr != nil || portNumber < 1 || portNumber > 65535 {
		return Config{}, errors.New("PORT must be a TCP port number between 1 and 65535")
	}

	var err error
	cfg.RunnerCPUs, err = strconv.ParseFloat(env("RUNNER_CPUS", "2"), 64)
	if err != nil || cfg.RunnerCPUs <= 0 {
		return Config{}, errors.New("RUNNER_CPUS must be a positive number")
	}
	cfg.RunnerPidsLimit, err = strconv.Atoi(env("RUNNER_PIDS_LIMIT", "512"))
	if err != nil || cfg.RunnerPidsLimit < 32 {
		return Config{}, errors.New("RUNNER_PIDS_LIMIT must be at least 32")
	}
	cfg.MaxConcurrentRunners, err = strconv.Atoi(env("MAX_CONCURRENT_RUNNERS", "4"))
	if err != nil || cfg.MaxConcurrentRunners < 1 || cfg.MaxConcurrentRunners > 256 {
		return Config{}, errors.New("MAX_CONCURRENT_RUNNERS must be between 1 and 256")
	}

	cfg.AllowedRepositories = parseSet(os.Getenv("ALLOWED_REPOSITORIES"))
	if len(cfg.AllowedRepositories) == 0 {
		return Config{}, errors.New("ALLOWED_REPOSITORIES must contain at least one owner/repository")
	}
	for repo := range cfg.AllowedRepositories {
		parts := strings.Split(repo, "/")
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return Config{}, fmt.Errorf("invalid repository allowlist entry %q; expected owner/repository", repo)
		}
	}
	cfg.AllowedRunnerLabels = parseSet(env("ALLOWED_RUNNER_LABELS", "ctxrunner,node,python,go"))
	if _, ok := cfg.AllowedRunnerLabels[cfg.RunnerLabel]; !ok {
		return Config{}, fmt.Errorf("RUNNER_LABEL %q must be included in ALLOWED_RUNNER_LABELS", cfg.RunnerLabel)
	}

	switch strings.ToLower(env("LOG_LEVEL", "info")) {
	case "debug":
		cfg.LogLevel = slog.LevelDebug
	case "info":
		cfg.LogLevel = slog.LevelInfo
	case "warn", "warning":
		cfg.LogLevel = slog.LevelWarn
	case "error":
		cfg.LogLevel = slog.LevelError
	default:
		return Config{}, errors.New("LOG_LEVEL must be debug, info, warn, or error")
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func parseSet(raw string) map[string]struct{} {
	out := make(map[string]struct{})
	for _, item := range strings.Split(raw, ",") {
		item = strings.ToLower(strings.TrimSpace(item))
		if item != "" {
			out[item] = struct{}{}
		}
	}
	return out
}
