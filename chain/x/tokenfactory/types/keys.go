package types

const (
	ModuleName = "tokenfactory"
	// StoreKey is prefixed to avoid collisions with existing SDK store names.
	StoreKey  = "mabed_tokenfactory"
	RouterKey = ModuleName

	// DenomPrefix is the canonical prefix of app-issued tokens.
	DenomPrefix = "factory/"
	// MaxDenomLength is the bank's hard limit for a denom string.
	MaxDenomLength = 128
	// MaxDecimals bounds the display exponent.
	MaxDecimals = 18
)

var (
	DenomInfoPrefix    = []byte{0x01}
	CreatorIndexPrefix = []byte{0x02}
	FreezePrefix       = []byte{0x03}
	ParamsKey          = []byte{0x04}
)
