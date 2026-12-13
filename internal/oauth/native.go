package oauth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/signin"
	"github.com/a1i6ek/id/internal/store"
)

// Native sign-in (ADR 0027): a first-party app signs people in from its own
// screens. It starts an authorization request as /oauth2/authorize would,
// drives the same sign-in steps over JSON, and is handed the authorization
// code instead of being redirected with it; the code is exchanged at the
// token endpoint with the PKCE verifier, as any other.

// ErrNativeSignInOff refuses a native call for an application the panel has
// not let sign people in from its own screens, or a request not started
// that way.
var ErrNativeSignInOff = authreq.NewProblem("native_sign_in_off")

// NativeRequest is a native sign-in just started: the handle every later
// call names it by, and the application it is for.
type NativeRequest struct {
	Handle      string
	Application *model.Application
	ExpiresAt   time.Time
}

// StartNative checks an authorization request as /oauth2/authorize does,
// for an application allowed to sign in natively, holds it to the
// application's app attestation, and keeps it. Its errors are OAuth errors
// (*authreq.Error): the caller is the application.
func (s *Service) StartNative(ctx context.Context, p AuthorizeParams, proof Attestation) (*NativeRequest, error) {
	if p.Repeated != "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, p.Repeated+" is repeated")
	}
	if p.RequestURI != "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, "request_uri: a native sign-in sends its parameters here, not pushed first")
	}
	if problem := p.oversized(); problem != "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, problem)
	}
	if p.ResponseType == "" {
		p.ResponseType = "code"
	}

	app, err := s.nativeApplication(ctx, p.ClientID)
	if err != nil {
		return nil, err
	}

	if problem := s.redirectProblem(app, p); problem != "" {
		return nil, authreq.OAuthError(authreq.ErrInvalidRequest, problem)
	}

	code, description, err := s.requestProblem(ctx, app, p)
	if err != nil {
		return nil, err
	}
	if code != "" {
		return nil, authreq.OAuthError(code, description)
	}

	// Last of the checks, as it spends the challenge.
	if err := s.attestNative(ctx, app, proof); err != nil {
		return nil, err
	}

	handle, hash, err := model.NewSecret()
	if err != nil {
		return nil, err
	}

	now := s.now()
	req := &model.AuthorizationRequest{
		HandleHash:          hash,
		ApplicationID:       app.ID,
		RedirectURI:         p.RedirectURI,
		Scope:               strings.Join(strings.Fields(p.Scope), " "),
		State:               p.State,
		Nonce:               p.Nonce,
		CodeChallenge:       p.CodeChallenge,
		CodeChallengeMethod: p.CodeChallengeMethod,
		Resource:            p.Resource,
		LoginHint:           p.LoginHint,
		Native:              true,
		ExpiresAt:           now.Add(model.AuthorizationRequestLifetime),
	}

	if err := s.store.CreateAuthorizationRequest(ctx, req); err != nil {
		return nil, err
	}

	return &NativeRequest{Handle: handle, Application: app, ExpiresAt: req.ExpiresAt}, nil
}

// NativeStatus is where a native sign-in stands after a call.
type NativeStatus string

const (
	// NativeAuthorized: the code is issued.
	NativeAuthorized NativeStatus = "authorized"
	// NativeAgreements: the person accepts the organisation's terms first.
	NativeAgreements NativeStatus = "agreements"
	// NativeConsent: the person allows what the application asks first.
	NativeConsent NativeStatus = "consent"
	// NativeRefused: the sign-in is over without a code.
	NativeRefused NativeStatus = "refused"
)

// NativeStep is what a native sign-in tells the application after a person
// is known: the code, the step still to pass, or the refusal.
type NativeStep struct {
	Status NativeStatus
	Code   string
	State  string
	Issuer string

	Error            string
	ErrorDescription string

	Consent    *ConsentPage
	Agreements *Agreements
}

// Agreements are the organisation's documents a person accepts.
type Agreements struct {
	TermsURL   string
	PrivacyURL string
}

