package integration

import (
	"encoding/base64"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/a1i6ek/id/internal/crypto/attest/attesttest"
)

const (
	attestedAppID   = "ABCDE12345.com.example.shop"
	attestedPackage = "com.example.shop"
)

// attestedApp registers a mobile app signing in from its own screens, with
// app attestation set as settings say.
func (f *oauthFixture) attestedApp(settings map[string]any) (clientID, id string) {
	body := map[string]any{
		"name": "Shop", "profile": "native",
		"grant_types":    []string{"authorization_code", "refresh_token"},
		"redirect_uris":  []string{nativeRedirect},
		"scopes":         []string{"openid", "profile", "email"},
		"native_sign_in": true,
	}
	for key, value := range settings {
		body[key] = value
	}
	clientID, _, id = f.register(body)
	return clientID, id
}

type appChallenge struct {
	Challenge   string `json:"challenge"`
	Attestation string `json:"attestation"`
}

func (f *oauthFixture) appChallenge(clientID string) appChallenge {
	f.s.t.Helper()
	var out appChallenge
	if status := f.s.native("/challenge", map[string]any{"client_id": clientID}, &out); status != http.StatusCreated {
		f.s.t.Fatalf("asking for a challenge = %d", status)
	}
	return out
}

// startAttested starts a native sign-in carrying an attestation, and says
// how it went.
func (f *oauthFixture) startAttested(clientID string, attestation map[string]any) (int, nativeStart) {
	f.s.t.Helper()
	_, challenge := pkce(f.s.t)
	var started nativeStart
	status := f.s.native("/start", map[string]any{
		"client_id": clientID, "redirect_uri": nativeRedirect, "scope": "openid",
		"code_challenge": challenge, "code_challenge_method": "S256",
		"attestation": attestation,
	}, &started)
	return status, started
}

func refusedAsUnattested(status int, started nativeStart) bool {
	return status == http.StatusBadRequest && started.Error == "attestation_failed" && started.Request == ""
}

// An Android app proves itself with a Play Integrity token over the
// challenge it was given: only a genuine build of a listed package, signed
// with a listed certificate, on a device as genuine as required, once.
func TestLiveAnAndroidAppProvesItselfWithPlayIntegrity(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	console := attesttest.NewPlayConsole(t)
	release := []byte("release signing certificate")
	clientID, id := f.attestedApp(map[string]any{
		"android_apps": []map[string]any{{
			"package_name": attestedPackage, "sha256_cert_fingerprints": []string{attesttest.Fingerprint(release)},
		}},
		"app_attestation":                 "required",
		"play_integrity_decryption_key":   console.DecryptionKey(),
		"play_integrity_verification_key": console.VerificationKey(),
	})

	var shown map[string]any
	f.super.must(http.StatusOK, http.MethodGet, "/applications/"+id, nil, &shown)
	app, _ := shown["application"].(map[string]any)
	if app["has_play_integrity_decryption_key"] != true || app["play_integrity_device_verdict"] != "device" {
		t.Errorf("the panel was shown %v", app)
	}
	if _, sent := app["play_integrity_decryption_key"]; sent {
		t.Error("the panel was sent the decryption key")
	}

	if status, started := f.startAttested(clientID, nil); !refusedAsUnattested(status, started) {
		t.Errorf("a start without attestation = %d %+v, want attestation_failed", status, started)
	}

	genuine := func(nonce string) attesttest.Verdict {
		return attesttest.Verdict{
			Package: attestedPackage, Nonce: nonce, Time: time.Now(), Recognition: "PLAY_RECOGNIZED",
			Certificates: []string{attesttest.Digest(release)}, Device: []string{"MEETS_BASIC_INTEGRITY", "MEETS_DEVICE_INTEGRITY"},
		}
	}
	tests := []struct {
		name   string
		change func(*attesttest.Verdict)
		passes bool
	}{
		{name: "a genuine build on a genuine device", passes: true},
		{name: "another package", change: func(v *attesttest.Verdict) { v.Package = "com.example.clone" }},
		{name: "signed with another certificate", change: func(v *attesttest.Verdict) {
			v.Certificates = []string{attesttest.Digest([]byte("someone else's certificate"))}
		}},
		{name: "a build Play does not know", change: func(v *attesttest.Verdict) { v.Recognition = "UNRECOGNIZED_VERSION" }},
		{name: "a rooted phone", change: func(v *attesttest.Verdict) { v.Device = []string{"MEETS_BASIC_INTEGRITY"} }},
		{name: "a token for another challenge", change: func(v *attesttest.Verdict) { v.Nonce = "an-old-challenge" }},
		{name: "a token from an hour ago", change: func(v *attesttest.Verdict) { v.Time = time.Now().Add(-time.Hour) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			challenge := f.appChallenge(clientID)
			if challenge.Attestation != "required" || challenge.Challenge == "" {
				t.Fatalf("the challenge was %+v", challenge)
			}
			verdict := genuine(challenge.Challenge)
			if test.change != nil {
				test.change(&verdict)
			}

			status, started := f.startAttested(clientID, map[string]any{
				"challenge": challenge.Challenge, "play_integrity_token": console.Token(t, verdict),
			})
			if test.passes && status != http.StatusCreated {
				t.Fatalf("= %d %+v, want it started", status, started)
			}
			if !test.passes && !refusedAsUnattested(status, started) {
				t.Fatalf("= %d %+v, want attestation_failed", status, started)
			}
		})
	}

	// A challenge and its token pass once.
	challenge := f.appChallenge(clientID)
	proof := map[string]any{"challenge": challenge.Challenge, "play_integrity_token": console.Token(t, genuine(challenge.Challenge))}
	if status, _ := f.startAttested(clientID, proof); status != http.StatusCreated {
		t.Fatalf("the first start = %d", status)
	}
	if status, started := f.startAttested(clientID, proof); !refusedAsUnattested(status, started) {
		t.Errorf("the same token again = %d %+v, want attestation_failed", status, started)
	}

	// Keys from another app's Play Console open nothing.
	other := attesttest.NewPlayConsole(t)
	challenge = f.appChallenge(clientID)
	if status, started := f.startAttested(clientID, map[string]any{
		"challenge": challenge.Challenge, "play_integrity_token": other.Token(t, genuine(challenge.Challenge)),
	}); !refusedAsUnattested(status, started) {
		t.Errorf("a token for another app = %d %+v, want attestation_failed", status, started)
	}
}

