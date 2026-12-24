package dockercli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/ctxos/ctx-runner/internal/runner"
)

type Runtime struct {
	binary    string
	secretDir string
}

func New(binary, secretDir string) *Runtime {
	if binary == "" {
		binary = "docker"
	}
	return &Runtime{binary: binary, secretDir: secretDir}
}

func (r *Runtime) Run(ctx context.Context, spec runner.RunnerSpec) (runner.Handle, error) {
	if err := validateSpec(spec); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(r.secretDir, 0o700); err != nil {
		return nil, fmt.Errorf("create secret directory: %w", err)
	}
	secretDir, err := os.MkdirTemp(r.secretDir, "runner-secret-*")
	if err != nil {
		return nil, fmt.Errorf("create runner secret directory: %w", err)
	}
	if err := os.Chmod(secretDir, 0o700); err != nil {
		_ = os.RemoveAll(secretDir)
		return nil, fmt.Errorf("secure runner secret directory: %w", err)
	}
	secretPath := filepath.Join(secretDir, "runner_token")
	secret, err := os.OpenFile(secretPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		_ = os.RemoveAll(secretDir)
		return nil, fmt.Errorf("create token file: %w", err)
	}
	if _, err := secret.WriteString(spec.Token); err != nil {
		_ = secret.Close()
		_ = os.RemoveAll(secretDir)
		return nil, fmt.Errorf("write token file: %w", err)
	}
	if err := secret.Close(); err != nil {
		_ = os.RemoveAll(secretDir)
		return nil, fmt.Errorf("close token file: %w", err)
	}

	args := []string{
		"run", "--detach", "--name", spec.Name,
		"--label", "io.ctxrunner.managed=true",
		"--label", "io.ctxrunner.repository=" + spec.Repository,
		"--label", fmt.Sprintf("io.ctxrunner.job-id=%d", spec.JobID),
		"--restart=no", "--init",
		"--cpus", fmt.Sprintf("%.2f", spec.CPUs),
		"--memory", spec.Memory,
		"--memory-swap", spec.Memory,
		"--pids-limit", fmt.Sprintf("%d", spec.PidsLimit),
		"--user", "10001:10001",
		"--cap-drop", "ALL",
		"--security-opt", "no-new-privileges:true",
		"--tmpfs", "/tmp:rw,nosuid,size=1g",
		"--mount", "type=bind,source=" + filepath.Clean(secretDir) + ",target=/run/secrets",
		"--env", "RUNNER_URL=" + spec.URL,
		"--env", "RUNNER_NAME=" + spec.Name,
		"--env", "RUNNER_LABELS=" + strings.Join(spec.Labels, ","),
		"--env", "RUNNER_TOKEN_FILE=/run/secrets/runner_token",
		"--env", "RUNNER_WORKDIR=" + spec.Workdir,
		spec.Image,
	}
	cmd := exec.CommandContext(ctx, r.binary, args...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		_ = os.RemoveAll(secretDir)
		return nil, fmt.Errorf("docker run failed: %w: %s", err, strings.TrimSpace(string(output)))
	}
	id := strings.TrimSpace(string(output))
	if id == "" {
		_ = os.RemoveAll(secretDir)
		return nil, errors.New("docker run returned an empty container ID")
	}
	return &handle{binary: r.binary, id: id, secretDir: secretDir}, nil
}

type handle struct {
	binary    string
	id        string
	secretDir string
}

func (h *handle) ID() string { return h.id }

func (h *handle) Wait(ctx context.Context) (int, error) {
	cmd := exec.CommandContext(ctx, h.binary, "wait", h.id)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return -1, fmt.Errorf("docker wait: %w: %s", err, strings.TrimSpace(string(output)))
	}
	var code int
	if _, err := fmt.Sscanf(strings.TrimSpace(string(output)), "%d", &code); err != nil {
		return -1, fmt.Errorf("parse docker wait exit code %q: %w", strings.TrimSpace(string(output)), err)
	}
	return code, nil
}

func (h *handle) Remove(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, h.binary, "rm", "--force", h.id)
	output, err := cmd.CombinedOutput()
	fileErr := os.RemoveAll(h.secretDir)
	if err != nil {
		return errors.Join(fmt.Errorf("docker rm: %w: %s", err, strings.TrimSpace(string(output))), fileErr)
	}
	if fileErr != nil && !errors.Is(fileErr, os.ErrNotExist) {
		return fmt.Errorf("remove runner secret directory: %w", fileErr)
	}
	return nil
}

func validateSpec(spec runner.RunnerSpec) error {
	if spec.Name == "" || strings.ContainsAny(spec.Name, " /\\") {
		return errors.New("runner name is invalid")
	}
	if spec.URL == "" || spec.Token == "" || spec.Image == "" || len(spec.Labels) == 0 {
		return errors.New("runner URL, token, image, and labels are required")
	}
	if spec.CPUs <= 0 || spec.Memory == "" || spec.PidsLimit < 32 {
		return errors.New("runner resource limits are invalid")
	}
	if spec.JobID <= 0 || spec.Repository == "" {
		return errors.New("runner job ID and repository are required")
	}
	return nil
}
