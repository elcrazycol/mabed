package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/mabed/mabed/indexer/internal/model"
)

// SaveBlock writes one block and everything derived from it atomically. The
// block height is the cursor: a second call for an indexed height is a no-op.
func (s *Store) SaveBlock(ctx context.Context, block model.BlockRecord) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	tag, err := tx.Exec(ctx, `
		INSERT INTO blocks (height, hash, parent_hash, chain_id, block_time, tx_count)
		VALUES ($1, $2, $3, $4, $5, $6)
		ON CONFLICT (height) DO NOTHING`,
		block.Height, block.Hash, block.ParentHash, block.ChainID, block.Time, len(block.Txs),
	)
	if err != nil {
		return false, fmt.Errorf("insert block %d: %w", block.Height, err)
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}

	if err := saveTransactions(ctx, tx, block); err != nil {
		return false, err
	}
	if err := saveEvents(ctx, tx, block); err != nil {
		return false, err
	}
	if err := saveTransfers(ctx, tx, block); err != nil {
		return false, err
	}
	if err := savePayments(ctx, tx, block); err != nil {
		return false, err
	}
	if err := saveBalances(ctx, tx, block); err != nil {
		return false, err
	}
	if err := saveMeta(ctx, tx, block); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

func saveTransactions(ctx context.Context, tx pgx.Tx, block model.BlockRecord) error {
	for _, item := range block.Txs {
		_, err := tx.Exec(ctx, `
			INSERT INTO transactions (hash, height, tx_index, code, gas_wanted, gas_used)
			VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (hash) DO NOTHING`,
			item.Hash, block.Height, item.Index, item.Code, item.GasWanted, item.GasUsed,
		)
		if err != nil {
			return fmt.Errorf("insert tx %s: %w", item.Hash, err)
		}
	}
	return nil
}

func saveEvents(ctx context.Context, tx pgx.Tx, block model.BlockRecord) error {
	for _, item := range block.Events {
		attrs, err := json.Marshal(item.Attributes)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO events (id, height, tx_hash, tx_index, event_index, type, attributes)
			VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb)
			ON CONFLICT (id) DO NOTHING`,
			item.ID, block.Height, item.TxHash, item.TxIndex, item.EventIndex, item.Type, string(attrs),
		)
		if err != nil {
			return fmt.Errorf("insert event %s: %w", item.ID, err)
		}
	}
	return nil
}

func saveTransfers(ctx context.Context, tx pgx.Tx, block model.BlockRecord) error {
	for _, item := range block.Transfers {
		_, err := tx.Exec(ctx, `
			INSERT INTO transfers (id, height, tx_hash, tx_index, event_index, sender, recipient, amount, memo, order_id, app_id, block_time)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
			ON CONFLICT (id) DO NOTHING`,
			item.ID, item.Height, item.TxHash, item.TxIndex, item.EventIndex,
			item.Sender, item.Recipient, item.Amount, item.Memo, item.OrderID, item.AppID, item.BlockTime,
		)
		if err != nil {
			return fmt.Errorf("insert transfer %s: %w", item.ID, err)
		}
	}
	return nil
}

func savePayments(ctx context.Context, tx pgx.Tx, block model.BlockRecord) error {
	if len(block.Payments) == 0 {
		return nil
	}
	endpoints, err := loadEndpoints(ctx, tx)
	if err != nil {
		return err
	}
	for _, payment := range block.Payments {
		data, err := json.Marshal(payment.Data)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO payment_events (id, height, tx_hash, tx_index, event_index, type, object_type, object_id, app_id, addresses, data, block_time)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::jsonb, $12)
			ON CONFLICT (id) DO NOTHING`,
			payment.ID, payment.Height, payment.TxHash, payment.TxIndex, payment.EventIndex,
			payment.Type, payment.ObjectType, payment.ObjectID, payment.AppID, payment.Addresses,
			string(data), payment.BlockTime,
		)
		if err != nil {
			return fmt.Errorf("insert payment event %s: %w", payment.ID, err)
		}
		if err := saveObject(ctx, tx, payment); err != nil {
			return err
		}
		if err := enqueueWebhooks(ctx, tx, payment, endpoints); err != nil {
			return err
		}
	}
	return nil
}

