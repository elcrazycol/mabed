package model

import (
	"testing"
	"time"

	"github.com/mabed/mabed/indexer/internal/comet"
)

func TestParseCoinList(t *testing.T) {
	coins, ok := ParseCoins("2500umbd,7factory/mbd1abc/bean")
	if !ok || len(coins) != 2 {
		t.Fatalf("unexpected parse: %v %v", coins, ok)
	}
	if coins[0].Denom != "umbd" || coins[0].Amount != "2500" {
		t.Fatalf("bad first coin: %+v", coins[0])
	}
	if coins[1].Denom != "factory/mbd1abc/bean" || coins[1].Amount != "7" {
		t.Fatalf("bad second coin: %+v", coins[1])
	}
	for _, bad := range []string{"", "0", "1.5umbd", "umbd", "1 umbd"} {
		if _, ok := ParseCoins(bad); ok {
			t.Fatalf("%q accepted", bad)
		}
	}
}

func TestDecodeEventHandlesBase64(t *testing.T) {
	raw := comet.Event{
		Type: "transfer",
		Attributes: []comet.Attribute{
			{Key: "c2VuZGVy", Value: "bWJkMWFiYw=="},
			{Key: "cmVjaXBpZW50", Value: "bWJkMWRlZg=="},
		},
	}
	attrs := DecodeEvent(raw)
	if attrs["sender"] != "mbd1abc" || attrs["recipient"] != "mbd1def" {
		t.Fatalf("unexpected attrs: %v", attrs)
	}
}

func TestMapPaymentIntent(t *testing.T) {
	event := Event{
		Height:    10,
		TxHash:    "ABC",
		Type:      "mabed.payments.v1.intent_paid",
		BlockTime: time.Unix(1_700_000_000, 0),
		Attributes: map[string]string{
			"intent_id": "pi_1",
			"payer":     "mbd1payer",
			"payee":     "mbd1payee",
			"amount":    "2500umbd",
			"app_id":    "app/mbd1/coffee",
			"height":    "10",
		},
	}
	mapped, ok := MapPayment(event)
	if !ok {
		t.Fatal("payment event not mapped")
	}
	if mapped.WebhookType != "payment.intent.paid" || mapped.ObjectType != "intent" || mapped.ObjectID != "pi_1" {
		t.Fatalf("bad mapping: %+v", mapped)
	}
	if mapped.AppID != "app/mbd1/coffee" {
		t.Fatalf("bad app: %s", mapped.AppID)
	}
	if len(mapped.Addresses) != 2 {
		t.Fatalf("bad addresses: %v", mapped.Addresses)
	}
	if mapped.Data["denom"] != "umbd" {
		t.Fatalf("denom not derived: %v", mapped.Data)
	}
}

func TestEventIDStable(t *testing.T) {
	attrs := map[string]string{"a": "1", "b": "2"}
	first := EventID(1, "TX", 0, "transfer", attrs)
	second := EventID(1, "TX", 0, "transfer", attrs)
	if first != second {
		t.Fatal("event id is not deterministic")
	}
	if first == EventID(2, "TX", 0, "transfer", attrs) {
		t.Fatal("height does not change the id")
	}
}
