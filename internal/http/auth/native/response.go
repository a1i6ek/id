package native

import (
	"time"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/oauth"
)

// startResponse is a native sign-in just started: the handle every later
// call names, and what the application's screens may offer under its flow.
type startResponse struct {
	Request     string                    `json:"request"`
	ExpiresAt   time.Time                 `json:"expires_at"`
	Application authreq.PublicApplication `json:"application"`
	Login       model.PublicLoginOptions  `json:"login"`
	Providers   []providerResponse        `json:"providers"`
	// AppNonce is passed to a provider's own SDK, and comes back in its
	// id_token.
	AppNonce string `json:"app_nonce"`
}

// challengeResponse is a challenge to attest with, and whether the
// application checks attestation at all: with it off, there is none.
type challengeResponse struct {
	Challenge   string     `json:"challenge,omitempty"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	Attestation string     `json:"attestation"`
}

// providerResponse is a social provider the flow offers: AppTokens says its
// SDK's id_token is taken, BrowserURL is where the system browser starts it.
type providerResponse struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	AppTokens  bool   `json:"app_tokens"`
	BrowserURL string `json:"browser_url"`
}

// Where a native sign-in stands after a call that may finish it.
const (
	statusSecondFactor           = "second_factor"
	statusPasswordChangeRequired = "password_change_required"
)

// stepResponse is where a native sign-in stands: Status says which of the
// other fields are set.
type stepResponse struct {
	// Status is authorized, second_factor, agreements, consent, refused or
	// password_change_required.
	Status string `json:"status"`

	// authorized: the code to exchange at the token endpoint, with the
	// request's state and this server's issuer (RFC 9207).
	Code   string `json:"code,omitempty"`
	State  string `json:"state,omitempty"`
	Issuer string `json:"iss,omitempty"`

	// second_factor: the handle the second-factor calls name.
	SecondFactor string `json:"second_factor,omitempty"`

	// agreements and consent: what the person is shown.
	Agreements *agreementsResponse `json:"agreements,omitempty"`
	Consent    *oauth.ConsentPage  `json:"consent,omitempty"`

	// refused: an OAuth error, as a redirect would have carried it.
	Error            string `json:"error,omitempty"`
	ErrorDescription string `json:"error_description,omitempty"`

	// password_change_required: the token to set a new password with.
	ResetToken string `json:"reset_token,omitempty"`

	// RecoveryCodes come once, with a first factor set up while signing in.
	RecoveryCodes []string `json:"recovery_codes,omitempty"`
}

type agreementsResponse struct {
	TermsURL   string `json:"terms_url"`
	PrivacyURL string `json:"privacy_url"`
}

func newStepResponse(step *oauth.NativeStep) stepResponse {
	response := stepResponse{
		Status:           string(step.Status),
		Code:             step.Code,
		State:            step.State,
		Issuer:           step.Issuer,
		Consent:          step.Consent,
		Error:            step.Error,
		ErrorDescription: step.ErrorDescription,
	}
	if step.Agreements != nil {
		response.Agreements = &agreementsResponse{TermsURL: step.Agreements.TermsURL, PrivacyURL: step.Agreements.PrivacyURL}
	}

	return response
}
