package types

const (
	ModuleName = "apps"
	// StoreKey is prefixed to avoid collisions with existing SDK store names.
	StoreKey  = "mabed_apps"
	RouterKey = ModuleName

	// AppIDPrefix is the prefix of an app id.
	AppIDPrefix = "app/"
	// MaxAppIDLength bounds the id stored in tokens and collections.
	MaxAppIDLength = 128
)

var (
	AppPrefix        = []byte{0x01}
	OwnerIndexPrefix = []byte{0x02}
	ParamsKey        = []byte{0x03}
)