func saveBalances(ctx context.Context, tx pgx.Tx, block model.BlockRecord) error {
	for _, delta := range block.Balances {
		if delta.Address == "" || delta.Denom == "" {
			continue
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO balances (address, denom, amount, updated_height)
			VALUES ($1, $2, $3::numeric, $4)
			ON CONFLICT (address, denom) DO UPDATE
			SET amount = balances.amount + EXCLUDED.amount,
			    updated_height = EXCLUDED.updated_height`,
			delta.Address, delta.Denom, delta.Amount, delta.Height,
		)
		if err != nil {
			return fmt.Errorf("balance %s/%s: %w", delta.Address, delta.Denom, err)
		}
	}
	return nil
}

func saveMeta(ctx context.Context, tx pgx.Tx, block model.BlockRecord) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO indexer_meta (key, value) VALUES ('chain_id', $1)
		ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`,
		block.ChainID,
	)
	return err
}

// SeedBalances replaces balances with the genesis snapshot. It only runs on a
// fresh indexer so replaying height 1 does not start every account at zero.
func (s *Store) SeedBalances(ctx context.Context, balances []model.BalanceDelta, chainID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	for _, item := range balances {
		if item.Address == "" || item.Denom == "" {
			continue
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO balances (address, denom, amount, updated_height)
			VALUES ($1, $2, $3::numeric, 0)
			ON CONFLICT (address, denom) DO UPDATE SET amount = EXCLUDED.amount`,
			item.Address, item.Denom, item.Amount,
		)
		if err != nil {
			return err
		}
	}
	if chainID != "" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO indexer_meta (key, value) VALUES ('chain_id', $1)
			ON CONFLICT (key) DO UPDATE SET value = EXCLUDED.value`, chainID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// ---------------------------------------------------------------------------
// payment object projections
// ---------------------------------------------------------------------------

type endpoint struct {
	id     string
	events []string
	appID  string
}

func loadEndpoints(ctx context.Context, tx pgx.Tx) ([]endpoint, error) {
	rows, err := tx.Query(ctx, `SELECT id, events, app_id FROM webhook_endpoints WHERE active`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []endpoint
	for rows.Next() {
		var item endpoint
		if err := rows.Scan(&item.id, &item.events, &item.appID); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func enqueueWebhooks(ctx context.Context, tx pgx.Tx, payment model.Payment, endpoints []endpoint) error {
	if len(endpoints) == 0 {
		return nil
	}
	payload, err := json.Marshal(payment.Envelope())
	if err != nil {
		return err
	}
	for _, ep := range endpoints {
		if ep.appID != "" && ep.appID != payment.AppID {
			continue
		}
		if !model.MatchEvent(ep.events, payment.Type) {
			continue
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO webhook_deliveries (id, endpoint_id, event_id, event_type, payload)
			VALUES ($1, $2, $3, $4, $5::jsonb)
			ON CONFLICT (endpoint_id, event_id) DO NOTHING`,
			newID("whd_"), ep.id, payment.ID, payment.Type, string(payload),
		)
		if err != nil {
			return err
		}
	}
	return nil
}

func saveObject(ctx context.Context, tx pgx.Tx, payment model.Payment) error {
	switch {
	case strings.HasPrefix(payment.Type, "payment.intent."):
		return saveIntent(ctx, tx, payment)
	case strings.HasPrefix(payment.Type, "payment.escrow."):
		return saveEscrow(ctx, tx, payment)
	case strings.HasPrefix(payment.Type, "payment.mandate."):
		return saveMandate(ctx, tx, payment)
	}
	return nil
}

func attr(data map[string]any, key string) string {
	if value, ok := data[key].(string); ok {
		return value
	}
	return ""
}

func attrInt(data map[string]any, key string) int64 {
	value, _ := strconv.ParseInt(attr(data, key), 10, 64)
	return value
}

func denomOf(amount string) string {
	coins, ok := model.ParseCoins(amount)
	if !ok || len(coins) != 1 {
		return ""
	}
	return coins[0].Denom
}

func unixPtr(value string) *time.Time {
	seconds, err := strconv.ParseInt(value, 10, 64)
	if err != nil || seconds <= 0 {
		return nil
	}
	t := time.Unix(seconds, 0).UTC()
	return &t
}

func saveIntent(ctx context.Context, tx pgx.Tx, payment model.Payment) error {
	data := payment.Data
	id := attr(data, "intent_id")
	if id == "" {
		return nil
	}
	switch payment.Type {
	case "payment.intent.created":
		_, err := tx.Exec(ctx, `
			INSERT INTO intents (intent_id, payee, payer, amount, denom, memo, metadata, order_id, app_id, status, created_height, created_at, expires_at, updated_height)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,'OPEN',$10,$11,$12,$10)
			ON CONFLICT (intent_id) DO UPDATE SET
				payee=EXCLUDED.payee, payer=EXCLUDED.payer, amount=EXCLUDED.amount, denom=EXCLUDED.denom,
				memo=EXCLUDED.memo, metadata=EXCLUDED.metadata, order_id=EXCLUDED.order_id, app_id=EXCLUDED.app_id,
				updated_height=EXCLUDED.updated_height`,
			id, attr(data, "payee"), attr(data, "payer"), attr(data, "amount"), denomOf(attr(data, "amount")),
			attr(data, "memo"), attr(data, "metadata"), attr(data, "order_id"), attr(data, "app_id"),
			payment.Height, payment.BlockTime, unixPtr(attr(data, "expires_at")),
		)
		return err
	case "payment.intent.paid":
		_, err := tx.Exec(ctx, `
			INSERT INTO intents (intent_id, payer, status, paid_at, updated_height)
			VALUES ($1,$2,'PAID',$3,$4)
			ON CONFLICT (intent_id) DO UPDATE SET
				payer=COALESCE(NULLIF(EXCLUDED.payer,''), intents.payer),
				status='PAID', paid_at=EXCLUDED.paid_at, updated_height=EXCLUDED.updated_height`,
			id, attr(data, "payer"), payment.BlockTime, payment.Height,
		)
		return err
	default:
		status, column := intentStatus(payment.Type)
		if status == "" {
			return nil
		}
		query := fmt.Sprintf(`
			INSERT INTO intents (intent_id, status, %s, updated_height)
			VALUES ($1,$2,$3,$4)
			ON CONFLICT (intent_id) DO UPDATE SET
				status=EXCLUDED.status, %s=EXCLUDED.%s, updated_height=EXCLUDED.updated_height`, column, column, column)
		_, err := tx.Exec(ctx, query, id, status, payment.BlockTime, payment.Height)
		return err
	}
}

func intentStatus(webhookType string) (string, string) {
	switch webhookType {
	case "payment.intent.settled":
		return "SETTLED", "settled_at"
	case "payment.intent.refunded":
		return "REFUNDED", "refunded_at"
	case "payment.intent.cancelled":
		return "CANCELLED", "cancelled_at"
	case "payment.intent.expired":
		return "EXPIRED", "expired_at"
	default:
		return "", ""
	}
}

func saveEscrow(ctx context.Context, tx pgx.Tx, payment model.Payment) error {
	data := payment.Data
	id := attr(data, "escrow_id")
	if id == "" {
		return nil
	}
	switch payment.Type {
	case "payment.escrow.funded":
		_, err := tx.Exec(ctx, `
			INSERT INTO escrows (escrow_id, payer, payee, amount, denom, memo, order_id, app_id, status, created_height, created_at, expires_at, updated_height)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,'FUNDED',$9,$10,$11,$9)
			ON CONFLICT (escrow_id) DO UPDATE SET
				payer=EXCLUDED.payer, payee=EXCLUDED.payee, amount=EXCLUDED.amount, denom=EXCLUDED.denom,
				memo=EXCLUDED.memo, order_id=EXCLUDED.order_id, app_id=EXCLUDED.app_id,
				expires_at=EXCLUDED.expires_at, updated_height=EXCLUDED.updated_height`,
			id, attr(data, "payer"), attr(data, "payee"), attr(data, "amount"), denomOf(attr(data, "amount")),
			attr(data, "memo"), attr(data, "order_id"), attr(data, "app_id"),
			payment.Height, payment.BlockTime, unixPtr(attr(data, "expires_at")),
		)
		return err
	default:
		status := ""
		switch payment.Type {
		case "payment.escrow.released":
			status = "RELEASED"
		case "payment.escrow.refunded":
			status = "REFUNDED"
		case "payment.escrow.expired":
			status = "EXPIRED"
		default:
			return nil
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO escrows (escrow_id, status, closed_at, updated_height)
			VALUES ($1,$2,$3,$4)
			ON CONFLICT (escrow_id) DO UPDATE SET
				status=EXCLUDED.status, closed_at=EXCLUDED.closed_at, updated_height=EXCLUDED.updated_height`,
			id, status, payment.BlockTime, payment.Height,
		)
		return err
	}
}

func saveMandate(ctx context.Context, tx pgx.Tx, payment model.Payment) error {
	data := payment.Data
	id := attr(data, "mandate_id")
	if id == "" {
		return nil
	}
	switch payment.Type {
	case "payment.mandate.created":
		_, err := tx.Exec(ctx, `
			INSERT INTO mandates (mandate_id, owner, payee, denom, limit_per_period, period_seconds, max_charges, memo, order_id, app_id, status, created_height, created_at, expires_at, updated_height)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,'ACTIVE',$11,$12,$13,$11)
			ON CONFLICT (mandate_id) DO UPDATE SET
				owner=EXCLUDED.owner, payee=EXCLUDED.payee, denom=EXCLUDED.denom,
				limit_per_period=EXCLUDED.limit_per_period, period_seconds=EXCLUDED.period_seconds,
				max_charges=EXCLUDED.max_charges, memo=EXCLUDED.memo, order_id=EXCLUDED.order_id,
				app_id=EXCLUDED.app_id, expires_at=EXCLUDED.expires_at, updated_height=EXCLUDED.updated_height`,
			id, attr(data, "owner"), attr(data, "payee"), attr(data, "denom"),
			attr(data, "limit_per_period"), attrInt(data, "period_seconds"), attrInt(data, "max_charges"),
			attr(data, "memo"), attr(data, "order_id"), attr(data, "app_id"),
			payment.Height, payment.BlockTime, unixPtr(attr(data, "expires_at")),
		)
		return err
	case "payment.mandate.charged":
		if _, err := tx.Exec(ctx, `
			INSERT INTO mandate_charges (id, mandate_id, order_id, amount, denom, height, block_time)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (id) DO NOTHING`,
			payment.ID, id, attr(data, "charge_order_id"), attr(data, "amount"),
			attr(data, "denom"), payment.Height, payment.BlockTime,
		); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO mandates (mandate_id, status, spent_in_period, total_spent, charge_count, updated_height)
			VALUES ($1,'ACTIVE',$2,$3,$4,$5)
			ON CONFLICT (mandate_id) DO UPDATE SET
				status='ACTIVE',
				spent_in_period=EXCLUDED.spent_in_period,
				total_spent=EXCLUDED.total_spent,
				charge_count=EXCLUDED.charge_count,
				updated_height=EXCLUDED.updated_height`,
			id, attr(data, "spent_in_period"), attr(data, "total_spent"),
			attrInt(data, "charge_count"), payment.Height,
		)
		return err
	case "payment.mandate.revoked":
		_, err := tx.Exec(ctx, `
			INSERT INTO mandates (mandate_id, status, revoked_at, updated_height)
			VALUES ($1,'REVOKED',$2,$3)
			ON CONFLICT (mandate_id) DO UPDATE SET
				status='REVOKED', revoked_at=EXCLUDED.revoked_at, updated_height=EXCLUDED.updated_height`,
			id, payment.BlockTime, payment.Height,
		)
		return err
	case "payment.mandate.expired":
		_, err := tx.Exec(ctx, `
			INSERT INTO mandates (mandate_id, status, updated_height)
			VALUES ($1,'EXPIRED',$2)
			ON CONFLICT (mandate_id) DO UPDATE SET status='EXPIRED', updated_height=EXCLUDED.updated_height`,
			id, payment.Height,
		)
		return err
	default:
		return nil
	}
}
