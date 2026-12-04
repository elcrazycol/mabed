// Package passkey implements the part of WebAuthn that a chain has to verify:
// an assertion produced by a platform authenticator (Face ID / Touch ID /
// Android biometrics) using an ES256 (P-256) credential.
//
// This is a spike, but it is written the way the production verifier must be:
//
//   - every input is bounded, because all of this runs inside consensus and a
//     malformed assertion must cost a fixed, small amount of work;
//   - no JSON is re-serialised: bytes are parsed as-is, since the signature
//     covers the exact clientDataJSON the browser produced;
//   - replay protection (sign counter, credential id, nonce) is deliberately
//     left to the caller, because it is stateful and chain-specific.
//
// The signed message is:
//
//	sha256(authenticatorData || sha256(clientDataJSON))
//
// and the signature over it is an ECDSA signature on P-256, DER-encoded per the
// WebAuthn spec (raw r||s is accepted too, as many mobile stacks emit it).
package passkey

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/url"
	"strings"
)

// Limits keep verification cost fixed.
const (
	MinAuthenticatorDataLen = 37
	MaxAuthenticatorDataLen = 1024
	MaxClientDataJSONLen    = 4096
	MaxSignatureLen         = 80 // DER for P-256 is at most 72 bytes; leave slack
	RawSignatureLen         = 64
)

// Authenticator flags (WebAuthn §6.1).
const (
	flagUserPresent  = 0x01
	flagUserVerified = 0x04
	flagAttestedData = 0x40
	flagExtension    = 0x80
)

var (
	ErrAuthenticatorData = errors.New("passkey: malformed authenticator data")
	ErrRPIDMismatch      = errors.New("passkey: relying party id mismatch")
	ErrUserNotPresent    = errors.New("passkey: user presence flag is not set")
	ErrClientData        = errors.New("passkey: malformed client data")
	ErrWrongType         = errors.New("passkey: client data is not a webauthn.get assertion")
	ErrChallengeMismatch = errors.New("passkey: challenge mismatch")
	ErrOriginMismatch    = errors.New("passkey: origin mismatch")
	ErrSignature         = errors.New("passkey: invalid signature")
	ErrPublicKey         = errors.New("passkey: invalid P-256 public key")
)

// Assertion is everything a browser hands to the backend during a login.
type Assertion struct {
	// PublicKey is the credential public key registered earlier.
	PublicKey *ecdsa.PublicKey
	// AuthenticatorData is the raw authenticatorData bytes.
	AuthenticatorData []byte
	// ClientDataJSON is the raw clientDataJSON bytes.
	ClientDataJSON []byte
	// Signature is the raw signature (DER or 64-byte r||s).
	Signature []byte
}

// VerifyOptions is the server-side policy for this assertion.
type VerifyOptions struct {
	// RPID is the effective domain the credential is bound to, e.g. "mabed.xyz".
	RPID string
	// Origin is the exact origin that produced the assertion,
	// e.g. "https://mabed.xyz". Compared after normalisation.
	Origin string
	// Challenge is the random value the server issued for this login.
	Challenge []byte
	// RequireUserVerification rejects assertions where the authenticator did
	// not verify the user (biometric/PIN). For a wallet this should be true.
	RequireUserVerification bool
}

// Result is the verified, chain-relevant part of an assertion.
type Result struct {
	SignCount    uint32
	UserPresent  bool
	UserVerified bool
	// HasAttestedData tells the caller the assertion carried credential data.
	HasAttestedData bool
}

type clientData struct {
	Type        string `json:"type"`
	Challenge   string `json:"challenge"`
	Origin      string `json:"origin"`
	CrossOrigin bool   `json:"crossOrigin"`
}