// An iOS app attests its App Attest key once, and after asserts with it:
// each assertion over a new challenge, its counter past the last.
func TestLiveAnIOSAppAttestsOnceThenAsserts(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	ca := attesttest.NewAppleCA(t, time.Now())
	f.s.provider.OAuth.TrustAppleRoots(ca.Roots)
	clientID, _ := f.attestedApp(map[string]any{
		"ios_app_ids": []string{attestedAppID}, "app_attestation": "required",
	})
	device := attesttest.NewDevice(t)
	encode := base64.StdEncoding.EncodeToString

	attestation := func(d attesttest.Device, change func(*attesttest.Attestation)) map[string]any {
		challenge := f.appChallenge(clientID).Challenge
		object := ca.Attest(t, d, attestedAppID, attesttest.ClientDataHash(challenge), change)
		return map[string]any{"challenge": challenge, "apple_key_id": d.KeyName(), "apple_attestation": encode(object)}
	}
	assertion := func(d attesttest.Device, counter uint32) map[string]any {
		challenge := f.appChallenge(clientID).Challenge
		object := d.Assert(t, attestedAppID, counter, attesttest.ClientDataHash(challenge))
		return map[string]any{"challenge": challenge, "apple_key_id": d.KeyName(), "apple_assertion": encode(object)}
	}

	if status, started := f.startAttested(clientID, assertion(device, 1)); !refusedAsUnattested(status, started) {
		t.Errorf("an assertion before the key was attested = %d %+v", status, started)
	}
	if status, started := f.startAttested(clientID, attestation(device, nil)); status != http.StatusCreated {
		t.Fatalf("attesting the key = %d %+v, want it started", status, started)
	}
	if status, started := f.startAttested(clientID, attestation(device, nil)); !refusedAsUnattested(status, started) {
		t.Errorf("attesting the same key again = %d %+v", status, started)
	}

	steps := []struct {
		name    string
		proof   map[string]any
		started bool
	}{
		{name: "the first assertion", proof: assertion(device, 1), started: true},
		{name: "its counter again", proof: assertion(device, 1)},
		{name: "the next assertion", proof: assertion(device, 2), started: true},
		{name: "a key of another device", proof: assertion(attesttest.NewDevice(t), 3)},
		{name: "a development build", proof: attestation(attesttest.NewDevice(t), func(a *attesttest.Attestation) { a.AAGUID = attesttest.Development })},
		{name: "another app's key", proof: attestation(attesttest.NewDevice(t), func(a *attesttest.Attestation) { a.AppID = "ABCDE12345.com.example.clone" })},
	}
	for _, step := range steps {
		status, started := f.startAttested(clientID, step.proof)
		if step.started && status != http.StatusCreated {
			t.Errorf("%s = %d %+v, want it started", step.name, status, started)
		}
		if !step.started && !refusedAsUnattested(status, started) {
			t.Errorf("%s = %d %+v, want attestation_failed", step.name, status, started)
		}
	}
}

