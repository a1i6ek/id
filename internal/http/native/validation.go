package native

import (
	"strings"

	"github.com/a1i6ek/id/internal/http/respond"
	"github.com/a1i6ek/id/internal/http/signedin"
	"github.com/a1i6ek/id/internal/http/validate"
)

// maxPasskeyResponse is far more than any authenticator's answer.
const maxPasskeyResponse = 16 << 10

func (r *startRequest) validate() error {
	r.ClientID = strings.TrimSpace(r.ClientID)
	r.RedirectURI = strings.TrimSpace(r.RedirectURI)
	return validate.Struct(r)
}

func (r *challengeRequest) validate() error {
	r.ClientID = strings.TrimSpace(r.ClientID)
	return validate.Struct(r)
}

func (r *passwordRequest) validate() error {
	r.Email = strings.TrimSpace(r.Email)
	return validate.Struct(r)
}

func (r *registerRequest) validate() error {
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	r.FirstName = strings.TrimSpace(r.FirstName)
	r.LastName = strings.TrimSpace(r.LastName)
	if err := validate.Struct(r); err != nil {
		return err
	}
	return signedin.CheckPassword(r.Password)
}

func (r *emailRequest) validate() error {
	r.Email = strings.TrimSpace(r.Email)
	return validate.Struct(r)
}

func (r *phoneRequest) validate() error {
	r.Channel = strings.ToLower(strings.TrimSpace(r.Channel))
	return validate.Struct(r)
}

func (r *codeRequest) validate() error {
	r.Code = strings.TrimSpace(r.Code)
	return validate.Struct(r)
}

func (r *resendRequest) validate() error {
	return validate.Struct(r)
}

func (r *phoneResendRequest) validate() error {
	r.Channel = strings.ToLower(strings.TrimSpace(r.Channel))
	return validate.Struct(r)
}

func (r *passkeyStartRequest) validate() error {
	return validate.Struct(r)
}

func (r *passkeyFinishRequest) validate() error {
	if len(r.Response) == 0 || len(r.Response) > maxPasskeyResponse {
		return respond.InvalidBody.With()
	}
	return validate.Struct(r)
}

func (r *appTokenRequest) validate() error {
	r.IDToken = strings.TrimSpace(r.IDToken)
	r.FirstName = strings.TrimSpace(r.FirstName)
	r.LastName = strings.TrimSpace(r.LastName)
	return validate.Struct(r)
}

func (r *secondFactorRequest) validate() error {
	r.Code = strings.ReplaceAll(strings.TrimSpace(r.Code), " ", "")
	if len(r.Passkey) > maxPasskeyResponse {
		return respond.InvalidBody.With()
	}
	return validate.Struct(r)
}

func (r *answerRequest) validate() error {
	return validate.Struct(r)
}

func (r *forgotRequest) validate() error {
	r.Email = strings.TrimSpace(r.Email)
	return validate.Struct(r)
}
