package types

const (
	ModuleName = "names"
	// StoreKey is prefixed to avoid collisions with existing SDK store names.
	StoreKey  = "mabed_names"
	RouterKey = ModuleName

	// BaseDenom is the native fee denomination.
	BaseDenom = "umbd"
)

var (
	NamePrefix  = []byte{0x01}
	OwnerPrefix = []byte{0x02}
	ParamsKey   = []byte{0x03}
)