// NativePending is a native sign-in still waiting, by its handle. Any
// other request — one a browser started, or one for an application no
// longer allowed — is refused, so a handle seen in a browser's address
// cannot be answered from here.
func (s *Service) NativePending(ctx context.Context, handle string) (*model.AuthorizationRequest, error) {
	req, err := s.authreq.Pending(ctx, handle)
	if err != nil {
		return nil, err
	}
	if !req.Native || !req.Application.NativeSignIn {
		return nil, ErrNativeSignInOff
	}

	return req, nil
}

// ContinueNative carries a native sign-in on once its person is known.
func (s *Service) ContinueNative(ctx context.Context, handle string, session *signin.Session) (*NativeStep, error) {
	req, err := s.NativePending(ctx, handle)
	if err != nil {
		return nil, err
	}

	next, err := s.conclude(ctx, req, session.User, &session.Record)
	if err != nil {
		return nil, err
	}

	return s.nativeStep(ctx, req, next)
}

// AnswerNativeConsent is the person's answer to the consent the
// application's screen showed, for the session that sign-in made.
func (s *Service) AnswerNativeConsent(ctx context.Context, handle string, allow bool, client authreq.Client) (*NativeStep, error) {
	req, session, err := s.nativeBound(ctx, handle)
	if err != nil {
		return nil, err
	}

	next, err := s.answerConsent(ctx, req, session, allow, client)
	if err != nil {
		return nil, err
	}

	return s.nativeStep(ctx, req, next)
}

// AnswerNativeAgreements is the person's answer to the organisation's terms,
// as the application's screen showed them.
func (s *Service) AnswerNativeAgreements(ctx context.Context, handle string, accept bool, client authreq.Client) (*NativeStep, error) {
	req, session, err := s.nativeBound(ctx, handle)
	if err != nil {
		return nil, err
	}

	next, err := s.answerAgreements(ctx, req, session, accept, client)
	if err != nil {
		return nil, err
	}

	return s.nativeStep(ctx, req, next)
}

// nativeBound is a native sign-in waiting on a step, with the session that
// got it there: only a sign-in that met the flow is bound to one, so a step
// cannot be answered before somebody has signed in.
func (s *Service) nativeBound(ctx context.Context, handle string) (*model.AuthorizationRequest, *signin.Session, error) {
	req, err := s.NativePending(ctx, handle)
	if err != nil {
		return nil, nil, err
	}
	if req.SessionID == nil {
		return nil, nil, authreq.ErrRequestExpired
	}

	record, err := s.store.UserSession(ctx, *req.SessionID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, nil, authreq.ErrRequestExpired
	case err != nil:
		return nil, nil, err
	case !record.Active(s.now()):
		return nil, nil, authreq.ErrRequestExpired
	}

	user, err := s.store.User(ctx, record.UserID)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return nil, nil, authreq.ErrRequestExpired
	case err != nil:
		return nil, nil, err
	case !user.CanSignIn():
		return nil, nil, authreq.ErrRequestExpired
	}

	return req, &signin.Session{Record: *record, User: user}, nil
}

func (s *Service) nativeStep(ctx context.Context, req *model.AuthorizationRequest, next conclusion) (*NativeStep, error) {
	switch {
	case next.ErrorPage != "":
		return &NativeStep{Status: NativeRefused, Error: authreq.ErrInvalidRequest,
			ErrorDescription: "redirect_uri is no longer registered for this application"}, nil
	case next.Refused != nil:
		return &NativeStep{Status: NativeRefused, State: req.State, Issuer: s.issuer,
			Error: next.Refused.Code, ErrorDescription: next.Refused.Description}, nil
	case next.Page == authreq.PageConsent:
		page, err := s.describeRequest(ctx, req.Application, req.Scope, req.Resource)
		if err != nil {
			return nil, err
		}
		return &NativeStep{Status: NativeConsent, Consent: page}, nil
	case next.Page != "":
		organization, err := s.store.Organization(ctx)
		if err != nil {
			return nil, err
		}
		return &NativeStep{Status: NativeAgreements, Agreements: &Agreements{
			TermsURL: organization.TermsURL, PrivacyURL: organization.PrivacyURL,
		}}, nil
	}

	return &NativeStep{Status: NativeAuthorized, Code: next.Code, State: req.State, Issuer: s.issuer}, nil
}
