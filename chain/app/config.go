package app

import (
	"sync"

	sdk "github.com/cosmos/cosmos-sdk/types"
)

// Bech32 prefixes for Mabed. Keep them short and pronounceable: users will see
// them only in raw addresses, wallets render @nicknames instead.
const (
	Bech32MainPrefix = "mbd"

	Bech32PrefixAccAddr  = Bech32MainPrefix
	Bech32PrefixAccPub   = Bech32MainPrefix + "pub"
	Bech32PrefixValAddr  = Bech32MainPrefix + "valoper"
	Bech32PrefixValPub   = Bech32MainPrefix + "valoperpub"
	Bech32PrefixConsAddr = Bech32MainPrefix + "valcons"
	Bech32PrefixConsPub  = Bech32MainPrefix + "valconspub"
)

var setPrefixesOnce sync.Once

// SetBech32Prefixes configures the global SDK address configuration. It is
// idempotent and must run before sdk.GetConfig().Seal().
func SetBech32Prefixes() {
	setPrefixesOnce.Do(func() {
		cfg := sdk.GetConfig()
		cfg.SetBech32PrefixForAccount(Bech32PrefixAccAddr, Bech32PrefixAccPub)
		cfg.SetBech32PrefixForValidator(Bech32PrefixValAddr, Bech32PrefixValPub)
		cfg.SetBech32PrefixForConsensusNode(Bech32PrefixConsAddr, Bech32PrefixConsPub)
	})
}
