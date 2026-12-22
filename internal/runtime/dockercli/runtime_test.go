package dockercli

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/ctxos/ctx-runner/internal/runner"
)

func TestRuntimeMountsTokenDirectoryAndCleansIt(t *testing.T) {
	root := t.TempDir()
	argsFile := filepath.Join(root, "docker-args.txt")
	dockerScript := filepath.Join(root, "docker-fake")
	script := `#!/bin/sh
printf '%s\n' "$@" >> "$DOCKER_ARGS_FILE"
case "$1" in
  run) echo fake-container-id ;;
  wait) echo 0 ;;
  rm) echo fake-container-id ;;
  *) exit 2 ;;
esac
`
	if err := os.WriteFile(dockerScript, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DOCKER_ARGS_FILE", argsFile)

	runtime := New(dockerScript, filepath.Join(root, "secrets"))
	handle, err := runtime.Run(context.Background(), runner.RunnerSpec{
		Repository: "acme/demo",
		JobID:      42,
		Name:       "fr-42-test",
		URL:        "https://github.com/acme/demo",
		Token:      "temporary-secret-token",
		Labels:     []string{"ctxrunner"},
		Image:      "ctxrunner:test",
		CPUs:       1,
		Memory:     "1g",
		PidsLimit:  128,
		Workdir:    "_work",
	})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if handle.ID() != "fake-container-id" {
		t.Fatalf("unexpected container ID %q", handle.ID())
	}

	args, err := os.ReadFile(argsFile)
	if err != nil {
		t.Fatal(err)
	}
	argText := string(args)
	if !strings.Contains(argText, "10001:10001") || !strings.Contains(argText, "--cap-drop\nALL") {
		t.Fatalf("runner security options missing from docker args: %s", argText)
	}
	if strings.Contains(argText, "temporary-secret-token") {
		t.Fatal("registration token leaked into Docker arguments")
	}

	var secretDir string
	lines := strings.Split(argText, "\n")
	for _, line := range lines {
		if strings.Contains(line, "type=bind,source=") {
			secretDir = strings.TrimSuffix(strings.SplitN(line, "source=", 2)[1], ",target=/run/secrets")
		}
	}
	if secretDir == "" {
		t.Fatalf("secret directory mount not found in docker args: %s", argText)
	}
	if _, err := os.Stat(filepath.Join(secretDir, "runner_token")); err != nil {
		t.Fatalf("expected temporary token file before container bootstrap: %v", err)
	}

	code, err := handle.Wait(context.Background())
	if err != nil || code != 0 {
		t.Fatalf("Wait() = (%d, %v), want (0, nil)", code, err)
	}
	if err := handle.Remove(context.Background()); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}
	if _, err := os.Stat(secretDir); !os.IsNotExist(err) {
		t.Fatalf("expected secret directory removed, stat error = %v", err)
	}
}

func TestValidateSpecRejectsInvalidResourceLimits(t *testing.T) {
	err := validateSpec(runner.RunnerSpec{
		Name: "runner", URL: "https://github.com/acme/demo", Token: "token",
		Labels: []string{"ctxrunner"}, Image: "runner:test", CPUs: 0,
		Memory: "1g", PidsLimit: 128, JobID: 1, Repository: "acme/demo",
	})
	if err == nil {
		t.Fatal("expected invalid CPU limit to be rejected")
	}
}
