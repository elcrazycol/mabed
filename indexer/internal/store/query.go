package store

import (
	"context"
	"encoding/json"
	"time"
)

type StatusRow struct {
	ChainID       string
	IndexedHeight int64
	Webhooks      int
}

func (s *Store) Status(ctx context.Context) (StatusRow, error) {
	var out StatusRow
	err := s.pool.QueryRow(ctx, `
		SELECT
			COALESCE((SELECT value FROM indexer_meta WHERE key = 'chain_id'), ''),
			COALESCE((SELECT MAX(height) FROM blocks), 0),
			(SELECT COUNT(*) FROM webhook_endpoints WHERE active)`,
	).Scan(&out.ChainID, &out.IndexedHeight, &out.Webhooks)
	return out, err
}

type PaymentFilter struct {
	Address  string
	AppID    string
	Type     string
	ObjectID string
	Limit    int
}

type PaymentRow struct {
	ID         string          `json:"id"`
	Height     int64           `json:"height"`
	TxHash     string          `json:"tx_hash"`
	Type       string          `json:"type"`
	ObjectType string          `json:"object_type"`
	ObjectID   string          `json:"object_id"`
	AppID      string          `json:"app_id"`
	Addresses  []string        `json:"addresses"`
	Data       json.RawMessage `json:"data"`
	BlockTime  time.Time       `json:"block_time"`
}

func (s *Store) Payments(ctx context.Context, filter PaymentFilter) ([]PaymentRow, error) {
	limit := normalizeLimit(filter.Limit)
	rows, err := s.pool.Query(ctx, `
		SELECT id, height, tx_hash, type, object_type, object_id, app_id, addresses, data, block_time
		FROM payment_events
		WHERE ($1 = '' OR $1 = ANY(addresses))
		  AND ($2 = '' OR app_id = $2)
		  AND ($3 = '' OR type = $3)
		  AND ($4 = '' OR object_id = $4)
		ORDER BY height DESC, event_index DESC
		LIMIT $5`,
		filter.Address, filter.AppID, filter.Type, filter.ObjectID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]PaymentRow, 0, limit)
	for rows.Next() {
		var item PaymentRow
		var data []byte
		if err := rows.Scan(&item.ID, &item.Height, &item.TxHash, &item.Type, &item.ObjectType,
			&item.ObjectID, &item.AppID, &item.Addresses, &data, &item.BlockTime); err != nil {
			return nil, err
		}
		item.Data = data
		out = append(out, item)
	}
	return out, rows.Err()
}

type TransferRow struct {
	ID        string    `json:"id"`
	Height    int64     `json:"height"`
	TxHash    string    `json:"tx_hash"`
	Sender    string    `json:"sender"`
	Recipient string    `json:"recipient"`
	Amount    string    `json:"amount"`
	Memo      string    `json:"memo"`
	OrderID   string    `json:"order_id"`
	AppID     string    `json:"app_id"`
	BlockTime time.Time `json:"block_time"`
}

func (s *Store) Transfers(ctx context.Context, address, orderID string, limit int) ([]TransferRow, error) {
	limit = normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT id, height, tx_hash, sender, recipient, amount, memo, order_id, app_id, block_time
		FROM transfers
		WHERE ($1 = '' OR sender = $1 OR recipient = $1)
		  AND ($2 = '' OR order_id = $2)
		ORDER BY height DESC, event_index DESC
		LIMIT $3`, address, orderID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]TransferRow, 0, limit)
	for rows.Next() {
		var item TransferRow
		if err := rows.Scan(&item.ID, &item.Height, &item.TxHash, &item.Sender, &item.Recipient,
			&item.Amount, &item.Memo, &item.OrderID, &item.AppID, &item.BlockTime); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

type EventRow struct {
	ID         string          `json:"id"`
	Height     int64           `json:"height"`
	TxHash     string          `json:"tx_hash"`
	Type       string          `json:"type"`
	Attributes json.RawMessage `json:"attributes"`
}

func (s *Store) Events(ctx context.Context, eventType string, limit int) ([]EventRow, error) {
	limit = normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT id, height, tx_hash, type, attributes
		FROM events
		WHERE ($1 = '' OR type = $1)
		ORDER BY height DESC, event_index DESC
		LIMIT $2`, eventType, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]EventRow, 0, limit)
	for rows.Next() {
		var item EventRow
		var attrs []byte
		if err := rows.Scan(&item.ID, &item.Height, &item.TxHash, &item.Type, &attrs); err != nil {
			return nil, err
		}
		item.Attributes = attrs
		out = append(out, item)
	}
	return out, rows.Err()
}

