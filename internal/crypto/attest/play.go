package attest

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"math/big"
	"strconv"
	"strings"
	"time"
)

// PlayKeys are an app's response encryption keys from the Play Console
// (App integrity, Manage response encryption), so its integrity tokens are
// opened here rather than by Google's API: the AES key they are encrypted
// to and the P-256 key they are signed with.
type PlayKeys struct {
	Decryption   []byte
	Verification *ecdsa.PublicKey
}

// ParsePlayDecryptionKey reads the decryption key as the Play Console gives
// it: 32 bytes in base64.
func ParsePlayDecryptionKey(encoded string) ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil || len(key) != 32 {
		return nil, invalid("the decryption key is not 32 bytes in base64")
	}
	return key, nil
}

// ParsePlayVerificationKey reads the verification key as the Play Console
// gives it: a P-256 public key, DER in base64.
func ParsePlayVerificationKey(encoded string) (*ecdsa.PublicKey, error) {
	der, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return nil, invalid("the verification key is not base64")
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, invalid("the verification key: %v", err)
	}
	key, ok := parsed.(*ecdsa.PublicKey)
	if !ok || key.Curve != elliptic.P256() {
		return nil, invalid("the verification key is not P-256")
	}
	return key, nil
}

// PlayVerdict is what an integrity token says, once opened and checked.
type PlayVerdict struct {
	RequestPackage string
	Nonce          string
	Timestamp      time.Time

	// AppRecognition: PLAY_RECOGNIZED, UNRECOGNIZED_VERSION or
	// UNEVALUATED.
	AppRecognition string
	PackageName    string
	// CertificateDigests are SHA-256 of the signing certificates, in
	// unpadded base64url.
	CertificateDigests []string
	DeviceVerdicts     []string
}

type playPayload struct {
	RequestDetails struct {
		RequestPackageName string `json:"requestPackageName"`
		Nonce              string `json:"nonce"`
		TimestampMillis    string `json:"timestampMillis"`
	} `json:"requestDetails"`
	AppIntegrity struct {
		AppRecognitionVerdict   string   `json:"appRecognitionVerdict"`
		PackageName             string   `json:"packageName"`
		CertificateSha256Digest []string `json:"certificateSha256Digest"`
	} `json:"appIntegrity"`
	DeviceIntegrity struct {
		DeviceRecognitionVerdict []string `json:"deviceRecognitionVerdict"`
	} `json:"deviceIntegrity"`
}

