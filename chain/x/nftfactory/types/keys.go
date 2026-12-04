package types

const (
	ModuleName = "nftfactory"
	// StoreKey is prefixed to avoid collisions with existing SDK store names.
	StoreKey  = "mabed_nftfactory"
	RouterKey = ModuleName

	// ClassPrefix is the prefix of app-issued NFT collection ids.
	ClassPrefix = "class/"
	// MaxClassIDLength bounds the collection id.
	MaxClassIDLength = 128
)

var (
	ClassInfoPrefix    = []byte{0x01}
	CreatorIndexPrefix = []byte{0x02}
	ParamsKey          = []byte{0x03}
	NFTPrefix          = []byte{0x04}
	OwnerIndexPrefix   = []byte{0x05}
)
