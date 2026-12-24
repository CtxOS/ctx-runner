package config

import (
	"os"
	"testing"
)

func TestLoadRequiresSecretsAndAllowlist(t *testing.T) {
	keys := []string{"WEBHOOK_SECRET", "GITHUB_TOKEN", "RUNNER_IMAGE", "ALLOWED_REPOSITORIES"}
	for _, key := range keys {
		_ = os.Unsetenv(key)
	}
	if _, err := Load(); err == nil {
		t.Fatal("expected missing configuration error")
	}
}

func TestParseSet(t *testing.T) {
	got := parseSet(" Acme/Demo,ctxrunner ,, NODE ")
	if _, ok := got["acme/demo"]; !ok {
		t.Fatal("expected normalized repository")
	}
	if _, ok := got["node"]; !ok {
		t.Fatal("expected normalized label")
	}
}
