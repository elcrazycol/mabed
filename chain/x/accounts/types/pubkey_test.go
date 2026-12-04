package types

import (
	"bytes"
	"testing"

	"github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	btcec "github.com/decred/dcrd/dcrec/secp256k1/v4"
)

func TestParseSecp256k1PubKey(t *testing.T) {
	priv := secp256k1.GenPrivKey()
	pub := priv.PubKey()

	parsed, err := ParseSecp256k1PubKey(pub.Bytes())
	if err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if !bytes.Equal(parsed.Bytes(), pub.Bytes()) {
		t.Fatal("parse round-trip changed the key")
	}

	if _, err := ParseSecp256k1PubKey([]byte{1, 2, 3}); err == nil {
		t.Fatal("short key accepted")
	}

	// 33 bytes that are not a curve point.
	bad := make([]byte, 33)
	bad[0] = 0x02
	for i := 1; i < len(bad); i++ {
		bad[i] = 0xff
	}
	if _, err := ParseSecp256k1PubKey(bad); err == nil {
		t.Fatal("off-curve key accepted")
	}
	if _, err := btcec.ParsePubKey(bad); err == nil {
		t.Fatal("test fixture is unexpectedly a valid point")
	}
}

func TestAddressMatchesCanonicalDerivation(t *testing.T) {
	priv := secp256k1.GenPrivKey()
	pub := priv.PubKey().(*secp256k1.PubKey)
	got := AddressFromPubKey(pub)
	if !bytes.Equal(got, pub.Address()) {
		t.Fatalf("address %x does not match canonical %x", got, pub.Address())
	}
}

func TestRecoverySignBytesAreDomainSeparated(t *testing.T) {
	account := make([]byte, 20)
	account[0] = 1
	newKey := make([]byte, 33)
	newKey[0] = 2
	id := []byte("0123456789abcdef")

	base := RecoverySignBytes(account, newKey, id)
	if !bytes.Equal(base, RecoverySignBytes(account, newKey, id)) {
		t.Fatal("sign bytes are not deterministic")
	}

	otherAccount := append([]byte{}, account...)
	otherAccount[0] = 9
	if bytes.Equal(base, RecoverySignBytes(otherAccount, newKey, id)) {
		t.Fatal("account is not covered by the signature")
	}
	otherKey := append([]byte{}, newKey...)
	otherKey[0] = 3
	if bytes.Equal(base, RecoverySignBytes(account, otherKey, id)) {
		t.Fatal("new key is not covered by the signature")
	}
	otherID := append([]byte{}, id...)
	otherID[0] = 'x'
	if bytes.Equal(base, RecoverySignBytes(account, newKey, otherID)) {
		t.Fatal("recovery id is not covered by the signature")
	}
}

func TestGuardiansValidation(t *testing.T) {
	priv := secp256k1.GenPrivKey()
	pub := priv.PubKey().Bytes()

	valid := Guardians{Keys: [][]byte{pub}, Threshold: 1, TimelockSeconds: 3600}
	if err := valid.Validate(5); err != nil {
		t.Fatalf("valid policy rejected: %v", err)
	}

	tooMany := Guardians{Keys: [][]byte{pub, pub}, Threshold: 1}
	if err := tooMany.Validate(1); err == nil {
		t.Fatal("guardian count above the limit accepted")
	}

	badThreshold := Guardians{Keys: [][]byte{pub}, Threshold: 2}
	if err := badThreshold.Validate(5); err == nil {
		t.Fatal("threshold above the number of guardians accepted")
	}

	dup := Guardians{Keys: [][]byte{pub, pub}, Threshold: 1}
	if err := dup.Validate(5); err == nil {
		t.Fatal("duplicate guardian accepted")
	}

	emptyWithThreshold := Guardians{Threshold: 1}
	if err := emptyWithThreshold.Validate(5); err == nil {
		t.Fatal("threshold without guardians accepted")
	}
}
