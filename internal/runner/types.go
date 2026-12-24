package runner

import (
	"context"
	"github.com/ctxos/ctx-runner/internal/domain"
)

type TokenProvider interface {
	CreateRegistrationToken(ctx context.Context, repository string) (string, error)
}

type Handle interface {
	ID() string
	Wait(ctx context.Context) (int, error)
	Remove(ctx context.Context) error
}

type ContainerRuntime interface {
	Run(ctx context.Context, spec RunnerSpec) (Handle, error)
}

type RunnerSpec struct {
	Repository string
	JobID      int64
	Name       string
	URL        string
	Token      string
	Labels     []string
	Image      string
	CPUs       float64
	Memory     string
	PidsLimit  int
	Workdir    string
}

type Enqueuer interface {
	Enqueue(ctx context.Context, event domain.WorkflowJobEvent) error
}
