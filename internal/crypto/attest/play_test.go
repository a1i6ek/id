package attest

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/a1i6ek/id/internal/crypto/attest/attesttest"
)

func TestKeyUnwrapMatchesRFC3394(t *testing.T) {
	t.Parallel()
	// RFC 3394 §4.6: a 256-bit key wrapped with a 256-bit key.
	kek, _ := hex.DecodeString("000102030405060708090A0B0C0D0E0F101112131415161718191A1B1C1D1E1F")
	key, _ := hex.DecodeString("00112233445566778899AABBCCDDEEFF000102030405060708090A0B0C0D0E0F")
	wrapped, _ := hex.DecodeString("28C9F404C4B810F4CBCCB35CFB87F8263F5786E2D80ED326CBC7F0E71A99F43BFB988B9B7A02DD21")

	if got := attesttest.WrapKey(kek, key); !bytes.Equal(got, wrapped) {
		t.Fatalf("wrapped %X", got)
	}
	got, err := unwrapKey(kek, wrapped)
	if err != nil || !bytes.Equal(got, key) {
		t.Fatalf("unwrapped %X, %v", got, err)
	}
	wrapped[3] ^= 1
	if _, err := unwrapKey(kek, wrapped); !errors.Is(err, ErrInvalid) {
		t.Fatalf("a changed wrapped key: %v", err)
	}
}

func TestAnIntegrityTokenOpensOnlyWithTheAppsKeys(t *testing.T) {
	t.Parallel()
	console := attesttest.NewPlayConsole(t)
	other := attesttest.NewPlayConsole(t)
	verdict := attesttest.Verdict{
		Package: "com.example.shop", Nonce: "the-challenge", Time: testNow, Recognition: "PLAY_RECOGNIZED",
		Certificates: []string{"abc"}, Device: []string{"MEETS_DEVICE_INTEGRITY"},
	}
	payload := map[string]any{"requestDetails": map[string]any{"timestampMillis": "1"}}
	keys := PlayKeys{Decryption: console.Decryption, Verification: &console.Signing.PublicKey}

	tests := []struct {
		name    string
		token   string
		wantErr bool
	}{
		{name: "encrypted and signed with the app's keys", token: console.Token(t, verdict)},
		{name: "encrypted to another app", token: other.TokenWith(t, payload, console.Signing, "A256KW"), wantErr: true},
		{name: "signed by another key", token: console.TokenWith(t, payload, other.Signing, "A256KW"), wantErr: true},
		{name: "another key algorithm", token: console.TokenWith(t, payload, console.Signing, "RSA-OAEP"), wantErr: true},
		{name: "not a JWE", token: "a.b.c", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			got, err := OpenPlayIntegrity(test.token, keys)
			if test.wantErr {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("got %v, want ErrInvalid", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got.Nonce != "the-challenge" || got.PackageName != "com.example.shop" || got.RequestPackage != "com.example.shop" ||
				got.AppRecognition != "PLAY_RECOGNIZED" || len(got.DeviceVerdicts) != 1 || !got.Timestamp.Equal(testNow) {
				t.Errorf("got %+v", got)
			}
		})
	}
}

func TestPlayConsoleKeysAreReadAsItGivesThem(t *testing.T) {
	t.Parallel()
	console := attesttest.NewPlayConsole(t)

	if _, err := ParsePlayDecryptionKey(console.DecryptionKey()); err != nil {
		t.Errorf("the decryption key: %v", err)
	}
	if _, err := ParsePlayDecryptionKey(base64.StdEncoding.EncodeToString(console.Decryption[:16])); err == nil {
		t.Error("a 16-byte decryption key was taken")
	}
	if key, err := ParsePlayVerificationKey(console.VerificationKey()); err != nil || !key.Equal(&console.Signing.PublicKey) {
		t.Errorf("the verification key: %v", err)
	}
	p384, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	der384, _ := x509.MarshalPKIXPublicKey(&p384.PublicKey)
	if _, err := ParsePlayVerificationKey(base64.StdEncoding.EncodeToString(der384)); err == nil {
		t.Error("a P-384 verification key was taken")
	}
}

func TestAFingerprintBecomesThePlayDigest(t *testing.T) {
	t.Parallel()
	certificate := []byte("certificate")
	digest, ok := DigestOfFingerprint(attesttest.Fingerprint(certificate))
	if !ok || digest != attesttest.Digest(certificate) {
		t.Fatalf("got %q, %v", digest, ok)
	}
	raw := sha256.Sum256(certificate)
	if digest != base64.RawURLEncoding.EncodeToString(raw[:]) {
		t.Fatal("not unpadded base64url")
	}
	if _, ok := DigestOfFingerprint("AB:CD"); ok {
		t.Error("a short fingerprint was taken")
	}
}

func TestAnIntegrityTokenWithTheWrongSizesIsRefused(t *testing.T) {
	t.Parallel()
	console := attesttest.NewPlayConsole(t)
	keys := PlayKeys{Decryption: console.Decryption, Verification: &console.Signing.PublicKey}
	token := console.Token(t, attesttest.Verdict{Package: "com.example.shop", Nonce: "n", Time: testNow})
	parts := strings.Split(token, ".")

	tests := map[string]func(p []string){
		"a short tag": func(p []string) {
			tag, _ := base64.RawURLEncoding.DecodeString(p[4])
			p[4] = base64.RawURLEncoding.EncodeToString(tag[:8])
		},
		"a long IV":   func(p []string) { p[2] = base64.RawURLEncoding.EncodeToString(make([]byte, 16)) },
		"an empty IV": func(p []string) { p[2] = "" },
	}
	for name, change := range tests {
		changed := slices.Clone(parts)
		change(changed)
		if _, err := OpenPlayIntegrity(strings.Join(changed, "."), keys); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: got %v, want ErrInvalid", name, err)
		}
	}
}
