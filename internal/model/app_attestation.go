package model

import (
	"fmt"
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/id/internal/crypto/attest"
)

// AttestationMode is whether a native sign-in must prove it comes from a
// genuine build of the app on a genuine device: App Attest on iOS, Play
// Integrity on Android.
type AttestationMode string

const (
	// AttestationOff checks nothing.
	AttestationOff AttestationMode = "off"
	// AttestationMonitor checks what the app sends and counts the outcome,
	// but refuses nothing: for the weeks while builds without it are still
	// in use.
	AttestationMonitor AttestationMode = "monitor"
	// AttestationRequired refuses a native sign-in that does not prove it.
	AttestationRequired AttestationMode = "required"
)

var AttestationModes = []AttestationMode{AttestationOff, AttestationMonitor, AttestationRequired}

func (m AttestationMode) Valid() bool {
	return slices.Contains(AttestationModes, m)
}

// DeviceVerdict is the least Play Integrity must say of an Android device.
type DeviceVerdict string

const (
	// VerdictBasic: it may be rooted or an emulator, but is not tampered
	// with in ways Google can see.
	VerdictBasic DeviceVerdict = "basic"
	// VerdictDevice: a genuine, certified Android device.
	VerdictDevice DeviceVerdict = "device"
	// VerdictStrong: one with recent security updates and a hardware-backed
	// proof of its boot.
	VerdictStrong DeviceVerdict = "strong"
)

var DeviceVerdicts = []DeviceVerdict{VerdictBasic, VerdictDevice, VerdictStrong}

func (v DeviceVerdict) Valid() bool {
	return slices.Contains(DeviceVerdicts, v)
}

// MetBy says whether Play Integrity's device labels meet the verdict: a
// stronger label meets a weaker one.
func (v DeviceVerdict) MetBy(labels []string) bool {
	enough := map[DeviceVerdict][]string{
		VerdictBasic:  {"MEETS_BASIC_INTEGRITY", "MEETS_DEVICE_INTEGRITY", "MEETS_STRONG_INTEGRITY"},
		VerdictDevice: {"MEETS_DEVICE_INTEGRITY", "MEETS_STRONG_INTEGRITY"},
		VerdictStrong: {"MEETS_STRONG_INTEGRITY"},
	}[v]
	for _, label := range labels {
		if slices.Contains(enough, label) {
			return true
		}
	}
	return false
}

// AttestsAndroid says the application has what Play Integrity needs: its
// packages and both keys from the Play Console.
func (a Application) AttestsAndroid() bool {
	return len(a.AndroidApps) > 0 && len(a.PlayIntegrityDecryptionKey) > 0 && a.PlayIntegrityVerificationKey != ""
}

func (a Application) checkAttestation() error {
	if !a.AppAttestation.Valid() {
		return fmt.Errorf("app_attestation must be one of: off, monitor, required")
	}
	if !a.PlayIntegrityDeviceVerdict.Valid() {
		return fmt.Errorf("play_integrity_device_verdict must be one of: basic, device, strong")
	}
	if a.PlayIntegrityVerificationKey != "" {
		if _, err := attest.ParsePlayVerificationKey(a.PlayIntegrityVerificationKey); err != nil {
			return fmt.Errorf("play_integrity_verification_key: the Play Console's verification key, a P-256 public key in base64")
		}
	}
	if (len(a.PlayIntegrityDecryptionKey) > 0) != (a.PlayIntegrityVerificationKey != "") {
		return fmt.Errorf("play_integrity: give both keys from the Play Console, the decryption key and the verification key")
	}

	if a.AppAttestation == AttestationOff {
		return nil
	}
	switch {
	case a.Profile != ProfileNative:
		return fmt.Errorf("app_attestation: only a mobile app proves itself with App Attest or Play Integrity")
	case len(a.IOSAppIDs) == 0 && !a.AttestsAndroid():
		return fmt.Errorf("app_attestation: list the app's iOS app IDs, or its Android packages and the Play Integrity keys, for it to prove itself with")
	case a.AppAttestation == AttestationRequired && len(a.AndroidApps) > 0 && !a.AttestsAndroid():
		return fmt.Errorf("app_attestation: the Android packages need the Play Integrity keys, or every Android sign-in is refused")
	}
	return nil
}

// AppChallengeLifetime is how long a native app has to attest with a
// challenge, once given it.
const AppChallengeLifetime = 5 * time.Minute

// AppChallenge is a challenge given to a native app to attest with, kept
// hashed and taken once.
type AppChallenge struct {
	Base

	ApplicationID uuid.UUID    `gorm:"type:uuid;not null;index"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE"`

	Hash      string    `gorm:"size:64;not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"not null;index"`
	UsedAt    *time.Time
}

func (AppChallenge) TableName() string {
	return "app_challenges"
}

// AppAttestKeyIdle is how long an attested key is kept unused: an app
// deleted from a phone never says so.
const AppAttestKeyIdle = 365 * 24 * time.Hour

// AppAttestKey is an App Attest key Apple proved, by the id the app names
// it with: its public key, the app it was made for, and the counter of its
// last assertion, which only rises.
type AppAttestKey struct {
	Base

	ApplicationID uuid.UUID    `gorm:"type:uuid;not null;uniqueIndex:idx_app_attest_keys_key"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE"`
	KeyID         string       `gorm:"size:64;not null;uniqueIndex:idx_app_attest_keys_key"`

	PublicKey   []byte    `gorm:"not null"`
	AppID       string    `gorm:"size:255;not null"`
	Development bool      `gorm:"not null;default:false"`
	Counter     int64     `gorm:"not null;default:0"`
	ExpiresAt   time.Time `gorm:"not null;index"`
}

func (AppAttestKey) TableName() string {
	return "app_attest_keys"
}
