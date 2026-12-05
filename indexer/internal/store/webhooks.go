package store

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

type Endpoint struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Events    []string  `json:"events"`
	AppID     string    `json:"app_id"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
	Secret    string    `json:"-"`
}

type Delivery struct {
	ID           string          `json:"id"`
	EndpointID   string          `json:"endpoint_id"`
	EventID      string          `json:"event_id"`
	EventType    string          `json:"event_type"`
	Payload      json.RawMessage `json:"payload"`
	Status       string          `json:"status"`
	Attempts     int             `json:"attempts"`
	NextAttempt  time.Time       `json:"next_attempt_at"`
	LastError    string          `json:"last_error"`
	ResponseCode int             `json:"response_code"`
	ResponseBody string          `json:"response_body"`
	CreatedAt    time.Time       `json:"created_at"`
	DeliveredAt  *time.Time      `json:"delivered_at"`
	URL          string          `json:"url,omitempty"`
	Secret       string          `json:"-"`
}

func (s *Store) CreateEndpoint(ctx context.Context, url, secret string, events []string, appID string) (Endpoint, error) {
	if len(events) == 0 {
		events = []string{"*"}
	}
	var out Endpoint
	err := s.pool.QueryRow(ctx, `
		INSERT INTO webhook_endpoints (id, url, secret, events, app_id)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, url, events, app_id, active, created_at, secret`,
		newID("whe_"), url, secret, events, appID,
	).Scan(&out.ID, &out.URL, &out.Events, &out.AppID, &out.Active, &out.CreatedAt, &out.Secret)
	return out, err
}

func (s *Store) Endpoints(ctx context.Context) ([]Endpoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, url, events, app_id, active, created_at FROM webhook_endpoints ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Endpoint, 0, 8)
	for rows.Next() {
		var item Endpoint
		if err := rows.Scan(&item.ID, &item.URL, &item.Events, &item.AppID, &item.Active, &item.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) Endpoint(ctx context.Context, id string) (Endpoint, error) {
	var out Endpoint
	err := s.pool.QueryRow(ctx, `
		SELECT id, url, events, app_id, active, created_at, secret
		FROM webhook_endpoints WHERE id = $1`, id,
	).Scan(&out.ID, &out.URL, &out.Events, &out.AppID, &out.Active, &out.CreatedAt, &out.Secret)
	return out, err
}

func (s *Store) DeleteEndpoint(ctx context.Context, id string) error {
	tag, err := s.pool.Exec(ctx, `DELETE FROM webhook_endpoints WHERE id = $1`, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

func (s *Store) Deliveries(ctx context.Context, endpointID string, limit int) ([]Delivery, error) {
	limit = normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT id, endpoint_id, event_id, event_type, payload, status, attempts, next_attempt_at,
		       last_error, response_code, response_body, created_at, delivered_at
		FROM webhook_deliveries
		WHERE endpoint_id = $1
		ORDER BY created_at DESC LIMIT $2`, endpointID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Delivery, 0, limit)
	for rows.Next() {
		var item Delivery
		var payload []byte
		if err := rows.Scan(&item.ID, &item.EndpointID, &item.EventID, &item.EventType, &payload,
			&item.Status, &item.Attempts, &item.NextAttempt, &item.LastError, &item.ResponseCode,
			&item.ResponseBody, &item.CreatedAt, &item.DeliveredAt); err != nil {
			return nil, err
		}
		item.Payload = payload
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) InsertTestDelivery(ctx context.Context, endpointID, eventID string, payload []byte) (Delivery, error) {
	id := newID("whd_")
	_, err := s.pool.Exec(ctx, `
		INSERT INTO webhook_deliveries (id, endpoint_id, event_id, event_type, payload)
		VALUES ($1, $2, $3, 'webhook.test', $4::jsonb)`,
		id, endpointID, eventID, string(payload))
	if err != nil {
		return Delivery{}, err
	}
	return Delivery{
		ID: id, EndpointID: endpointID, EventID: eventID, EventType: "webhook.test",
		Payload: payload, Status: "pending", NextAttempt: time.Now(),
	}, nil
}

// DueDeliveries returns deliveries ready for an attempt, including the endpoint
// URL and secret needed to sign the request.
func (s *Store) DueDeliveries(ctx context.Context, limit int) ([]Delivery, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.endpoint_id, d.event_id, d.event_type, d.payload, d.status, d.attempts,
		       d.next_attempt_at, d.last_error, d.response_code, d.response_body, d.created_at,
		       d.delivered_at, e.url, e.secret
		FROM webhook_deliveries d
		JOIN webhook_endpoints e ON e.id = d.endpoint_id
		WHERE d.status IN ('pending', 'retrying') AND d.next_attempt_at <= now()
		ORDER BY d.next_attempt_at
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Delivery, 0, limit)
	for rows.Next() {
		var item Delivery
		var payload []byte
		if err := rows.Scan(&item.ID, &item.EndpointID, &item.EventID, &item.EventType, &payload,
			&item.Status, &item.Attempts, &item.NextAttempt, &item.LastError, &item.ResponseCode,
			&item.ResponseBody, &item.CreatedAt, &item.DeliveredAt, &item.URL, &item.Secret); err != nil {
			return nil, err
		}
		item.Payload = payload
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) MarkDelivered(ctx context.Context, id string, code int, body string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE webhook_deliveries
		SET status = 'succeeded', attempts = attempts + 1, response_code = $2, response_body = $3,
		    delivered_at = now(), last_error = ''
		WHERE id = $1`, id, code, body)
	return err
}

func (s *Store) MarkRetry(ctx context.Context, id string, code int, body, errMessage string, next time.Time) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE webhook_deliveries
		SET status = 'retrying', attempts = attempts + 1, response_code = $2, response_body = $3,
		    last_error = $4, next_attempt_at = $5
		WHERE id = $1`, id, code, body, errMessage, next)
	return err
}

func (s *Store) MarkFailed(ctx context.Context, id string, code int, body, errMessage string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE webhook_deliveries
		SET status = 'failed', attempts = attempts + 1, response_code = $2, response_body = $3,
		    last_error = $4
		WHERE id = $1`, id, code, body, errMessage)
	return err
}
