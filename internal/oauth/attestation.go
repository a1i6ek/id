package oauth

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/crypto/attest"
	"github.com/a1i6ek/id/internal/metrics"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/store"
)

// App attestation (ADR 0027): a native sign-in proves it comes from a
// genuine build of the app on a genuine device. The app asks for a
// challenge, has Apple or Google sign over it, and sends what they signed
// with its start; the challenge is taken once, before anything is checked.

// ErrAttestationFailed is the OAuth error of a start that did not prove its
// app, for an application that requires it.
const ErrAttestationFailed = "attestation_failed"

// playClockSkew is how far a Play Integrity token's time may be from ours.
const playClockSkew = time.Minute

// Attestation is what a native app sends to prove itself: the challenge it
// was given, and Apple's or Google's word on it.
type Attestation struct {
	Challenge string

	// AppleKeyID names the app's App Attest key (base64, as Apple gives
	// it), with an attestation the first time and an assertion after.
	AppleKeyID       string
	AppleAttestation string
	AppleAssertion   string

	PlayIntegrityToken string
}

func (a Attestation) platform() string {
	apple := a.AppleKeyID != "" || a.AppleAttestation != "" || a.AppleAssertion != ""
	switch {
	case apple && a.PlayIntegrityToken != "":
		return "both"
	case apple:
		return "apple"
	case a.PlayIntegrityToken != "":
		return "android"
	}
	return "none"
}

// errNotAttested is a start that did not prove its app. Its message says
// why, for the log; the app is told only that it failed.
var errNotAttested = errors.New("not attested")

func notAttested(format string, args ...any) error {
	return fmt.Errorf("%w: %s", errNotAttested, fmt.Sprintf(format, args...))
}

// AppChallenge is a challenge for a native app to attest with.
type AppChallenge struct {
	Challenge string
	ExpiresAt time.Time
	Mode      model.AttestationMode
}

// NativeChallenge gives a native app a challenge, when its application
// checks attestation, and says whether it does. Its errors are OAuth errors,
// as the start's are.
func (s *Service) NativeChallenge(ctx context.Context, clientID string) (*AppChallenge, error) {
	app, err := s.nativeApplication(ctx, clientID)
	if err != nil {
		return nil, err
	}
	if app.AppAttestation == model.AttestationOff {
		return &AppChallenge{Mode: model.AttestationOff}, nil
	}

	challenge, hash, err := model.NewSecret()
	if err != nil {
		return nil, err
	}
	kept := &model.AppChallenge{ApplicationID: app.ID, Hash: hash, ExpiresAt: s.now().Add(model.AppChallengeLifetime)}
	if err := s.store.CreateAppChallenge(ctx, kept); err != nil {
		return nil, err
	}

	return &AppChallenge{Challenge: challenge, ExpiresAt: kept.ExpiresAt, Mode: app.AppAttestation}, nil
}

// nativeApplication is the application a native call names, when it may
// sign people in from its own screens.
func (s *Service) nativeApplication(ctx context.Context, clientID string) (*model.Application, error) {
	app, err := s.store.ApplicationByClientID(ctx, clientID)
	switch {
	case clientID == "":
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, "client_id is required")
	case errors.Is(err, store.ErrNotFound):
		return nil, authreq.OAuthError(authreq.ErrInvalidClient, "no application has this client_id")
	case err != nil:
		return nil, err
	}

	switch {
	case !app.IsEnabled:
		return nil, authreq.OAuthError(authreq.ErrUnauthorizedClient, "the application is disabled")
	case !app.NativeSignIn || !app.Profile.SignsInNatively():
		return nil, authreq.OAuthError(authreq.ErrUnauthorizedClient, "this application does not sign people in from its own screens; turn on native sign-in in the panel")
	}
	return app, nil
}

// attestNative holds a start to the application's mode: off checks nothing,
// monitor checks and counts, required refuses what does not pass.
func (s *Service) attestNative(ctx context.Context, app *model.Application, proof Attestation) error {
	if app.AppAttestation == model.AttestationOff {
		return nil
	}

	platform := proof.platform()
	err := s.verifyAttestation(ctx, app, proof, platform)

	outcome := "passed"
	switch {
	case platform == "none":
		outcome = "missing"
	case errors.Is(err, errNotAttested), errors.Is(err, attest.ErrInvalid):
		outcome = "failed"
	case err != nil:
		return err
	}
	if platform == "both" {
		platform = "none"
	}
	metrics.NativeAttestations.WithLabelValues(platform, outcome, string(app.AppAttestation)).Inc()

	if outcome == "passed" {
		return nil
	}
	s.log.Info("a native sign-in did not prove its app",
		"application", app.ID, "platform", platform, "mode", app.AppAttestation, "reason", err)
	if app.AppAttestation != model.AttestationRequired {
		return nil
	}
	if outcome == "missing" {
		return authreq.OAuthError(ErrAttestationFailed, "this application requires app attestation: send a challenge attested with App Attest or Play Integrity")
	}
	return authreq.OAuthError(ErrAttestationFailed, "the app attestation did not prove a genuine app on a genuine device")
}

func (s *Service) verifyAttestation(ctx context.Context, app *model.Application, proof Attestation, platform string) error {
	switch platform {
	case "none":
		return notAttested("nothing sent")
	case "both":
		return notAttested("App Attest and Play Integrity both sent")
	}
	if proof.Challenge == "" {
		return notAttested("no challenge")
	}

	// Taken first, so a failed attempt spends it too.
	now := s.now()
	err := s.store.TakeAppChallenge(ctx, app.ID, model.HashSecret(proof.Challenge), now)
	if errors.Is(err, store.ErrNotFound) {
		return notAttested("the challenge is unknown, expired or already used")
	}
	if err != nil {
		return err
	}

	if platform == "apple" {
		return s.attestApple(ctx, app, proof, now)
	}
	return s.attestAndroid(app, proof, now)
}

