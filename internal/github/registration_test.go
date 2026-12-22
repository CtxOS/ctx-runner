package github

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCreateRegistrationToken(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/repos/acme/demo/actions/runners/registration-token" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer api-token" {
			t.Fatal("missing authorization")
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"token":"runner-token"}`))
	}))
	defer server.Close()

	client := NewRegistrationClient(server.URL, "api-token", server.Client())
	token, err := client.CreateRegistrationToken(context.Background(), "acme/demo")
	if err != nil || token != "runner-token" {
		t.Fatalf("token=%q err=%v", token, err)
	}
}

func TestCreateRegistrationTokenRejectsMalformedRepository(t *testing.T) {
	client := NewRegistrationClient("https://api.github.com", "token", nil)
	_, err := client.CreateRegistrationToken(context.Background(), "acme/demo/extra")
	if err == nil || !strings.Contains(err.Error(), "owner/repository") {
		t.Fatalf("expected repository validation error, got %v", err)
	}
}
