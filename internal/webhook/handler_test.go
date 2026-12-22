package webhook

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/ctxos/ctx-runner/internal/domain"
)

type fakeEnqueuer struct {
	calls int
	err   error
}

func (f *fakeEnqueuer) Enqueue(_ context.Context, _ domain.WorkflowJobEvent) error {
	f.calls++
	return f.err
}

func signedRequest(body []byte, secret string) *http.Request {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(body)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewReader(body))
	req.Header.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	req.Header.Set("X-GitHub-Event", "workflow_job")
	req.Header.Set("X-GitHub-Delivery", "delivery-1")
	return req
}

func TestHandlerAcceptsQueuedJobAndDeduplicates(t *testing.T) {
	body := []byte(`{"action":"queued","workflow_job":{"id":123,"labels":["self-hosted","linux","x64","ctxrunner"]},"repository":{"full_name":"acme/demo"}}`)
	jobs := &fakeEnqueuer{}
	h := NewHandler("secret", NewMemoryDeliveryStore(time.Hour), jobs, nil)

	first := httptest.NewRecorder()
	h.ServeHTTP(first, signedRequest(body, "secret"))
	if first.Code != http.StatusAccepted || jobs.calls != 1 {
		t.Fatalf("first request: status=%d calls=%d", first.Code, jobs.calls)
	}

	second := httptest.NewRecorder()
	h.ServeHTTP(second, signedRequest(body, "secret"))
	if second.Code != http.StatusAccepted || jobs.calls != 1 {
		t.Fatalf("duplicate request: status=%d calls=%d", second.Code, jobs.calls)
	}
}

func TestHandlerRejectsBadSignature(t *testing.T) {
	jobs := &fakeEnqueuer{}
	h := NewHandler("secret", NewMemoryDeliveryStore(time.Hour), jobs, nil)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/github", bytes.NewBufferString(`{}`))
	req.Header.Set("X-GitHub-Event", "workflow_job")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || jobs.calls != 0 {
		t.Fatalf("status=%d calls=%d", rec.Code, jobs.calls)
	}
}
