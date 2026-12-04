package types

import (
	"encoding/binary"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	sdk "github.com/cosmos/cosmos-sdk/types"
	btcec "github.com/decred/dcrd/dcrec/secp256k1/v4"
)

// recoveryDomain separates recovery signatures from any other signature the
// same key may produce.
var recoveryDomain = []byte("mabed/accounts/v1/recovery")

// ParseSecp256k1PubKey validates a compressed secp256k1 public key.
func ParseSecp256k1PubKey(bz []byte) (*secp256k1.PubKey, error) {
	if len(bz) != Secp256k1PubKeyLen {
		return nil, ErrInvalidPubKey.Wrapf("expected %d bytes, got %d", Secp256k1PubKeyLen, len(bz))
	}
	// ParsePubKey rejects points that are not on the curve.
	if _, err := btcec.ParsePubKey(bz); err != nil {
		return nil, ErrInvalidPubKey.Wrap(err.Error())
	}
	key := make([]byte, Secp256k1PubKeyLen)
	copy(key, bz)
	return &secp256k1.PubKey{Key: key}, nil
}

// AddressFromPubKey derives the account address from a public key. It matches
// the standard Cosmos derivation, so x/auth and x/accounts agree on addresses.
func AddressFromPubKey(pk *secp256k1.PubKey) sdk.AccAddress {
	// Cosmos derives secp256k1 addresses as RIPEMD160(SHA256(pubkey)),
	// not SHA256[:20]. pk.Address() implements the canonical derivation.
	return sdk.AccAddress(pk.Address())
}

// RecoverySignBytes is the canonical message a guardian signs to approve a
// recovery. Every field is length-prefixed to avoid ambiguity.
func RecoverySignBytes(account sdk.AccAddress, newPubKey, recoveryID []byte) []byte {
	out := make([]byte, 0, len(recoveryDomain)+4*(3+len(account)+len(newPubKey)+len(recoveryID)))
	out = append(out, recoveryDomain...)
	out = appendField(out, account)
	out = appendField(out, newPubKey)
	out = appendField(out, recoveryID)
	return out
}

func appendField(dst, field []byte) []byte {
	var l [4]byte
	binary.BigEndian.PutUint32(l[:], uint32(len(field)))
	dst = append(dst, l[:]...)
	return append(dst, field...)
}
