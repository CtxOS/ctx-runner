package webhook

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ctxos/ctx-runner/internal/domain"
	"github.com/ctxos/ctx-runner/internal/runner"
)

const maxWebhookBody = 1 << 20

type Handler struct {
	secret string
	store  DeliveryStore
	jobs   runner.Enqueuer
	logger *slog.Logger
}

func NewHandler(secret string, store DeliveryStore, jobs runner.Enqueuer, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{secret: secret, store: store, jobs: jobs, logger: logger}
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxWebhookBody))
	if err != nil {
		http.Error(w, "invalid webhook body", http.StatusRequestEntityTooLarge)
		return
	}
	if !ValidSignature(h.secret, body, r.Header.Get("X-Hub-Signature-256")) {
		http.Error(w, "invalid webhook signature", http.StatusUnauthorized)
		return
	}
	if r.Header.Get("X-GitHub-Event") != "workflow_job" {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("ignored event\n"))
		return
	}
	deliveryID := strings.TrimSpace(r.Header.Get("X-GitHub-Delivery"))
	if deliveryID == "" {
		http.Error(w, "missing delivery ID", http.StatusBadRequest)
		return
	}
	var event domain.WorkflowJobEvent
	if err := json.Unmarshal(body, &event); err != nil {
		http.Error(w, "invalid workflow_job payload", http.StatusBadRequest)
		return
	}
	if event.Action != "queued" {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("ignored workflow_job action\n"))
		return
	}
	if !h.store.Claim(deliveryID) {
		w.WriteHeader(http.StatusAccepted)
		_, _ = w.Write([]byte("duplicate delivery\n"))
		return
	}
	if err := h.jobs.Enqueue(context.Background(), event); err != nil {
		h.store.Release(deliveryID)
		h.logger.Warn("workflow job was not enqueued", "delivery_id", deliveryID, "error", err)
		http.Error(w, "runner job could not be accepted", http.StatusServiceUnavailable)
		return
	}
	w.WriteHeader(http.StatusAccepted)
	_, _ = w.Write([]byte("accepted\n"))
}