type BalanceRow struct {
	Denom         string `json:"denom"`
	Amount        string `json:"amount"`
	UpdatedHeight int64  `json:"updated_height"`
}

func (s *Store) Balances(ctx context.Context, address string) ([]BalanceRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT denom, amount::text, updated_height
		FROM balances WHERE address = $1 ORDER BY denom`, address)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]BalanceRow, 0, 4)
	for rows.Next() {
		var item BalanceRow
		if err := rows.Scan(&item.Denom, &item.Amount, &item.UpdatedHeight); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

type IntentRow struct {
	IntentID      string     `json:"intent_id"`
	Payee         string     `json:"payee"`
	Payer         string     `json:"payer"`
	Amount        string     `json:"amount"`
	Denom         string     `json:"denom"`
	Memo          string     `json:"memo"`
	Metadata      string     `json:"metadata"`
	OrderID       string     `json:"order_id"`
	AppID         string     `json:"app_id"`
	Status        string     `json:"status"`
	CreatedHeight int64      `json:"created_height"`
	CreatedAt     *time.Time `json:"created_at"`
	PaidAt        *time.Time `json:"paid_at"`
	SettledAt     *time.Time `json:"settled_at"`
	RefundedAt    *time.Time `json:"refunded_at"`
	CancelledAt   *time.Time `json:"cancelled_at"`
	ExpiredAt     *time.Time `json:"expired_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
	UpdatedHeight int64      `json:"updated_height"`
}

const intentColumns = `intent_id, payee, payer, amount, denom, memo, metadata, order_id, app_id, status,
	created_height, created_at, paid_at, settled_at, refunded_at, cancelled_at, expired_at, expires_at, updated_height`

func scanIntent(row interface{ Scan(...any) error }) (IntentRow, error) {
	var item IntentRow
	err := row.Scan(&item.IntentID, &item.Payee, &item.Payer, &item.Amount, &item.Denom, &item.Memo,
		&item.Metadata, &item.OrderID, &item.AppID, &item.Status, &item.CreatedHeight, &item.CreatedAt,
		&item.PaidAt, &item.SettledAt, &item.RefundedAt, &item.CancelledAt, &item.ExpiredAt,
		&item.ExpiresAt, &item.UpdatedHeight)
	return item, err
}

func (s *Store) Intent(ctx context.Context, id string) (IntentRow, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+intentColumns+` FROM intents WHERE intent_id = $1`, id)
	return scanIntent(row)
}

