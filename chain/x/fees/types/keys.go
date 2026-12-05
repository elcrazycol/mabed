package types

const (
	ModuleName = "fees"
	StoreKey   = "mabed_fees"
	RouterKey  = ModuleName
	// BaseDenom is the internal unit of account. Its price is always 1.
	BaseDenom = "umbd"
)

var (
	ParamsKey      = []byte{0x01}
	ProposalPrefix = []byte{0x02}
)

// DefaultMaxFeeUmbd is 0.01 mbd at 1 mbd = 1 unit of account, with 6 decimals.
const DefaultMaxFeeUmbd = "10000"
