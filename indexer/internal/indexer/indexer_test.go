package indexer

import (
	"encoding/base64"
	"testing"
	"time"

	"github.com/mabed/mabed/indexer/internal/comet"
	"github.com/mabed/mabed/indexer/internal/model"
)

func attr(key, value string) comet.Attribute {
	return comet.Attribute{
		Key:   base64.StdEncoding.EncodeToString([]byte(key)),
		Value: base64.StdEncoding.EncodeToString([]byte(value)),
	}
}

func TestProcessEventsCollectsPayment(t *testing.T) {
	ix := &Indexer{}
	var record model.BlockRecord
	events := []comet.Event{{
		Type: "mabed.payments.v1.intent_created",
		Attributes: []comet.Attribute{
			attr("intent_id", "pi_1"),
			attr("payee", "mbd1payee"),
			attr("payer", ""),
			attr("amount", "2500umbd"),
			attr("order_id", "order-1"),
			attr("app_id", "app/mbd1/coffee"),
			attr("memo", "coffee"),
			attr("expires_at", "1700000000"),
		},
	}}
	ix.processEvents(&record, events, 10, "TX", 0, time.Unix(1_700_000_000, 0), true)
	if len(record.Payments) != 1 {
		t.Fatalf("payments = %d, want 1", len(record.Payments))
	}
	payment := record.Payments[0]
	if payment.Type != "payment.intent.created" || payment.ObjectID != "pi_1" {
		t.Fatalf("bad payment: %+v", payment)
	}
	if payment.AppID != "app/mbd1/coffee" {
		t.Fatalf("app id = %q", payment.AppID)
	}
	if len(record.Events) != 1 || record.Events[0].Type != "mabed.payments.v1.intent_created" {
		t.Fatalf("raw event not stored: %+v", record.Events)
	}
}

func TestProcessEventsSkipsPaymentsOnFailedTx(t *testing.T) {
	ix := &Indexer{}
	var record model.BlockRecord
	events := []comet.Event{{
		Type: "mabed.payments.v1.transfer",
		Attributes: []comet.Attribute{
			attr("sender", "mbd1a"), attr("recipient", "mbd1b"),
			attr("amount", "10umbd"), attr("order_id", "o1"),
		},
	}}
	ix.processEvents(&record, events, 1, "TX", 0, time.Now(), false)
	if len(record.Payments) != 0 {
		t.Fatalf("failed tx created payments: %+v", record.Payments)
	}
	if len(record.Transfers) != 0 {
		t.Fatalf("failed tx created transfers: %+v", record.Transfers)
	}
}

func TestBalanceDeltas(t *testing.T) {
	spent := model.Event{
		Type:   "coin_spent",
		Height: 7,
		Attributes: map[string]string{
			"spender": "mbd1a",
			"amount":  "10umbd,3factory/mbd1/x",
		},
	}
	deltas := balanceDeltas(spent)
	if len(deltas) != 2 || deltas[0].Amount != "-10" || deltas[1].Denom != "factory/mbd1/x" {
		t.Fatalf("unexpected spent deltas: %+v", deltas)
	}
	received := model.Event{
		Type:   "coin_received",
		Height: 7,
		Attributes: map[string]string{
			"receiver": "mbd1b",
			"amount":   "10umbd",
		},
	}
	deltas = balanceDeltas(received)
	if len(deltas) != 1 || deltas[0].Amount != "10" {
		t.Fatalf("unexpected received deltas: %+v", deltas)
	}
}

func TestTransferKey(t *testing.T) {
	key := transferKey(map[string]string{
		"sender": "mbd1a", "recipient": "mbd1b", "amount": "10umbd",
	})
	if key != "mbd1a|mbd1b|10umbd" {
		t.Fatalf("key = %q", key)
	}
	if transferKey(map[string]string{"sender": "mbd1a"}) != "" {
		t.Fatal("incomplete attributes produced a key")
	}
}
