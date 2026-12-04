package types

const (
	ModuleName = "payments"
	StoreKey   = "mabed_payments"
	RouterKey  = ModuleName
)

var (
	OrderPrefix = []byte{0x01}
	ParamsKey   = []byte{0x02}
)

const (
	// DefaultMaxMemoBytes keeps payment metadata small enough that it cannot be
	// used to bloat state.
	DefaultMaxMemoBytes uint32 = 256
	// MaxOrderIDLen bounds the idempotency key.
	MaxOrderIDLen = 64
)
