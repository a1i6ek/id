// Package attest checks that a request comes from a genuine copy of an app
// on a genuine device: Apple's App Attest and Google's Play Integrity. It
// knows nothing of the server: it is handed the app's identities and keys,
// and says what it proved.
package attest

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/asn1"
	"encoding/binary"
	"errors"
	"fmt"
	"time"

	"github.com/fxamacker/cbor/v2"
)

// ErrInvalid is any attestation or assertion that does not prove what it
// claims. Its message says why, for the log; the caller is told only that
// it failed.
var ErrInvalid = errors.New("attestation invalid")

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalid, fmt.Sprintf(format, args...))
}

//go:embed apple_app_attestation_root_ca.pem
var appleRootPEM []byte

// AppleRoots holds Apple's App Attestation Root CA, which every App Attest
// key's certificate chains to.
func AppleRoots() *x509.CertPool {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(appleRootPEM) {
		panic("attest: Apple's root certificate does not parse")
	}
	return pool
}

// appleNonceOID is the extension of the key's certificate carrying the
// nonce Apple attested: SHA-256 of the authenticator data and the client
// data hash.
var appleNonceOID = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 8, 2}

type appleNonceExtension struct {
	Nonce []byte `asn1:"tag:1,explicit"`
}

var (
	appleProduction  = append([]byte("appattest"), make([]byte, 7)...)
	appleDevelopment = []byte("appattestdevelop")
)

// Apple checks App Attest attestations and assertions against its roots.
type Apple struct {
	Roots *x509.CertPool
	Now   func() time.Time
}

// AppleKey is an App Attest key an attestation proved: made in the Secure
// Enclave of a genuine device, by one of the app's builds.
type AppleKey struct {
	// KeyID is SHA-256 of the public key, as the app names it.
	KeyID     []byte
	PublicKey *ecdsa.PublicKey
	// AppID is the team ID and bundle ID it was attested for.
	AppID string
	// Development: made by a development build, which Apple attests in a
	// separate environment.
	Development bool
}

type appleAttestation struct {
	Format    string `cbor:"fmt"`
	Statement struct {
		Certificates [][]byte `cbor:"x5c"`
		Receipt      []byte   `cbor:"receipt"`
	} `cbor:"attStmt"`
	AuthData []byte `cbor:"authData"`
}

// authData is WebAuthn's authenticator data as App Attest writes it.
type authData struct {
	rpIDHash     []byte
	counter      uint32
	aaguid       []byte
	credentialID []byte
}

func parseAuthData(raw []byte, attested bool) (authData, error) {
	if len(raw) < 37 {
		return authData{}, invalid("authenticator data is %d bytes", len(raw))
	}
	data := authData{rpIDHash: raw[:32], counter: binary.BigEndian.Uint32(raw[33:37])}
	if !attested {
		return data, nil
	}

	if len(raw) < 55 {
		return authData{}, invalid("authenticator data has no attested key")
	}
	data.aaguid = raw[37:53]
	length := int(binary.BigEndian.Uint16(raw[53:55]))
	if len(raw) < 55+length {
		return authData{}, invalid("the key's id runs past the authenticator data")
	}
	data.credentialID = raw[55 : 55+length]

	return data, nil
}

