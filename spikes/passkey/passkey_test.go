package passkey

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"testing"
)

func defaultOpts() VerifyOptions {
	return VerifyOptions{
		RPID:                    "mabed.xyz",
		Origin:                  "https://mabed.xyz",
		Challenge:               []byte("challenge-1234567890"),
		RequireUserVerification: true,
	}
}

type assertionParams struct {
	flags     byte
	signCount uint32
	typ       string
	cross     bool
}

func newAssertion(t *testing.T, opts VerifyOptions, p assertionParams) Assertion {
	t.Helper()

	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	rpIDHash := sha256.Sum256([]byte(opts.RPID))
	ad := make([]byte, MinAuthenticatorDataLen)
	copy(ad[:32], rpIDHash[:])
	ad[32] = p.flags
	binary.BigEndian.PutUint32(ad[33:37], p.signCount)

	cd := map[string]any{
		"type":        p.typ,
		"challenge":   base64.RawURLEncoding.EncodeToString(opts.Challenge),
		"origin":      opts.Origin,
		"crossOrigin": p.cross,
	}
	cdj, err := json.Marshal(cd)
	if err != nil {
		t.Fatal(err)
	}

	clientDataHash := sha256.Sum256(cdj)
	msg := append(append([]byte{}, ad...), clientDataHash[:]...)
	digest := sha256.Sum256(msg)

	sig, err := ecdsa.SignASN1(rand.Reader, priv, digest[:])
	if err != nil {
		t.Fatal(err)
	}

	return Assertion{
		PublicKey:         &priv.PublicKey,
		AuthenticatorData: ad,
		ClientDataJSON:    cdj,
		Signature:         sig,
	}
}

func TestVerifyAssertionHappyPath(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, signCount: 7, typ: "webauthn.get"})

	res, err := VerifyAssertion(a, opts)
	if err != nil {
		t.Fatalf("expected valid assertion, got %v", err)
	}
	if res.SignCount != 7 {
		t.Fatalf("sign count = %d, want 7", res.SignCount)
	}
	if !res.UserPresent || !res.UserVerified {
		t.Fatalf("flags not propagated: %+v", res)
	}
}

func TestRejectsWrongChallenge(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.get"})

	opts.Challenge = []byte("a different challenge")
	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrChallengeMismatch) {
		t.Fatalf("want ErrChallengeMismatch, got %v", err)
	}
}

func TestRejectsWrongOrigin(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.get"})

	opts.Origin = "https://evil.example"
	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrOriginMismatch) {
		t.Fatalf("want ErrOriginMismatch, got %v", err)
	}
}

func TestRejectsWrongRPID(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.get"})

	opts.RPID = "evil.example"
	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrRPIDMismatch) {
		t.Fatalf("want ErrRPIDMismatch, got %v", err)
	}
}

func TestRejectsUserNotPresent(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserVerified, typ: "webauthn.get"})

	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrUserNotPresent) {
		t.Fatalf("want ErrUserNotPresent, got %v", err)
	}
}

func TestRejectsMissingUserVerification(t *testing.T) {
	opts := defaultOpts()
	// User was present (a button was pressed) but no biometric/PIN check happened.
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent, typ: "webauthn.get"})

	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrUserNotPresent) {
		t.Fatalf("want ErrUserNotPresent, got %v", err)
	}
}

func TestRejectsWrongCeremony(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.create"})

	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrWrongType) {
		t.Fatalf("want ErrWrongType, got %v", err)
	}
}

func TestRejectsCrossOrigin(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.get", cross: true})

	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrOriginMismatch) {
		t.Fatalf("want ErrOriginMismatch, got %v", err)
	}
}

func TestRejectsTamperedSignature(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.get"})

	// Flip the last byte of the signature. It must never verify.
	a.Signature[len(a.Signature)-1] ^= 0xff
	if _, err := VerifyAssertion(a, opts); err == nil {
		t.Fatal("tampered signature accepted")
	}
}

func TestRejectsShortAuthenticatorData(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.get"})
	a.AuthenticatorData = a.AuthenticatorData[:20]

	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrAuthenticatorData) {
		t.Fatalf("want ErrAuthenticatorData, got %v", err)
	}
}

func TestRejectsWrongCurve(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.get"})

	priv, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	a.PublicKey = &priv.PublicKey
	if _, err := VerifyAssertion(a, opts); !errors.Is(err, ErrPublicKey) {
		t.Fatalf("want ErrPublicKey, got %v", err)
	}
}

func TestAcceptsRawSignature(t *testing.T) {
	opts := defaultOpts()
	a := newAssertion(t, opts, assertionParams{flags: flagUserPresent | flagUserVerified, typ: "webauthn.get"})

	// Re-sign in raw r||s form, which some native stacks produce.
	raw, err := derToRaw(a.Signature)
	if err != nil {
		t.Fatal(err)
	}
	a.Signature = raw

	if _, err := VerifyAssertion(a, opts); err != nil {
		t.Fatalf("raw signature rejected: %v", err)
	}
}

func TestNormalisesDefaultPort(t *testing.T) {
	if !sameOrigin("https://mabed.xyz:443", "https://mabed.xyz") {
		t.Fatal("default https port should be normalised")
	}
	if sameOrigin("https://mabed.xyz:8443", "https://mabed.xyz") {
		t.Fatal("non-default port must stay significant")
	}
	if sameOrigin("http://mabed.xyz", "https://mabed.xyz") {
		t.Fatal("scheme must stay significant")
	}
}

// derToRaw converts a DER ECDSA signature into the fixed 64-byte r||s form.
// Only used by tests to exercise the raw path.
func derToRaw(der []byte) ([]byte, error) {
	r, s, err := parseSignature(der)
	if err != nil {
		return nil, err
	}
	out := make([]byte, RawSignatureLen)
	r.FillBytes(out[:32])
	s.FillBytes(out[32:])
	return out, nil
}
