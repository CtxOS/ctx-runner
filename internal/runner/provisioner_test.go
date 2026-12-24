package runner

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/ctxos/ctx-runner/internal/domain"
)

type fakeTokenProvider struct{ calls int }

func (f *fakeTokenProvider) CreateRegistrationToken(_ context.Context, _ string) (string, error) {
	f.calls++
	return "one-time-token", nil
}

type fakeHandle struct{ removed chan struct{} }

func (h *fakeHandle) ID() string { return "fake-container" }
func (h *fakeHandle) Wait(ctx context.Context) (int, error) {
	select {
	case <-time.After(5 * time.Millisecond):
		return 0, nil
	case <-ctx.Done():
		return -1, ctx.Err()
	}
}
func (h *fakeHandle) Remove(context.Context) error { close(h.removed); return nil }

type fakeRuntime struct {
	specs  []RunnerSpec
	handle *fakeHandle
}

func (f *fakeRuntime) Run(_ context.Context, spec RunnerSpec) (Handle, error) {
	f.specs = append(f.specs, spec)
	return f.handle, nil
}

func TestEnqueueValidatesRepositoryAndRequiredLabel(t *testing.T) {
	cfg := ProvisionerConfig{
		Image: "runner:test", RequiredLabel: "ctxrunner",
		AllowedLabels: map[string]struct{}{"ctxrunner": {}, "node": {}},
		AllowedRepos:  map[string]struct{}{"acme/demo": {}},
		CPUs:          1, Memory: "1g", PidsLimit: 128, MaxConcurrent: 1, RunnerWorkdir: "_work",
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
	p := NewProvisioner(&fakeTokenProvider{}, &fakeRuntime{handle: &fakeHandle{removed: make(chan struct{})}}, cfg)
	badRepo := domain.WorkflowJobEvent{Action: "queued", WorkflowJob: domain.WorkflowJob{ID: 1, Labels: []string{"ctxrunner"}}, Repository: domain.Repository{FullName: "attacker/repo"}}
	if err := p.Enqueue(context.Background(), badRepo); err == nil {
		t.Fatal("expected repository allowlist rejection")
	}
	missingLabel := domain.WorkflowJobEvent{Action: "queued", WorkflowJob: domain.WorkflowJob{ID: 2, Labels: []string{"self-hosted"}}, Repository: domain.Repository{FullName: "acme/demo"}}
	if err := p.Enqueue(context.Background(), missingLabel); err == nil {
		t.Fatal("expected required label rejection")
	}
}

func TestCustomLabelsRejectUnknownLabel(t *testing.T) {
	p := NewProvisioner(nil, nil, ProvisionerConfig{RequiredLabel: "ctxrunner", AllowedLabels: map[string]struct{}{"ctxrunner": {}}})
	_, err := p.customLabels([]string{"self-hosted", "linux", "ctxrunner", "unknown"})
	if err == nil || errors.Is(err, nil) {
		t.Fatal("expected unknown label rejection")
	}
}