func (s *Store) Intents(ctx context.Context, address, appID, status string, limit int) ([]IntentRow, error) {
	limit = normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT `+intentColumns+` FROM intents
		WHERE ($1 = '' OR payee = $1 OR payer = $1)
		  AND ($2 = '' OR app_id = $2)
		  AND ($3 = '' OR status = $3)
		ORDER BY created_height DESC LIMIT $4`, address, appID, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]IntentRow, 0, limit)
	for rows.Next() {
		item, err := scanIntent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

type EscrowRow struct {
	EscrowID      string     `json:"escrow_id"`
	Payer         string     `json:"payer"`
	Payee         string     `json:"payee"`
	Amount        string     `json:"amount"`
	Denom         string     `json:"denom"`
	Memo          string     `json:"memo"`
	OrderID       string     `json:"order_id"`
	AppID         string     `json:"app_id"`
	Status        string     `json:"status"`
	CreatedHeight int64      `json:"created_height"`
	CreatedAt     *time.Time `json:"created_at"`
	ExpiresAt     *time.Time `json:"expires_at"`
	ClosedAt      *time.Time `json:"closed_at"`
	UpdatedHeight int64      `json:"updated_height"`
}

const escrowColumns = `escrow_id, payer, payee, amount, denom, memo, order_id, app_id, status,
	created_height, created_at, expires_at, closed_at, updated_height`

func scanEscrow(row interface{ Scan(...any) error }) (EscrowRow, error) {
	var item EscrowRow
	err := row.Scan(&item.EscrowID, &item.Payer, &item.Payee, &item.Amount, &item.Denom, &item.Memo,
		&item.OrderID, &item.AppID, &item.Status, &item.CreatedHeight, &item.CreatedAt,
		&item.ExpiresAt, &item.ClosedAt, &item.UpdatedHeight)
	return item, err
}

func (s *Store) Escrow(ctx context.Context, id string) (EscrowRow, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+escrowColumns+` FROM escrows WHERE escrow_id = $1`, id)
	return scanEscrow(row)
}

func (s *Store) Escrows(ctx context.Context, address, appID, status string, limit int) ([]EscrowRow, error) {
	limit = normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT `+escrowColumns+` FROM escrows
		WHERE ($1 = '' OR payer = $1 OR payee = $1)
		  AND ($2 = '' OR app_id = $2)
		  AND ($3 = '' OR status = $3)
		ORDER BY created_height DESC LIMIT $4`, address, appID, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]EscrowRow, 0, limit)
	for rows.Next() {
		item, err := scanEscrow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

type MandateRow struct {
	MandateID      string     `json:"mandate_id"`
	Owner          string     `json:"owner"`
	Payee          string     `json:"payee"`
	Denom          string     `json:"denom"`
	LimitPerPeriod string     `json:"limit_per_period"`
	PeriodSeconds  int64      `json:"period_seconds"`
	MaxCharges     int        `json:"max_charges"`
	Memo           string     `json:"memo"`
	OrderID        string     `json:"order_id"`
	AppID          string     `json:"app_id"`
	Status         string     `json:"status"`
	CreatedHeight  int64      `json:"created_height"`
	CreatedAt      *time.Time `json:"created_at"`
	ExpiresAt      *time.Time `json:"expires_at"`
	RevokedAt      *time.Time `json:"revoked_at"`
	SpentInPeriod  string     `json:"spent_in_period"`
	TotalSpent     string     `json:"total_spent"`
	ChargeCount    int        `json:"charge_count"`
	UpdatedHeight  int64      `json:"updated_height"`
}

const mandateColumns = `mandate_id, owner, payee, denom, limit_per_period, period_seconds, max_charges,
	memo, order_id, app_id, status, created_height, created_at, expires_at, revoked_at,
	spent_in_period, total_spent, charge_count, updated_height`

func scanMandate(row interface{ Scan(...any) error }) (MandateRow, error) {
	var item MandateRow
	err := row.Scan(&item.MandateID, &item.Owner, &item.Payee, &item.Denom, &item.LimitPerPeriod,
		&item.PeriodSeconds, &item.MaxCharges, &item.Memo, &item.OrderID, &item.AppID, &item.Status,
		&item.CreatedHeight, &item.CreatedAt, &item.ExpiresAt, &item.RevokedAt, &item.SpentInPeriod,
		&item.TotalSpent, &item.ChargeCount, &item.UpdatedHeight)
	return item, err
}

func (s *Store) Mandate(ctx context.Context, id string) (MandateRow, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+mandateColumns+` FROM mandates WHERE mandate_id = $1`, id)
	return scanMandate(row)
}

func (s *Store) Mandates(ctx context.Context, address, appID, status string, limit int) ([]MandateRow, error) {
	limit = normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT `+mandateColumns+` FROM mandates
		WHERE ($1 = '' OR owner = $1 OR payee = $1)
		  AND ($2 = '' OR app_id = $2)
		  AND ($3 = '' OR status = $3)
		ORDER BY created_height DESC LIMIT $4`, address, appID, status, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]MandateRow, 0, limit)
	for rows.Next() {
		item, err := scanMandate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

type ChargeRow struct {
	ID        string    `json:"id"`
	MandateID string    `json:"mandate_id"`
	OrderID   string    `json:"order_id"`
	Amount    string    `json:"amount"`
	Denom     string    `json:"denom"`
	Height    int64     `json:"height"`
	BlockTime time.Time `json:"block_time"`
}

func (s *Store) MandateCharges(ctx context.Context, mandateID string, limit int) ([]ChargeRow, error) {
	limit = normalizeLimit(limit)
	rows, err := s.pool.Query(ctx, `
		SELECT id, mandate_id, order_id, amount, denom, height, block_time
		FROM mandate_charges WHERE mandate_id = $1
		ORDER BY height DESC LIMIT $2`, mandateID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]ChargeRow, 0, limit)
	for rows.Next() {
		var item ChargeRow
		if err := rows.Scan(&item.ID, &item.MandateID, &item.OrderID, &item.Amount, &item.Denom,
			&item.Height, &item.BlockTime); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return 50
	}
	if limit > 200 {
		return 200
	}
	return limit
}
