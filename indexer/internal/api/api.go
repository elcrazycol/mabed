package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mabed/mabed/indexer/internal/comet"
	"github.com/mabed/mabed/indexer/internal/hub"
	"github.com/mabed/mabed/indexer/internal/store"
)

type Server struct {
	store *store.Store
	hub   *hub.Hub
	comet *comet.Client
	log   *slog.Logger
	rpc   string
}

func New(st *store.Store, h *hub.Hub, client *comet.Client, log *slog.Logger, rpc string) *Server {
	return &Server{store: st, hub: h, comet: client, log: log, rpc: rpc}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /v1/status", s.status)
	mux.HandleFunc("GET /v1/payments", s.payments)
	mux.HandleFunc("GET /v1/transfers", s.transfers)
	mux.HandleFunc("GET /v1/events", s.events)
	mux.HandleFunc("GET /v1/balances/{address}", s.balances)
	mux.HandleFunc("GET /v1/intents", s.intents)
	mux.HandleFunc("GET /v1/intents/{id}", s.intent)
	mux.HandleFunc("GET /v1/escrows", s.escrows)
	mux.HandleFunc("GET /v1/escrows/{id}", s.escrow)
	mux.HandleFunc("GET /v1/mandates", s.mandates)
	mux.HandleFunc("GET /v1/mandates/{id}", s.mandate)
	mux.HandleFunc("GET /v1/mandates/{id}/charges", s.mandateCharges)
	mux.HandleFunc("GET /v1/webhooks", s.listWebhooks)
	mux.HandleFunc("POST /v1/webhooks", s.createWebhook)
	mux.HandleFunc("DELETE /v1/webhooks/{id}", s.deleteWebhook)
	mux.HandleFunc("GET /v1/webhooks/{id}/deliveries", s.deliveries)
	mux.HandleFunc("POST /v1/webhooks/{id}/test", s.testWebhook)
	mux.HandleFunc("GET /v1/ws", s.hub.ServeWS)
	return cors(mux)
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, X-Mabed-Signature, X-Mabed-Event")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok"})
}

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	row, err := s.store.Status(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	latest := row.IndexedHeight
	chainID := row.ChainID
	catchingUp := false
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if head, err := s.comet.Status(ctx); err == nil {
		if parsed, err := strconv.ParseInt(head.SyncInfo.LatestBlockHeight, 10, 64); err == nil {
			latest = parsed
		}
		catchingUp = head.SyncInfo.CatchingUp
		if chainID == "" {
			chainID = head.NodeInfo.Network
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"chain_id":       chainID,
		"indexed_height": row.IndexedHeight,
		"latest_height":  latest,
		"lag":            max64(0, latest-row.IndexedHeight),
		"catching_up":    catchingUp,
		"webhooks":       row.Webhooks,
		"rpc":            s.rpc,
	})
}

func (s *Server) payments(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.Payments(r.Context(), store.PaymentFilter{
		Address:  r.URL.Query().Get("address"),
		AppID:    r.URL.Query().Get("app_id"),
		Type:     r.URL.Query().Get("type"),
		ObjectID: r.URL.Query().Get("object_id"),
		Limit:    queryInt(r, "limit"),
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"payments": rows})
}

func (s *Server) transfers(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.Transfers(r.Context(), r.URL.Query().Get("address"), r.URL.Query().Get("order_id"), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"transfers": rows})
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.Events(r.Context(), r.URL.Query().Get("type"), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"events": rows})
}

func (s *Server) balances(w http.ResponseWriter, r *http.Request) {
	address := r.PathValue("address")
	rows, err := s.store.Balances(r.Context(), address)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"address": address, "balances": rows})
}

func (s *Server) intents(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.Intents(r.Context(), r.URL.Query().Get("address"), r.URL.Query().Get("app_id"), r.URL.Query().Get("status"), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"intents": rows})
}

