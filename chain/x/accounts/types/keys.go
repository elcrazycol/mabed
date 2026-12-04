package types

const (
	// ModuleName is the name of the accounts module.
	ModuleName = "accounts"
	// StoreKey is the primary store key.
	StoreKey = "mabed_accounts"
	// RouterKey is the message route.
	RouterKey = ModuleName
	// QuerierRoute is the legacy querier route.
	QuerierRoute = ModuleName
)

// Store prefixes. Kept as single-byte prefixes so keys stay short.
var (
	AccountPrefix     = []byte{0x01}
	PubkeyIndexPrefix = []byte{0x02}
	RecoveryPrefix    = []byte{0x03}
	ParamsKey         = []byte{0x04}
)

// MinRecoveryIDLen and MaxRecoveryIDLen bound the client-supplied recovery id.
const (
	MinRecoveryIDLen = 16
	MaxRecoveryIDLen = 32
	// DefaultTimelockSeconds is used when a caller does not set a timelock.
	DefaultTimelockSeconds uint64 = 48 * 60 * 60
	// Secp256k1PubKeyLen is the length of a compressed secp256k1 public key.
	Secp256k1PubKeyLen = 33
	// LogicVersionV1 is the current account logic version.
	LogicVersionV1 uint32 = 1
)
