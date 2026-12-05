package types

import (
	"crypto/sha256"
	"encoding/hex"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

const (
	ModuleName = "payments"
	StoreKey   = "mabed_payments"
	RouterKey  = ModuleName
)

var (
	OrderPrefix = []byte{0x01}
	ParamsKey   = []byte{0x02}

	IntentPrefix       = []byte{0x10}
	IntentPayeeIndex   = []byte{0x11}
	IntentPayerIndex   = []byte{0x12}
	IntentExpiryIndex  = []byte{0x13}
	EscrowPrefix       = []byte{0x20}
	EscrowPayerIndex   = []byte{0x21}
	EscrowPayeeIndex   = []byte{0x22}
	EscrowExpiryIndex  = []byte{0x23}
	MandatePrefix      = []byte{0x30}
	MandateOwnerIndex  = []byte{0x31}
	MandatePayeeIndex  = []byte{0x32}
	MandateExpiryIndex = []byte{0x33}
	ChargePrefix       = []byte{0x34}
)

const (
	// DefaultMaxMemoBytes keeps payment metadata small enough that it cannot be
	// used to bloat state.
	DefaultMaxMemoBytes uint32 = 256
	// DefaultMaxMetadataBytes bounds the JSON blob attached to an intent.
	DefaultMaxMetadataBytes uint32 = 512
	// MaxOrderIDLen bounds the idempotency key.
	MaxOrderIDLen = 64
	// MaxReasonBytes bounds a refund reason stored in events.
	MaxReasonBytes = 256

	MinTTLSeconds uint64 = 60
	MaxTTLSeconds uint64 = 90 * 24 * 60 * 60

	MinMandatePeriodSeconds uint64 = 60
	MaxMandatePeriodSeconds uint64 = 366 * 24 * 60 * 60

	// idBytes keeps ids readable: 16 bytes of a hash is plenty at this scale.
	idBytes = 16
)

// shortID derives a stable, readable identifier from the parts that make the
// request unique. A retried create returns the same id instead of a duplicate.
func shortID(prefix string, parts ...[]byte) string {
	h := sha256.New()
	for i, part := range parts {
		if i > 0 {
			h.Write([]byte{0x00})
		}
		h.Write(part)
	}
	sum := h.Sum(nil)
	return prefix + hex.EncodeToString(sum[:idBytes])
}

// IntentID is deterministic per (payee, order id).
func IntentID(payee sdk.AccAddress, orderID string) string {
	return shortID("pi_", payee, []byte(orderID))
}

// EscrowID is deterministic per (payer, order id).
func EscrowID(payer sdk.AccAddress, orderID string) string {
	return shortID("es_", payer, []byte(orderID))
}

// MandateID is deterministic per (owner, order id).
func MandateID(owner sdk.AccAddress, orderID string) string {
	return shortID("mn_", owner, []byte(orderID))
}