func (s *Server) intent(w http.ResponseWriter, r *http.Request) {
	row, err := s.store.Intent(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"intent": row})
}

func (s *Server) escrows(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.Escrows(r.Context(), r.URL.Query().Get("address"), r.URL.Query().Get("app_id"), r.URL.Query().Get("status"), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"escrows": rows})
}

func (s *Server) escrow(w http.ResponseWriter, r *http.Request) {
	row, err := s.store.Escrow(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"escrow": row})
}

func (s *Server) mandates(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.Mandates(r.Context(), r.URL.Query().Get("address"), r.URL.Query().Get("app_id"), r.URL.Query().Get("status"), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mandates": rows})
}

func (s *Server) mandate(w http.ResponseWriter, r *http.Request) {
	row, err := s.store.Mandate(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"mandate": row})
}

func (s *Server) mandateCharges(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.MandateCharges(r.Context(), r.PathValue("id"), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"charges": rows})
}

// ---------------------------------------------------------------------------
// webhooks
// ---------------------------------------------------------------------------

type createWebhookRequest struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
	AppID  string   `json:"app_id"`
	Secret string   `json:"secret"`
}

func (s *Server) createWebhook(w http.ResponseWriter, r *http.Request) {
	var body createWebhookRequest
	if err := readJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	parsed, err := url.Parse(body.URL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		writeError(w, http.StatusBadRequest, errors.New("url must be an absolute http(s) url"))
		return
	}
	events := make([]string, 0, len(body.Events))
	for _, event := range body.Events {
		event = strings.TrimSpace(event)
		if event != "" {
			events = append(events, event)
		}
	}
	if len(events) == 0 {
		events = []string{"*"}
	}
	secret := body.Secret
	if secret == "" {
		secret = "whsec_" + randomHex(24)
	} else if len(secret) < 16 {
		writeError(w, http.StatusBadRequest, errors.New("secret must be at least 16 characters"))
		return
	}
	endpoint, err := s.store.CreateEndpoint(r.Context(), parsed.String(), secret, events, body.AppID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"webhook": endpoint,
		"secret":  endpoint.Secret,
	})
}

func (s *Server) listWebhooks(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.Endpoints(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"webhooks": rows})
}

func (s *Server) deleteWebhook(w http.ResponseWriter, r *http.Request) {
	err := s.store.DeleteEndpoint(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) deliveries(w http.ResponseWriter, r *http.Request) {
	rows, err := s.store.Deliveries(r.Context(), r.PathValue("id"), queryInt(r, "limit"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"deliveries": rows})
}

func (s *Server) testWebhook(w http.ResponseWriter, r *http.Request) {
	endpoint, err := s.store.Endpoint(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	eventID := "evt_test_" + randomHex(12)
	payload, err := json.Marshal(map[string]any{
		"id":         eventID,
		"type":       "webhook.test",
		"height":     0,
		"tx_hash":    "",
		"block_time": time.Now().UTC().Format(time.RFC3339),
		"data": map[string]any{
			"message":  "mabed webhook test",
			"endpoint": endpoint.ID,
		},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	delivery, err := s.store.InsertTestDelivery(r.Context(), endpoint.ID, eventID, payload)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"delivery": delivery})
}

// ---------------------------------------------------------------------------
// helpers
// ---------------------------------------------------------------------------

func readJSON(r *http.Request, out any) error {
	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("invalid json: %w", err)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]any{"error": err.Error()})
}

func writeStoreError(w http.ResponseWriter, err error) {
	if errors.Is(err, pgx.ErrNoRows) {
		writeError(w, http.StatusNotFound, errors.New("not found"))
		return
	}
	writeError(w, http.StatusInternalServerError, err)
}

func queryInt(r *http.Request, key string) int {
	value, _ := strconv.Atoi(r.URL.Query().Get(key))
	return value
}

func randomHex(bytes int) string {
	buf := make([]byte, bytes)
	if _, err := rand.Read(buf); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(buf)
}

func max64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}