// VerifyAssertion validates a WebAuthn assertion. It does not check the sign
// counter against stored state; the caller must do that to prevent replay.
func VerifyAssertion(a Assertion, opts VerifyOptions) (*Result, error) {
	if a.PublicKey == nil || a.PublicKey.Curve != elliptic.P256() {
		return nil, ErrPublicKey
	}
	if a.PublicKey.X == nil || a.PublicKey.Y == nil ||
		!a.PublicKey.Curve.IsOnCurve(a.PublicKey.X, a.PublicKey.Y) {
		return nil, ErrPublicKey
	}

	if len(a.AuthenticatorData) < MinAuthenticatorDataLen ||
		len(a.AuthenticatorData) > MaxAuthenticatorDataLen {
		return nil, ErrAuthenticatorData
	}
	if len(a.ClientDataJSON) == 0 || len(a.ClientDataJSON) > MaxClientDataJSONLen {
		return nil, ErrClientData
	}
	if len(a.Signature) == 0 || len(a.Signature) > MaxSignatureLen {
		return nil, ErrSignature
	}

	// 1. The credential is bound to a relying party id.
	rpIDHash := sha256.Sum256([]byte(opts.RPID))
	if subtle.ConstantTimeCompare(a.AuthenticatorData[:32], rpIDHash[:]) != 1 {
		return nil, ErrRPIDMismatch
	}

	// 2. Flags and sign counter.
	flags := a.AuthenticatorData[32]
	if flags&flagUserPresent == 0 {
		return nil, ErrUserNotPresent
	}
	userVerified := flags&flagUserVerified != 0
	if opts.RequireUserVerification && !userVerified {
		return nil, ErrUserNotPresent
	}
	signCount := binary.BigEndian.Uint32(a.AuthenticatorData[33:37])

	// 3. clientDataJSON must describe this exact ceremony.
	var cd clientData
	if err := json.Unmarshal(a.ClientDataJSON, &cd); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrClientData, err)
	}
	if cd.Type != "webauthn.get" {
		return nil, ErrWrongType
	}
	if cd.CrossOrigin {
		return nil, ErrOriginMismatch
	}

	challenge, err := base64.RawURLEncoding.DecodeString(cd.Challenge)
	if err != nil {
		return nil, fmt.Errorf("%w: bad base64url challenge", ErrClientData)
	}
	if subtle.ConstantTimeCompare(challenge, opts.Challenge) != 1 {
		return nil, ErrChallengeMismatch
	}

	if !sameOrigin(cd.Origin, opts.Origin) {
		return nil, ErrOriginMismatch
	}

	// 4. signature over authenticatorData || sha256(clientDataJSON).
	clientDataHash := sha256.Sum256(a.ClientDataJSON)
	msg := make([]byte, 0, len(a.AuthenticatorData)+len(clientDataHash))
	msg = append(msg, a.AuthenticatorData...)
	msg = append(msg, clientDataHash[:]...)
	digest := sha256.Sum256(msg)

	r, s, err := parseSignature(a.Signature)
	if err != nil {
		return nil, err
	}
	if !ecdsa.Verify(a.PublicKey, digest[:], r, s) {
		return nil, ErrSignature
	}

	return &Result{
		SignCount:       signCount,
		UserPresent:     true,
		UserVerified:    userVerified,
		HasAttestedData: flags&flagAttestedData != 0,
	}, nil
}

func parseSignature(sig []byte) (*big.Int, *big.Int, error) {
	if len(sig) == RawSignatureLen {
		r := new(big.Int).SetBytes(sig[:32])
		s := new(big.Int).SetBytes(sig[32:])
		if r.Sign() == 0 || s.Sign() == 0 {
			return nil, nil, ErrSignature
		}
		return r, s, nil
	}

	var parsed struct {
		R, S *big.Int
	}
	rest, err := asn1.Unmarshal(sig, &parsed)
	if err != nil || len(rest) != 0 || parsed.R == nil || parsed.S == nil {
		return nil, nil, ErrSignature
	}
	if parsed.R.Sign() <= 0 || parsed.S.Sign() <= 0 {
		return nil, nil, ErrSignature
	}
	// P-256 order is 32 bytes; anything larger is invalid and a DoS smell.
	if parsed.R.BitLen() > 256 || parsed.S.BitLen() > 256 {
		return nil, nil, ErrSignature
	}
	return parsed.R, parsed.S, nil
}

// sameOrigin compares origins after normalising the default port and case, but
// keeps scheme, host and non-default port significant.
func sameOrigin(got, want string) bool {
	return normaliseOrigin(got) == normaliseOrigin(want)
}

func normaliseOrigin(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return strings.ToLower(raw)
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	port := u.Port()
	if (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
		port = ""
	}
	if port == "" {
		return scheme + "://" + host
	}
	return scheme + "://" + host + ":" + port
}