// Monitoring checks what comes and refuses nothing, so an application can
// see how many sign-ins would pass before it requires them to.
func TestLiveMonitoredAttestationRefusesNothing(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	clientID, _ := f.attestedApp(map[string]any{"ios_app_ids": []string{attestedAppID}, "app_attestation": "monitor"})

	if status, started := f.startAttested(clientID, nil); status != http.StatusCreated {
		t.Errorf("a start without attestation = %d %+v, want it started", status, started)
	}
	challenge := f.appChallenge(clientID)
	if challenge.Attestation != "monitor" {
		t.Errorf("the app was told attestation is %q", challenge.Attestation)
	}
	if status, started := f.startAttested(clientID, map[string]any{
		"challenge": challenge.Challenge, "apple_key_id": base64.StdEncoding.EncodeToString(make([]byte, 32)),
		"apple_assertion": base64.StdEncoding.EncodeToString([]byte("not an assertion")),
	}); status != http.StatusCreated {
		t.Errorf("a failed attestation = %d %+v, want it started", status, started)
	}
}

// A challenge is the application's own: another app cannot spend it, and
// with attestation off there is none.
func TestLiveAChallengeIsForItsApplicationOnly(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	console := attesttest.NewPlayConsole(t)
	release := []byte("release signing certificate")
	android := map[string]any{
		"android_apps": []map[string]any{{
			"package_name": attestedPackage, "sha256_cert_fingerprints": []string{attesttest.Fingerprint(release)},
		}},
		"app_attestation":                 "required",
		"play_integrity_decryption_key":   console.DecryptionKey(),
		"play_integrity_verification_key": console.VerificationKey(),
	}
	shop, _ := f.attestedApp(android)
	other, _ := f.attestedApp(android)

	challenge := f.appChallenge(other).Challenge
	token := console.Token(t, attesttest.Verdict{
		Package: attestedPackage, Nonce: challenge, Time: time.Now(), Recognition: "PLAY_RECOGNIZED",
		Certificates: []string{attesttest.Digest(release)}, Device: []string{"MEETS_DEVICE_INTEGRITY"},
	})
	if status, started := f.startAttested(shop, map[string]any{"challenge": challenge, "play_integrity_token": token}); !refusedAsUnattested(status, started) {
		t.Errorf("another app's challenge = %d %+v, want attestation_failed", status, started)
	}

	off, _ := f.nativeApp(true)
	if got := f.appChallenge(off); got.Attestation != "off" || got.Challenge != "" {
		t.Errorf("an app without attestation was given %+v", got)
	}

	var refused struct {
		Error string `json:"error"`
	}
	if status := f.s.native("/challenge", map[string]any{"client_id": "no-such-app"}, &refused); status != http.StatusUnauthorized || refused.Error != "invalid_client" {
		t.Errorf("an unknown app's challenge = %d %+v", status, refused)
	}
}

// The panel refuses attestation it could never satisfy, and keys that are
// not the Play Console's.
func TestLivePanelHoldsAttestationSettingsTogether(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	console := attesttest.NewPlayConsole(t)
	cases := []struct {
		name     string
		settings map[string]any
		want     string
	}{
		{name: "required with nothing to check against", settings: map[string]any{"app_attestation": "required"}, want: "list the app's iOS app IDs"},
		{name: "a decryption key that is not one", settings: map[string]any{
			"play_integrity_decryption_key": "c2hvcnQ=", "play_integrity_verification_key": console.VerificationKey(),
		}, want: "32 bytes in base64"},
		{name: "one Play key alone", settings: map[string]any{"play_integrity_verification_key": console.VerificationKey()}, want: "give both keys"},
	}
	for _, test := range cases {
		body := map[string]any{"name": "Shop", "profile": "native", "redirect_uris": []string{nativeRedirect}, "native_sign_in": true}
		for key, value := range test.settings {
			body[key] = value
		}
		var out struct {
			Detail string `json:"detail"`
		}
		status := f.super.do(http.MethodPost, "/applications", body, &out)
		if status != http.StatusBadRequest || !strings.Contains(out.Detail, test.want) {
			t.Errorf("%s = %d %q, want it refused saying %q", test.name, status, out.Detail, test.want)
		}
	}
}

// A native start is refused, as an OAuth error, for a disabled application
// and for parameters past what is kept, never failing inside.
func TestLiveANativeStartRefusesWhatItCannotKeep(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	clientID, id := f.nativeApp(true)
	_, challenge := pkce(t)

	var refused nativeStart
	status := f.s.native("/start", map[string]any{
		"client_id": clientID, "redirect_uri": nativeRedirect, "scope": "openid",
		"code_challenge": challenge, "code_challenge_method": "S256",
		"login_hint": strings.Repeat("a", 300) + "@example.com",
	}, &refused)
	if status != http.StatusBadRequest || refused.Error != "invalid_request" {
		t.Errorf("a long login_hint = %d %+v, want invalid_request", status, refused)
	}

	f.super.must(http.StatusOK, http.MethodPatch, "/applications/"+id, map[string]any{"is_enabled": false}, nil)
	status, refused = f.startAttested(clientID, nil)
	if status != http.StatusBadRequest || refused.Error != "unauthorized_client" || refused.ErrorDescription != "the application is disabled" {
		t.Errorf("a disabled application = %d %+v", status, refused)
	}
}
