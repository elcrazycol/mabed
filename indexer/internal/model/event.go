package model

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mabed/mabed/indexer/internal/comet"
)

// Event is a decoded ABCI event with stable identity.
type Event struct {
	ID         string
	Height     int64
	TxHash     string
	TxIndex    int
	Index      int
	Type       string
	Attributes map[string]string
	BlockTime  time.Time
}

// Mapped is a payment-domain projection of an ABCI event.
type Mapped struct {
	WebhookType string
	ObjectType  string
	ObjectID    string
	AppID       string
	Addresses   []string
	Data        map[string]any
}

// PaymentEventTypes maps chain events to the stable webhook names clients use.
var PaymentEventTypes = map[string]string{
	"mabed.payments.v1.transfer":         "payment.transfer",
	"mabed.payments.v1.intent_created":   "payment.intent.created",
	"mabed.payments.v1.intent_paid":      "payment.intent.paid",
	"mabed.payments.v1.intent_settled":   "payment.intent.settled",
	"mabed.payments.v1.intent_refunded":  "payment.intent.refunded",
	"mabed.payments.v1.intent_cancelled": "payment.intent.cancelled",
	"mabed.payments.v1.intent_expired":   "payment.intent.expired",
	"mabed.payments.v1.escrow_funded":    "payment.escrow.funded",
	"mabed.payments.v1.escrow_released":  "payment.escrow.released",
	"mabed.payments.v1.escrow_refunded":  "payment.escrow.refunded",
	"mabed.payments.v1.escrow_expired":   "payment.escrow.expired",
	"mabed.payments.v1.mandate_created":  "payment.mandate.created",
	"mabed.payments.v1.mandate_charged":  "payment.mandate.charged",
	"mabed.payments.v1.mandate_revoked":  "payment.mandate.revoked",
	"mabed.payments.v1.mandate_expired":  "payment.mandate.expired",
}

// EventID is deterministic so a replayed block cannot create a second
// delivery or a second row for the same event.
func EventID(height int64, txHash string, index int, eventType string, attrs map[string]string) string {
	canonical, _ := json.Marshal(attrs)
	sum := sha256.Sum256([]byte(fmt.Sprintf("%d|%s|%d|%s|%s", height, txHash, index, eventType, canonical)))
	return "evt_" + hex.EncodeToString(sum[:16])
}

// DecodeEvent converts a Comet event, base64-decoding attributes.
func DecodeEvent(raw comet.Event) map[string]string {
	attrs := make(map[string]string, len(raw.Attributes))
	for _, attr := range raw.Attributes {
		key := decode(attr.Key)
		value := decode(attr.Value)
		if key == "" {
			continue
		}
		if _, exists := attrs[key]; !exists {
			attrs[key] = value
		}
	}
	return attrs
}

func decode(value string) string {
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil || !utf8.Valid(decoded) {
		// Some ABCI attributes are already plain UTF-8 and only look like
		// base64. Keep the original string rather than writing binary to
		// PostgreSQL.
		return value
	}
	return string(decoded)
}

// MapPayment projects a chain event onto the public webhook model. The second
// return value is false for events that are not part of the payment domain.
func MapPayment(event Event) (Mapped, bool) {
	webhookType, ok := PaymentEventTypes[event.Type]
	if !ok {
		return Mapped{}, false
	}
	objectType, objectID := objectFor(webhookType, event.Attributes)
	data := make(map[string]any, len(event.Attributes)+4)
	for key, value := range event.Attributes {
		data[key] = value
	}
	data["height"] = event.Height
	data["tx_hash"] = event.TxHash
	data["block_time"] = event.BlockTime.UTC().Format(time.RFC3339)
	if amount := event.Attributes["amount"]; amount != "" {
		data["amount"] = amount
		if coins, ok := ParseCoins(amount); ok && len(coins) == 1 {
			data["denom"] = coins[0].Denom
		}
	}
	return Mapped{
		WebhookType: webhookType,
		ObjectType:  objectType,
		ObjectID:    objectID,
		AppID:       event.Attributes["app_id"],
		Addresses:   addressesFor(event.Attributes),
		Data:        data,
	}, true
}

func objectFor(webhookType string, attrs map[string]string) (kind, id string) {
	switch {
	case strings.HasPrefix(webhookType, "payment.intent."):
		return "intent", attrs["intent_id"]
	case strings.HasPrefix(webhookType, "payment.escrow."):
		return "escrow", attrs["escrow_id"]
	case strings.HasPrefix(webhookType, "payment.mandate."):
		return "mandate", attrs["mandate_id"]
	default:
		if orderID := attrs["order_id"]; orderID != "" {
			return "transfer", orderID
		}
		return "transfer", ""
	}
}

func addressesFor(attrs map[string]string) []string {
	keys := []string{"sender", "recipient", "payer", "payee", "owner"}
	seen := make(map[string]struct{}, len(keys))
	out := make([]string, 0, len(keys))
	for _, key := range keys {
		value := attrs[key]
		if value == "" {
			continue
		}
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

// Coin is a minimal coin representation used for balance bookkeeping.
type Coin struct {
	Denom  string
	Amount string
}

var coinPattern = regexp.MustCompile(`^([0-9]+)([a-zA-Z][a-zA-Z0-9/:._-]*)$`)

// ParseCoins parses the canonical bank event format, for example
// "2500umbd,7factory/mbd1.../bean".
func ParseCoins(value string) ([]Coin, bool) {
	parts := strings.Split(value, ",")
	out := make([]Coin, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		match := coinPattern.FindStringSubmatch(part)
		if match == nil {
			return nil, false
		}
		out = append(out, Coin{Amount: match[1], Denom: match[2]})
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, true
}

// PaymentEventSchema documents the payload shape for SDK users.
const PaymentEventSchema = `{
  "id": "evt_...",
  "type": "payment.intent.paid",
  "height": 123,
  "tx_hash": "ABC...",
  "block_time": "2026-12-05T12:00:00Z",
  "data": { "intent_id": "pi_...", "amount": "2500umbd", "app_id": "app/..." }
}`

// MatchEvent reports whether an event type fits at least one subscription
// pattern. Supported patterns: "*" and prefixes ending with ".*".
func MatchEvent(patterns []string, eventType string) bool {
	for _, pattern := range patterns {
		switch {
		case pattern == "*" || pattern == eventType:
			return true
		case len(pattern) > 2 && pattern[len(pattern)-2:] == ".*" &&
			len(eventType) >= len(pattern)-1 && eventType[:len(pattern)-1] == pattern[:len(pattern)-1]:
			return true
		}
	}
	return false
}
