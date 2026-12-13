package native

import "encoding/json"

// startRequest is an authorization request, as /oauth2/authorize takes it,
// from an application signing people in from its own screens.
type startRequest struct {
	ClientID     string `json:"client_id" validate:"max=255"`
	RedirectURI  string `json:"redirect_uri" validate:"max=512"`
	ResponseType string `json:"response_type" validate:"max=16"`
	// The rest are held to the authorization endpoint's limits
	// (AuthorizeParams.oversized), as its OAuth error.
	Scope               string `json:"scope"`
	State               string `json:"state"`
	Nonce               string `json:"nonce"`
	CodeChallenge       string `json:"code_challenge" validate:"max=128"`
	CodeChallengeMethod string `json:"code_challenge_method"`
	Resource            string `json:"resource"`
	LoginHint           string `json:"login_hint"`

	// Attestation proves a genuine app on a genuine device, when the
	// application checks it.
	Attestation attestationRequest `json:"attestation"`
}

// attestationRequest is a challenge attested by App Attest (a key's
// attestation the first time, an assertion after) or by Play Integrity.
type attestationRequest struct {
	Challenge          string `json:"challenge" validate:"max=64"`
	AppleKeyID         string `json:"apple_key_id" validate:"max=64"`
	AppleAttestation   string `json:"apple_attestation" validate:"max=16384"`
	AppleAssertion     string `json:"apple_assertion" validate:"max=4096"`
	PlayIntegrityToken string `json:"play_integrity_token" validate:"max=16384"`
}

// challengeRequest asks for a challenge to attest with.
type challengeRequest struct {
	ClientID string `json:"client_id" validate:"required,max=255"`
}

// passwordRequest signs in with an address and its password.
type passwordRequest struct {
	Request  string `json:"request" validate:"required,max=64"`
	Email    string `json:"email" validate:"required,max=255"`
	Password string `json:"password" validate:"required,max=128"`
}

type registerRequest struct {
	Request     string `json:"request" validate:"required,max=64"`
	Email       string `json:"email" validate:"required,email,max=255"`
	Password    string `json:"password" validate:"required,max=128"`
	FirstName   string `json:"first_name" validate:"max=100"`
	LastName    string `json:"last_name" validate:"max=100"`
	AcceptTerms bool   `json:"accept_terms"`
}

// emailRequest is the address to send a code to.
type emailRequest struct {
	Request string `json:"request" validate:"required,max=64"`
	Email   string `json:"email" validate:"required,email,max=255"`
}

// phoneRequest is the number to send a code to, and how.
type phoneRequest struct {
	Request string `json:"request" validate:"required,max=64"`
	Phone   string `json:"phone" validate:"required,max=32"`
	Channel string `json:"channel" validate:"required,max=16"`
}

// codeRequest is a code typed back, under the handle its start answered;
// accept_terms is what a new account agrees to the terms with.
type codeRequest struct {
	Handle      string `json:"handle" validate:"required,max=64"`
	Code        string `json:"code" validate:"required,max=16"`
	AcceptTerms bool   `json:"accept_terms"`
}

type resendRequest struct {
	Handle string `json:"handle" validate:"required,max=64"`
}

type phoneResendRequest struct {
	Handle  string `json:"handle" validate:"required,max=64"`
	Channel string `json:"channel" validate:"required,max=16"`
}

type passkeyStartRequest struct {
	Request string `json:"request" validate:"required,max=64"`
}

type passkeyFinishRequest struct {
	Handle   string          `json:"handle" validate:"required,max=64"`
	Response json.RawMessage `json:"response"`
}

// appTokenRequest is an id_token from a provider's own SDK, with the name
// the app was given beside it where the token carries none.
type appTokenRequest struct {
	Request   string `json:"request" validate:"required,max=64"`
	IDToken   string `json:"id_token" validate:"required,max=8192"`
	FirstName string `json:"first_name" validate:"max=100"`
	LastName  string `json:"last_name" validate:"max=100"`
}

// secondFactorRequest names a sign-in waiting for its second factor; Code or
// Passkey answer it.
type secondFactorRequest struct {
	SecondFactor string          `json:"second_factor" validate:"required,max=64"`
	Code         string          `json:"code" validate:"max=32"`
	Passkey      json.RawMessage `json:"passkey"`
}

// answerRequest is the person's answer to the Agreements or Consent step.
type answerRequest struct {
	Request string `json:"request" validate:"required,max=64"`
	Yes     bool   `json:"yes"`
}

type forgotRequest struct {
	Request  string `json:"request" validate:"required,max=64"`
	Email    string `json:"email" validate:"required,email,max=255"`
	Language string `json:"language" validate:"max=16"`
}