func (s *Service) attestApple(ctx context.Context, app *model.Application, proof Attestation, now time.Time) error {
	keyID, err := base64.StdEncoding.DecodeString(proof.AppleKeyID)
	if err != nil || len(keyID) != sha256.Size {
		return notAttested("apple_key_id is not a key id")
	}
	keyName := base64.StdEncoding.EncodeToString(keyID)
	clientDataHash := sha256.Sum256([]byte(proof.Challenge))
	apple := attest.Apple{Roots: s.appleRoots, Now: s.now}

	switch {
	case proof.AppleAttestation != "" && proof.AppleAssertion != "":
		return notAttested("an attestation and an assertion both sent")

	case proof.AppleAttestation != "":
		object, err := base64.StdEncoding.DecodeString(proof.AppleAttestation)
		if err != nil {
			return notAttested("apple_attestation is not base64")
		}
		key, err := apple.VerifyAttestation(object, keyID, clientDataHash[:], app.IOSAppIDs, app.AttestationAllowsDevelopment)
		if err != nil {
			return err
		}
		public, err := x509.MarshalPKIXPublicKey(key.PublicKey)
		if err != nil {
			return err
		}
		err = s.store.CreateAppAttestKey(ctx, &model.AppAttestKey{
			ApplicationID: app.ID, KeyID: keyName, PublicKey: public,
			AppID: key.AppID, Development: key.Development, ExpiresAt: now.Add(model.AppAttestKeyIdle),
		})
		if errors.Is(err, store.ErrDuplicate) {
			return notAttested("the key was attested already")
		}
		return err

	case proof.AppleAssertion != "":
		object, err := base64.StdEncoding.DecodeString(proof.AppleAssertion)
		if err != nil {
			return notAttested("apple_assertion is not base64")
		}
		stored, err := s.store.AppAttestKey(ctx, app.ID, keyName)
		if errors.Is(err, store.ErrNotFound) {
			return notAttested("an unknown key: attest it first")
		}
		if err != nil {
			return err
		}
		if !slices.Contains(app.IOSAppIDs, stored.AppID) {
			return notAttested("the key's app is no longer listed")
		}
		if stored.Development && !app.AttestationAllowsDevelopment {
			return notAttested("a development build's key")
		}
		parsed, err := x509.ParsePKIXPublicKey(stored.PublicKey)
		public, ok := parsed.(*ecdsa.PublicKey)
		if err != nil || !ok {
			return fmt.Errorf("an attested key does not parse: %w", err)
		}

		counter, err := apple.VerifyAssertion(object, clientDataHash[:], public, stored.AppID, uint32(stored.Counter))
		if err != nil {
			return err
		}
		err = s.store.AdvanceAppAttestKey(ctx, stored, int64(counter), now.Add(model.AppAttestKeyIdle))
		if errors.Is(err, store.ErrAlreadyUsed) {
			return notAttested("the assertion's counter was used")
		}
		return err
	}

	return notAttested("apple_key_id without an attestation or an assertion")
}

func (s *Service) attestAndroid(app *model.Application, proof Attestation, now time.Time) error {
	if !app.AttestsAndroid() {
		return notAttested("the application has no Play Integrity keys")
	}
	decryption, err := s.sealer.OpenFor(app.PlayIntegrityDecryptionKeyWhere(), app.PlayIntegrityDecryptionKey)
	if err != nil {
		return fmt.Errorf("opening the Play Integrity key: %w", err)
	}
	verification, err := attest.ParsePlayVerificationKey(app.PlayIntegrityVerificationKey)
	if err != nil {
		return err
	}

	verdict, err := attest.OpenPlayIntegrity(proof.PlayIntegrityToken, attest.PlayKeys{Decryption: decryption, Verification: verification})
	if err != nil {
		return err
	}

	switch {
	case verdict.Nonce != proof.Challenge:
		return notAttested("the token is for another challenge")
	case verdict.Timestamp.Before(now.Add(-model.AppChallengeLifetime - playClockSkew)), verdict.Timestamp.After(now.Add(playClockSkew)):
		return notAttested("the token is not from now")
	case verdict.PackageName != "" && verdict.PackageName != verdict.RequestPackage:
		return notAttested("the token names two packages")
	}

	index := slices.IndexFunc(app.AndroidApps, func(one model.AndroidApp) bool { return one.PackageName == verdict.RequestPackage })
	if index < 0 {
		return notAttested("a package this application does not list")
	}

	switch verdict.AppRecognition {
	case "PLAY_RECOGNIZED":
	case "UNRECOGNIZED_VERSION":
		if !app.AttestationAllowsDevelopment {
			return notAttested("a build Play does not know, which this application does not accept")
		}
	default:
		return notAttested("Play did not evaluate the app")
	}

	if !signedByListed(verdict.CertificateDigests, app.AndroidApps[index].Fingerprints) {
		return notAttested("signed with a certificate this application does not list")
	}
	if !app.PlayIntegrityDeviceVerdict.MetBy(verdict.DeviceVerdicts) {
		return notAttested("the device does not meet %s integrity", app.PlayIntegrityDeviceVerdict)
	}
	return nil
}

func signedByListed(digests, fingerprints []string) bool {
	for _, fingerprint := range fingerprints {
		if digest, ok := attest.DigestOfFingerprint(fingerprint); ok && slices.Contains(digests, digest) {
			return true
		}
	}
	return false
}