// VerifyAttestation checks an App Attest attestation (Apple's steps, in
// order): the key's certificate chains to Apple's root, attests this nonce,
// is the key named, and was made for one of appIDs, never used, in the
// production environment unless development is allowed.
func (a Apple) VerifyAttestation(object, keyID, clientDataHash []byte, appIDs []string, allowDevelopment bool) (*AppleKey, error) {
	var att appleAttestation
	if err := cbor.Unmarshal(object, &att); err != nil {
		return nil, invalid("not CBOR: %v", err)
	}
	if att.Format != "apple-appattest" {
		return nil, invalid("format %q", att.Format)
	}
	if len(att.Statement.Certificates) < 2 {
		return nil, invalid("%d certificates", len(att.Statement.Certificates))
	}

	leaf, err := x509.ParseCertificate(att.Statement.Certificates[0])
	if err != nil {
		return nil, invalid("the key's certificate: %v", err)
	}
	intermediates := x509.NewCertPool()
	for _, raw := range att.Statement.Certificates[1:] {
		certificate, err := x509.ParseCertificate(raw)
		if err != nil {
			return nil, invalid("an intermediate certificate: %v", err)
		}
		intermediates.AddCert(certificate)
	}
	if _, err := leaf.Verify(x509.VerifyOptions{
		Roots:         a.Roots,
		Intermediates: intermediates,
		CurrentTime:   a.Now(),
		KeyUsages:     []x509.ExtKeyUsage{x509.ExtKeyUsageAny},
	}); err != nil {
		return nil, invalid("the chain: %v", err)
	}

	nonce := sha256.Sum256(append(append([]byte{}, att.AuthData...), clientDataHash...))
	if !bytes.Equal(certifiedNonce(leaf), nonce[:]) {
		return nil, invalid("the certificate attests another nonce")
	}

	public, ok := leaf.PublicKey.(*ecdsa.PublicKey)
	if !ok || public.Curve != elliptic.P256() {
		return nil, invalid("the key is not P-256")
	}
	point, err := public.Bytes()
	if err != nil {
		return nil, invalid("the key: %v", err)
	}
	if id := sha256.Sum256(point); !bytes.Equal(id[:], keyID) {
		return nil, invalid("the certificate is for another key")
	}

	data, err := parseAuthData(att.AuthData, true)
	if err != nil {
		return nil, err
	}
	appID, ok := matchAppID(data.rpIDHash, appIDs)
	if !ok {
		return nil, invalid("made for an app this application does not list")
	}
	if data.counter != 0 {
		return nil, invalid("the key has been used")
	}

	development := false
	switch {
	case bytes.Equal(data.aaguid, appleProduction):
	case bytes.Equal(data.aaguid, appleDevelopment):
		development = true
		if !allowDevelopment {
			return nil, invalid("a development build, which this application does not accept")
		}
	default:
		return nil, invalid("an unknown environment")
	}
	if !bytes.Equal(data.credentialID, keyID) {
		return nil, invalid("the authenticator data names another key")
	}

	return &AppleKey{KeyID: keyID, PublicKey: public, AppID: appID, Development: development}, nil
}

func certifiedNonce(leaf *x509.Certificate) []byte {
	for _, extension := range leaf.Extensions {
		if !extension.Id.Equal(appleNonceOID) {
			continue
		}
		var decoded appleNonceExtension
		if rest, err := asn1.Unmarshal(extension.Value, &decoded); err != nil || len(rest) > 0 {
			return nil
		}
		return decoded.Nonce
	}
	return nil
}

func matchAppID(rpIDHash []byte, appIDs []string) (string, bool) {
	for _, appID := range appIDs {
		if hash := sha256.Sum256([]byte(appID)); bytes.Equal(hash[:], rpIDHash) {
			return appID, true
		}
	}
	return "", false
}

type appleAssertion struct {
	Signature         []byte `cbor:"signature"`
	AuthenticatorData []byte `cbor:"authenticatorData"`
}

// VerifyAssertion checks an App Attest assertion made with an attested key:
// signed over this client data, for its app, with a counter past the last
// one seen. It answers the new counter, which the caller keeps.
func (a Apple) VerifyAssertion(object, clientDataHash []byte, key *ecdsa.PublicKey, appID string, lastCounter uint32) (uint32, error) {
	var assertion appleAssertion
	if err := cbor.Unmarshal(object, &assertion); err != nil {
		return 0, invalid("not CBOR: %v", err)
	}

	nonce := sha256.Sum256(append(append([]byte{}, assertion.AuthenticatorData...), clientDataHash...))
	if !ecdsa.VerifyASN1(key, nonce[:], assertion.Signature) {
		return 0, invalid("the signature")
	}

	data, err := parseAuthData(assertion.AuthenticatorData, false)
	if err != nil {
		return 0, err
	}
	if hash := sha256.Sum256([]byte(appID)); !bytes.Equal(hash[:], data.rpIDHash) {
		return 0, invalid("made for another app")
	}
	if data.counter <= lastCounter {
		return 0, invalid("the counter went back: a replayed assertion")
	}

	return data.counter, nil
}
