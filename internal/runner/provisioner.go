package runner

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/ctxos/ctx-runner/internal/domain"
)

type ProvisionerConfig struct {
	Image         string
	RequiredLabel string
	AllowedLabels map[string]struct{}
	AllowedRepos  map[string]struct{}
	CPUs          float64
	Memory        string
	PidsLimit     int
	MaxConcurrent int
	RunnerWorkdir string
	Logger        *slog.Logger
}

type Provisioner struct {
	tokens  TokenProvider
	runtime ContainerRuntime
	cfg     ProvisionerConfig
	active  chan struct{}
	counter atomic.Uint64
}

func NewProvisioner(tokens TokenProvider, runtime ContainerRuntime, cfg ProvisionerConfig) *Provisioner {
	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}
	if cfg.MaxConcurrent < 1 {
		cfg.MaxConcurrent = 1
	}
	return &Provisioner{tokens: tokens, runtime: runtime, cfg: cfg, active: make(chan struct{}, cfg.MaxConcurrent)}
}

func (p *Provisioner) Enqueue(_ context.Context, event domain.WorkflowJobEvent) error {
	if event.Action != "queued" {
		return nil
	}
	if event.WorkflowJob.ID <= 0 {
		return errors.New("workflow_job.id must be positive")
	}
	repo := strings.ToLower(strings.TrimSpace(event.Repository.FullName))
	if _, ok := p.cfg.AllowedRepos[repo]; !ok {
		return fmt.Errorf("repository %q is not allowlisted", event.Repository.FullName)
	}

	customLabels, err := p.customLabels(event.WorkflowJob.Labels)
	if err != nil {
		return err
	}
	if !contains(customLabels, p.cfg.RequiredLabel) {
		return fmt.Errorf("job does not request required label %q", p.cfg.RequiredLabel)
	}

	select {
	case p.active <- struct{}{}:
		go func() {
			defer func() { <-p.active }()
			p.provision(context.Background(), repo, event.WorkflowJob.ID, customLabels)
		}()
		return nil
	default:
		return errors.New("runner capacity is full; retry webhook delivery")
	}
}

func (p *Provisioner) customLabels(labels []string) ([]string, error) {
	defaults := map[string]struct{}{"self-hosted": {}, "linux": {}, "windows": {}, "macos": {}, "x64": {}, "arm64": {}, "arm": {}}
	result := make([]string, 0, len(labels))
	seen := make(map[string]struct{})
	for _, raw := range labels {
		label := strings.ToLower(strings.TrimSpace(raw))
		if label == "" {
			continue
		}
		if _, isDefault := defaults[label]; isDefault {
			continue
		}
		if len(label) > 64 || !validLabel(label) {
			return nil, fmt.Errorf("invalid runner label %q", raw)
		}
		if _, allowed := p.cfg.AllowedLabels[label]; !allowed {
			return nil, fmt.Errorf("runner label %q is not allowed", label)
		}
		if _, exists := seen[label]; !exists {
			seen[label] = struct{}{}
			result = append(result, label)
		}
	}
	if len(result) == 0 {
		return nil, errors.New("job has no allowed custom runner labels")
	}
	sort.Strings(result)
	return result, nil
}

func (p *Provisioner) provision(ctx context.Context, repository string, jobID int64, labels []string) {
	logger := p.cfg.Logger.With("repository", repository, "job_id", jobID)
	registrationToken, err := p.tokens.CreateRegistrationToken(ctx, repository)
	if err != nil {
		logger.Error("could not create runner registration token", "error", err)
		return
	}
	sequence := p.counter.Add(1)
	name := fmt.Sprintf("fr-%d-%d-%d", jobID, time.Now().UTC().Unix(), sequence)
	repoURL := "https://github.com/" + url.PathEscape(strings.Split(repository, "/")[0]) + "/" + url.PathEscape(strings.Split(repository, "/")[1])
	handle, err := p.runtime.Run(ctx, RunnerSpec{
		Repository: repository,
		JobID:      jobID,
		Name:       name,
		URL:        repoURL,
		Token:      registrationToken,
		Labels:     labels,
		Image:      p.cfg.Image,
		CPUs:       p.cfg.CPUs,
		Memory:     p.cfg.Memory,
		PidsLimit:  p.cfg.PidsLimit,
		Workdir:    p.cfg.RunnerWorkdir,
	})
	if err != nil {
		logger.Error("could not start runner container", "error", err)
		return
	}
	logger.Info("runner container started", "container_id", handle.ID(), "runner_name", name)

	waitCtx, cancel := context.WithTimeout(context.Background(), 24*time.Hour)
	defer cancel()
	exitCode, waitErr := handle.Wait(waitCtx)
	if waitErr != nil {
		logger.Error("runner container wait failed", "container_id", handle.ID(), "error", waitErr)
	}
	if removeErr := handle.Remove(context.Background()); removeErr != nil {
		logger.Error("runner container cleanup failed", "container_id", handle.ID(), "error", removeErr)
	}
	if waitErr == nil {
		logger.Info("runner container completed", "container_id", handle.ID(), "exit_code", exitCode)
	}
}

func validLabel(value string) bool {
	for _, r := range value {
		if !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-' && r != '_' && r != '.' {
			return false
		}
	}
	return value != ""
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}
