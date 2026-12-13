// Package attesttest makes what Apple and Google would hand an app, for
// tests: App Attest attestations and assertions under a test root, and Play
// Integrity tokens under test keys. Nothing Apple or Google signs can be
// made in a test.
package attesttest

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math/big"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/fxamacker/cbor/v2"
)

var (
	// Production and Development are App Attest's environments, as the
	// authenticator data names them.
	Production  = append([]byte("appattest"), make([]byte, 7)...)
	Development = []byte("appattestdevelop")

	nonceOID = asn1.ObjectIdentifier{1, 2, 840, 113635, 100, 8, 2}
)

// AppleCA stands in for Apple's attestation CA: a root, and an
// intermediate that signs the keys' certificates.
type AppleCA struct {
	Roots        *x509.CertPool
	intermediate *x509.Certificate
	key          *ecdsa.PrivateKey
	now          time.Time
}

// NewAppleCA is a CA whose certificates hold around now.
func NewAppleCA(t testing.TB, now time.Time) *AppleCA {
	t.Helper()

	rootKey, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	root := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Test App Attestation Root CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	rootDER, err := x509.CreateCertificate(rand.Reader, root, root, &rootKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	root, _ = x509.ParseCertificate(rootDER)

	caKey, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	intermediate := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "Test App Attestation CA 1"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(24 * time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	intermediateDER, err := x509.CreateCertificate(rand.Reader, intermediate, root, &caKey.PublicKey, rootKey)
	if err != nil {
		t.Fatal(err)
	}
	intermediate, _ = x509.ParseCertificate(intermediateDER)

	roots := x509.NewCertPool()
	roots.AddCert(root)
	return &AppleCA{Roots: roots, intermediate: intermediate, key: caKey, now: now}
}

// Device is an app's Secure Enclave key.
type Device struct {
	Key   *ecdsa.PrivateKey
	KeyID []byte
}

func NewDevice(t testing.TB) Device {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	point, _ := key.PublicKey.Bytes()
	id := sha256.Sum256(point)
	return Device{Key: key, KeyID: id[:]}
}

// KeyName is the key id as the app sends it: standard base64.
func (d Device) KeyName() string {
	return base64.StdEncoding.EncodeToString(d.KeyID)
}

// Attestation is what an attestation says; a test changes one thing.
type Attestation struct {
	AppID          string
	Counter        uint32
	AAGUID         []byte
	CredentialID   []byte
	ClientDataHash []byte // what the certificate's nonce covers
	Certified      *ecdsa.PublicKey
	Format         string
}

func authenticatorData(appID string, counter uint32, aaguid, credentialID []byte) []byte {
	rp := sha256.Sum256([]byte(appID))
	data := append([]byte{}, rp[:]...)
	data = append(data, 0x40)
	data = binary.BigEndian.AppendUint32(data, counter)
	if aaguid != nil {
		data = append(data, aaguid...)
		data = binary.BigEndian.AppendUint16(data, uint16(len(credentialID)))
		data = append(data, credentialID...)
	}
	return data
}

// Attest is the attestation object of the device's key for appID, over
// clientDataHash, as DCAppAttestService.attestKey gives it.
func (ca *AppleCA) Attest(t testing.TB, d Device, appID string, clientDataHash []byte, change func(*Attestation)) []byte {
	t.Helper()
	a := Attestation{
		AppID: appID, AAGUID: Production, CredentialID: d.KeyID,
		ClientDataHash: clientDataHash, Certified: &d.Key.PublicKey, Format: "apple-appattest",
	}
	if change != nil {
		change(&a)
	}

	data := authenticatorData(a.AppID, a.Counter, a.AAGUID, a.CredentialID)
	nonce := sha256.Sum256(append(append([]byte{}, data...), a.ClientDataHash...))
	extension, _ := asn1.Marshal(struct {
		Nonce []byte `asn1:"tag:1,explicit"`
	}{nonce[:]})
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(3), Subject: pkix.Name{CommonName: "key"},
		NotBefore: ca.now.Add(-time.Hour), NotAfter: ca.now.Add(time.Hour),
		ExtraExtensions: []pkix.Extension{{Id: nonceOID, Value: extension}},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca.intermediate, a.Certified, ca.key)
	if err != nil {
		t.Fatal(err)
	}

	var object struct {
		Format    string `cbor:"fmt"`
		Statement struct {
			Certificates [][]byte `cbor:"x5c"`
			Receipt      []byte   `cbor:"receipt"`
		} `cbor:"attStmt"`
		AuthData []byte `cbor:"authData"`
	}
	object.Format = a.Format
	object.Statement.Certificates = [][]byte{leafDER, ca.intermediate.Raw}
	object.Statement.Receipt = []byte{}
	object.AuthData = data
	encoded, err := cbor.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}

// Assert is an assertion over clientDataHash with the device's key, as
// DCAppAttestService.generateAssertion gives it.
func (d Device) Assert(t testing.TB, appID string, counter uint32, clientDataHash []byte) []byte {
	t.Helper()
	data := authenticatorData(appID, counter, nil, nil)
	nonce := sha256.Sum256(append(append([]byte{}, data...), clientDataHash...))
	signature, err := ecdsa.SignASN1(rand.Reader, d.Key, nonce[:])
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := cbor.Marshal(struct {
		Signature         []byte `cbor:"signature"`
		AuthenticatorData []byte `cbor:"authenticatorData"`
	}{signature, data})
	return encoded
}

// ClientDataHash is what an app attests a challenge with: its SHA-256.
func ClientDataHash(challenge string) []byte {
	hash := sha256.Sum256([]byte(challenge))
	return hash[:]
}

// PlayConsole is an app's response encryption keys, as the Play Console
// makes them, and Google's side of them.
type PlayConsole struct {
	Decryption []byte
	Signing    *ecdsa.PrivateKey
}

func NewPlayConsole(t testing.TB) PlayConsole {
	t.Helper()
	decryption := make([]byte, 32)
	if _, err := rand.Read(decryption); err != nil {
		t.Fatal(err)
	}
	signing, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return PlayConsole{Decryption: decryption, Signing: signing}
}

// DecryptionKey and VerificationKey are the keys as the Play Console shows
// them.
func (p PlayConsole) DecryptionKey() string {
	return base64.StdEncoding.EncodeToString(p.Decryption)
}

func (p PlayConsole) VerificationKey() string {
	der, _ := x509.MarshalPKIXPublicKey(&p.Signing.PublicKey)
	return base64.StdEncoding.EncodeToString(der)
}

// Verdict is an integrity token's payload as Google writes it.
type Verdict struct {
	Package      string
	Nonce        string
	Time         time.Time
	Recognition  string
	Certificates []string // SHA-256 digests, unpadded base64url
	Device       []string
}

func (v Verdict) payload() map[string]any {
	return map[string]any{
		"requestDetails": map[string]any{
			"requestPackageName": v.Package, "nonce": v.Nonce,
			"timestampMillis": strconv.FormatInt(v.Time.UnixMilli(), 10),
		},
		"appIntegrity": map[string]any{
			"appRecognitionVerdict": v.Recognition, "packageName": v.Package,
			"certificateSha256Digest": v.Certificates, "versionCode": "42",
		},
		"deviceIntegrity": map[string]any{"deviceRecognitionVerdict": v.Device},
	}
}

// Token is an integrity token: the verdict signed, then encrypted.
func (p PlayConsole) Token(t testing.TB, v Verdict) string {
	t.Helper()
	return p.TokenWith(t, v.payload(), p.Signing, "A256KW")
}

// TokenWith signs any payload with signer and encrypts it under alg.
func (p PlayConsole) TokenWith(t testing.TB, payload any, signer *ecdsa.PrivateKey, alg string) string {
	t.Helper()
	encode := base64.RawURLEncoding.EncodeToString
	segment := func(v any) string {
		raw, _ := json.Marshal(v)
		return encode(raw)
	}

	input := segment(map[string]string{"alg": "ES256"}) + "." + segment(payload)
	digest := sha256.Sum256([]byte(input))
	r, s, err := ecdsa.Sign(rand.Reader, signer, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	jws := input + "." + encode(signature)

	contentKey, iv := make([]byte, 32), make([]byte, 12)
	_, _ = rand.Read(contentKey)
	_, _ = rand.Read(iv)
	header := segment(map[string]string{"alg": alg, "enc": "A256GCM"})
	block, _ := aes.NewCipher(contentKey)
	gcm, _ := cipher.NewGCM(block)
	sealed := gcm.Seal(nil, iv, []byte(jws), []byte(header))
	ciphertext, tag := sealed[:len(sealed)-16], sealed[len(sealed)-16:]

	return strings.Join([]string{header, encode(WrapKey(p.Decryption, contentKey)), encode(iv), encode(ciphertext), encode(tag)}, ".")
}

// WrapKey is AES key wrap (RFC 3394 §2.2.1), which A256KW is.
func WrapKey(kek, key []byte) []byte {
	block, _ := aes.NewCipher(kek)
	n := len(key) / 8
	a := []byte{0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6}
	r := make([][]byte, n)
	for i := range r {
		r[i] = append([]byte{}, key[8*i:8*(i+1)]...)
	}
	buffer := make([]byte, 16)
	for j := 0; j <= 5; j++ {
		for i := 1; i <= n; i++ {
			copy(buffer[:8], a)
			copy(buffer[8:], r[i-1])
			block.Encrypt(buffer, buffer)
			binary.BigEndian.PutUint64(a, binary.BigEndian.Uint64(buffer[:8])^uint64(n*j+i))
			copy(r[i-1], buffer[8:])
		}
	}
	out := append([]byte{}, a...)
	for _, part := range r {
		out = append(out, part...)
	}
	return out
}

// Digest is a certificate's SHA-256 as Play reports it, and Fingerprint
// the same as the panel lists it.
func Digest(certificate []byte) string {
	hash := sha256.Sum256(certificate)
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

func Fingerprint(certificate []byte) string {
	hash := sha256.Sum256(certificate)
	pairs := make([]string, len(hash))
	for i, b := range hash {
		pairs[i] = strings.ToUpper(hex2(b))
	}
	return strings.Join(pairs, ":")
}

func hex2(b byte) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[b>>4], digits[b&0x0f]})
}