// OpenPlayIntegrity decrypts an integrity token (a JWE, A256KW and
// A256GCM) and checks the signature of what it holds (a JWS, ES256).
func OpenPlayIntegrity(token string, keys PlayKeys) (*PlayVerdict, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 5 {
		return nil, invalid("not a compact JWE")
	}

	var header struct {
		Algorithm  string `json:"alg"`
		Encryption string `json:"enc"`
	}
	if err := decodeSegment(parts[0], &header); err != nil {
		return nil, err
	}
	if header.Algorithm != "A256KW" || header.Encryption != "A256GCM" {
		return nil, invalid("encrypted with %s and %s", header.Algorithm, header.Encryption)
	}

	segments := make([][]byte, 4)
	for i, part := range parts[1:] {
		raw, err := base64.RawURLEncoding.DecodeString(part)
		if err != nil {
			return nil, invalid("a JWE segment is not base64url")
		}
		segments[i] = raw
	}
	wrapped, iv, ciphertext, tag := segments[0], segments[1], segments[2], segments[3]
	// A256GCM: a 96-bit IV and a 128-bit tag (RFC 7518 §5.3).
	if len(iv) != 12 || len(tag) != 16 {
		return nil, invalid("the IV is %d bytes and the tag %d", len(iv), len(tag))
	}

	contentKey, err := unwrapKey(keys.Decryption, wrapped)
	if err != nil {
		return nil, err
	}
	if len(contentKey) != 32 {
		return nil, invalid("the content key is %d bytes, not A256GCM's 32", len(contentKey))
	}
	block, err := aes.NewCipher(contentKey)
	if err != nil {
		return nil, invalid("the content key: %v", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	signed, err := gcm.Open(nil, iv, append(ciphertext, tag...), []byte(parts[0]))
	if err != nil {
		return nil, invalid("it does not decrypt with this key")
	}

	payload, err := verifyES256(string(signed), keys.Verification)
	if err != nil {
		return nil, err
	}

	var claims playPayload
	if err := json.Unmarshal(payload, &claims); err != nil {
		return nil, invalid("the payload is not JSON")
	}
	millis, err := strconv.ParseInt(claims.RequestDetails.TimestampMillis, 10, 64)
	if err != nil {
		return nil, invalid("the timestamp")
	}

	return &PlayVerdict{
		RequestPackage:     claims.RequestDetails.RequestPackageName,
		Nonce:              claims.RequestDetails.Nonce,
		Timestamp:          time.UnixMilli(millis),
		AppRecognition:     claims.AppIntegrity.AppRecognitionVerdict,
		PackageName:        claims.AppIntegrity.PackageName,
		CertificateDigests: claims.AppIntegrity.CertificateSha256Digest,
		DeviceVerdicts:     claims.DeviceIntegrity.DeviceRecognitionVerdict,
	}, nil
}

func decodeSegment(segment string, into any) error {
	raw, err := base64.RawURLEncoding.DecodeString(segment)
	if err != nil {
		return invalid("a header is not base64url")
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return invalid("a header is not JSON")
	}
	return nil
}

func verifyES256(token string, key *ecdsa.PublicKey) ([]byte, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, invalid("the decrypted token is not a compact JWS")
	}

	var header struct {
		Algorithm string `json:"alg"`
	}
	if err := decodeSegment(parts[0], &header); err != nil {
		return nil, err
	}
	if header.Algorithm != "ES256" {
		return nil, invalid("signed with %s", header.Algorithm)
	}

	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(signature) != 64 {
		return nil, invalid("the signature is not 64 bytes")
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	r, s := new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])
	if !ecdsa.Verify(key, digest[:], r, s) {
		return nil, invalid("the signature")
	}

	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, invalid("the payload is not base64url")
	}
	return payload, nil
}

// keyWrapIV is RFC 3394's default initial value.
var keyWrapIV = []byte{0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6, 0xA6}

// unwrapKey is AES key unwrap (RFC 3394 §2.2.2), which A256KW is.
func unwrapKey(kek, wrapped []byte) ([]byte, error) {
	if len(wrapped)%8 != 0 || len(wrapped) < 24 {
		return nil, invalid("the wrapped key is %d bytes", len(wrapped))
	}
	block, err := aes.NewCipher(kek)
	if err != nil {
		return nil, invalid("the decryption key: %v", err)
	}

	n := len(wrapped)/8 - 1
	a := append([]byte{}, wrapped[:8]...)
	r := make([][]byte, n)
	for i := range r {
		r[i] = append([]byte{}, wrapped[8*(i+1):8*(i+2)]...)
	}

	buffer := make([]byte, 16)
	for j := 5; j >= 0; j-- {
		for i := n; i >= 1; i-- {
			t := uint64(n*j + i)
			binary.BigEndian.PutUint64(buffer[:8], binary.BigEndian.Uint64(a)^t)
			copy(buffer[8:], r[i-1])
			block.Decrypt(buffer, buffer)
			copy(a, buffer[:8])
			copy(r[i-1], buffer[8:])
		}
	}
	if subtle.ConstantTimeCompare(a, keyWrapIV) != 1 {
		return nil, invalid("the key does not unwrap with this decryption key")
	}

	key := make([]byte, 0, 8*n)
	for _, part := range r {
		key = append(key, part...)
	}
	return key, nil
}

// DigestOfFingerprint turns a certificate fingerprint as the panel keeps it
// (hex pairs, colon-separated) into the form Play Integrity reports.
func DigestOfFingerprint(fingerprint string) (string, bool) {
	hex := strings.ReplaceAll(fingerprint, ":", "")
	raw := make([]byte, len(hex)/2)
	for i := range raw {
		value, err := strconv.ParseUint(hex[2*i:2*i+2], 16, 8)
		if err != nil {
			return "", false
		}
		raw[i] = byte(value)
	}
	return base64.RawURLEncoding.EncodeToString(raw), len(raw) == sha256.Size
}
