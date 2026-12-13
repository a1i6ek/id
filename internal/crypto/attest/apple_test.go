package attest

import (
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"testing"
	"time"

	"github.com/a1i6ek/id/internal/crypto/attest/attesttest"
)

const testAppID = "ABCDE12345.com.example.shop"

var testNow = time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)

func TestAnAppleAttestationProvesOnlyAGenuineKeyOfTheApp(t *testing.T) {
	t.Parallel()
	ca := attesttest.NewAppleCA(t, testNow)
	d := attesttest.NewDevice(t)
	other := attesttest.NewDevice(t)
	challenge := sha256.Sum256([]byte("challenge"))

	tests := []struct {
		name             string
		change           func(*attesttest.Attestation)
		roots            *x509.CertPool
		keyID            []byte
		allowDevelopment bool
		wantDevelopment  bool
		wantErr          bool
	}{
		{name: "a production key of a listed app", keyID: d.KeyID},
		{name: "a development key, when development builds are accepted", keyID: d.KeyID, allowDevelopment: true, wantDevelopment: true,
			change: func(a *attesttest.Attestation) { a.AAGUID = attesttest.Development }},
		{name: "a development key, when they are not", keyID: d.KeyID, wantErr: true,
			change: func(a *attesttest.Attestation) { a.AAGUID = attesttest.Development }},
		{name: "an unknown environment", keyID: d.KeyID, wantErr: true,
			change: func(a *attesttest.Attestation) { a.AAGUID = []byte("somethingelse123") }},
		{name: "a chain to another root", keyID: d.KeyID, roots: AppleRoots(), wantErr: true},
		{name: "another nonce", keyID: d.KeyID, wantErr: true,
			change: func(a *attesttest.Attestation) { a.ClientDataHash = []byte("another challenge") }},
		{name: "another app", keyID: d.KeyID, wantErr: true,
			change: func(a *attesttest.Attestation) { a.AppID = "ABCDE12345.com.example.other" }},
		{name: "a key already used", keyID: d.KeyID, wantErr: true,
			change: func(a *attesttest.Attestation) { a.Counter = 1 }},
		{name: "a certificate for another key", keyID: d.KeyID, wantErr: true,
			change: func(a *attesttest.Attestation) { a.Certified = &other.Key.PublicKey }},
		{name: "authenticator data naming another key", keyID: d.KeyID, wantErr: true,
			change: func(a *attesttest.Attestation) { a.CredentialID = other.KeyID }},
		{name: "a key id the app did not name", keyID: other.KeyID, wantErr: true},
		{name: "another format", keyID: d.KeyID, wantErr: true,
			change: func(a *attesttest.Attestation) { a.Format = "packed" }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			roots := ca.Roots
			if test.roots != nil {
				roots = test.roots
			}
			verifier := Apple{Roots: roots, Now: func() time.Time { return testNow }}
			object := ca.Attest(t, d, testAppID, challenge[:], test.change)

			key, err := verifier.VerifyAttestation(object, test.keyID, challenge[:], []string{testAppID}, test.allowDevelopment)
			if test.wantErr {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("got %v, want ErrInvalid", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if key.AppID != testAppID || key.Development != test.wantDevelopment || !key.PublicKey.Equal(&d.Key.PublicKey) {
				t.Errorf("got %+v", key)
			}
		})
	}
}

func TestNotAnAttestationIsRefused(t *testing.T) {
	t.Parallel()
	verifier := Apple{Roots: AppleRoots(), Now: func() time.Time { return testNow }}
	for _, object := range [][]byte{nil, []byte("not cbor"), {0xa0}} {
		if _, err := verifier.VerifyAttestation(object, nil, nil, []string{testAppID}, false); !errors.Is(err, ErrInvalid) {
			t.Errorf("%x: got %v, want ErrInvalid", object, err)
		}
	}
}

func TestAnAppleAssertionIsSignedForTheAppAndNeverReplayed(t *testing.T) {
	t.Parallel()
	d := attesttest.NewDevice(t)
	other := attesttest.NewDevice(t)
	challenge := sha256.Sum256([]byte("challenge"))
	verifier := Apple{Roots: AppleRoots(), Now: func() time.Time { return testNow }}

	tests := []struct {
		name    string
		object  []byte
		last    uint32
		wantErr bool
	}{
		{name: "signed by the key, counter past the last", object: d.Assert(t, testAppID, 5, challenge[:]), last: 4},
		{name: "the same counter again", object: d.Assert(t, testAppID, 4, challenge[:]), last: 4, wantErr: true},
		{name: "signed by another key", object: other.Assert(t, testAppID, 5, challenge[:]), last: 4, wantErr: true},
		{name: "for another app", object: d.Assert(t, "ABCDE12345.com.example.other", 5, challenge[:]), last: 4, wantErr: true},
		{name: "over another challenge", object: d.Assert(t, testAppID, 5, []byte("another")), last: 4, wantErr: true},
		{name: "not CBOR", object: []byte("x"), wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			counter, err := verifier.VerifyAssertion(test.object, challenge[:], &d.Key.PublicKey, testAppID, test.last)
			if test.wantErr {
				if !errors.Is(err, ErrInvalid) {
					t.Fatalf("got %v, want ErrInvalid", err)
				}
				return
			}
			if err != nil || counter != 5 {
				t.Fatalf("got %d, %v", counter, err)
			}
		})
	}
}

// The nonce extension the test CA writes is the one read here: what Apple
// writes, per its documentation and WebAuthn's Apple format.
func TestTheNonceExtensionReadsAsWritten(t *testing.T) {
	t.Parallel()
	ca := attesttest.NewAppleCA(t, testNow)
	d := attesttest.NewDevice(t)
	object := ca.Attest(t, d, testAppID, []byte("hash"), nil)
	verifier := Apple{Roots: ca.Roots, Now: func() time.Time { return testNow }}
	if _, err := verifier.VerifyAttestation(object, d.KeyID, []byte("hash"), []string{testAppID}, false); err != nil {
		t.Fatal(err)
	}
}
