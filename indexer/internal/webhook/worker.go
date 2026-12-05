package webhook

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/mabed/mabed/indexer/internal/store"
)

// Worker delivers queued webhooks with at-least-once semantics. A delivery is
// retried with exponential backoff until it succeeds or the attempt budget is
// exhausted.
type Worker struct {
	store       *store.Store
	maxAttempts int
	client      *http.Client
	log         *slog.Logger
}

func NewWorker(st *store.Store, maxAttempts int, log *slog.Logger) *Worker {
	return &Worker{
		store:       st,
		maxAttempts: maxAttempts,
		client: &http.Client{
			Timeout: 10 * time.Second,
			// Follow redirects only within the same host would be safer, but a
			// dev webhook receiver may redirect to a tunnel.
		},
		log: log,
	}
}

func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		if err := w.ProcessDue(ctx); err != nil && ctx.Err() == nil {
			w.log.Error("webhook worker", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) ProcessDue(ctx context.Context) error {
	deliveries, err := w.store.DueDeliveries(ctx, 20)
	if err != nil {
		return err
	}
	for _, delivery := range deliveries {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		w.deliver(ctx, delivery)
	}
	return nil
}

func (w *Worker) deliver(ctx context.Context, delivery store.Delivery) {
	timestamp := time.Now().Unix()
	signature := Sign(delivery.Secret, timestamp, delivery.Payload)

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, delivery.URL, bytes.NewReader(delivery.Payload))
	if err != nil {
		w.fail(ctx, delivery, 0, "", err.Error())
		return
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "mabed-indexer/0.1")
	req.Header.Set("X-Mabed-Event", delivery.EventType)
	req.Header.Set("X-Mabed-Event-Id", delivery.EventID)
	req.Header.Set("X-Mabed-Delivery", delivery.ID)
	req.Header.Set("X-Mabed-Timestamp", strconv.FormatInt(timestamp, 10))
	req.Header.Set("X-Mabed-Signature", signature)
	req.Header.Set("Idempotency-Key", delivery.EventID)

	resp, err := w.client.Do(req)
	if err != nil {
		w.retry(ctx, delivery, 0, "", err.Error())
		return
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	text := string(body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		if err := w.store.MarkDelivered(ctx, delivery.ID, resp.StatusCode, text); err != nil {
			w.log.Error("mark delivered", "delivery", delivery.ID, "err", err)
		}
		w.log.Info("webhook delivered", "event", delivery.EventType, "endpoint", delivery.EndpointID, "status", resp.StatusCode)
		return
	}
	w.retry(ctx, delivery, resp.StatusCode, text, fmt.Sprintf("http %d", resp.StatusCode))
}

func (w *Worker) retry(ctx context.Context, delivery store.Delivery, code int, body, errMessage string) {
	attempts := delivery.Attempts + 1
	if attempts >= w.maxAttempts {
		if err := w.store.MarkFailed(ctx, delivery.ID, code, body, errMessage); err != nil {
			w.log.Error("mark failed", "delivery", delivery.ID, "err", err)
		}
		w.log.Warn("webhook failed permanently", "event", delivery.EventType, "endpoint", delivery.EndpointID, "attempts", attempts, "err", errMessage)
		return
	}
	backoff := time.Duration(1<<min(attempts, 6)) * 2 * time.Second
	next := time.Now().Add(backoff)
	if err := w.store.MarkRetry(ctx, delivery.ID, code, body, errMessage, next); err != nil {
		w.log.Error("mark retry", "delivery", delivery.ID, "err", err)
		return
	}
	w.log.Warn("webhook retry", "event", delivery.EventType, "endpoint", delivery.EndpointID,
		"attempt", attempts, "next", next.Format(time.RFC3339), "err", errMessage)
}

func (w *Worker) fail(ctx context.Context, delivery store.Delivery, code int, body, errMessage string) {
	if err := w.store.MarkFailed(ctx, delivery.ID, code, body, errMessage); err != nil {
		w.log.Error("mark failed", "delivery", delivery.ID, "err", err)
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
