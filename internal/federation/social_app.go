package federation

import (
	"context"
	"encoding/hex"
	"slices"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/signin"
)

// Signing in with an id_token a provider's own app SDK gave the
// organisation's app (Sign in with Google, Sign in with Apple), for a native
// sign-in (ADR 0027). Nothing passes through a browser, so the token is
// trusted only on its signature against the provider's published keys, its
// issuer, an audience the panel lists, and the nonce this server gave the
// sign-in.

// AppNonce is the nonce a native sign-in passes to a provider's SDK, which
// its id_token must carry back: a keyed hash of the sign-in's handle, so a
// token issued for another sign-in, or another app, is refused.
func (s *Service) AppNonce(request string) string {
	return hex.EncodeToString(s.sealer.Tag("app social nonce", []byte(request)))
}

// AppToken is what the app sends from the provider's SDK. A first and last
// name are taken only where the token has none (Apple gives the name to the
// app alone, and only the first time).
type AppToken struct {
	Request   string
	IDToken   string
	FirstName string
	LastName  string
}

// SignInWithAppToken signs in, or up, with an id_token from the provider's
// own SDK, under the flow of the request it names.
func (s *Service) SignInWithAppToken(ctx context.Context, slug string, sent AppToken, client authreq.Client) (*signin.SignInResult, error) {
	provider, err := s.socialProvider(ctx, slug)
	if err != nil {
		return nil, err
	}

	spec := provider.Spec()
	if !spec.NativeTokens() {
		return nil, authreq.ErrSocialUnknown
	}

	flow, err := s.signin.FlowFor(ctx, sent.Request)
	if err != nil {
		return nil, err
	}
	if !flow.Offers(model.StepSocial) {
		return nil, authreq.ErrSocialNotOffered
	}

	claims, err := s.appTokenClaims(ctx, provider, sent.IDToken, s.AppNonce(sent.Request))
	if err != nil {
		return nil, err
	}

	identity := readIdentity(spec, claims, nil)
	if identity.Subject == "" {
		s.log.Error("an app's id_token named no subject", "provider", provider.Slug)
		return nil, authreq.ErrSocialUpstream
	}
	if identity.FirstName == "" && identity.LastName == "" {
		identity.FirstName, identity.LastName = sent.FirstName, sent.LastName
	}

	return s.signInWithIdentity(ctx, provider, identity, sent.Request, client)
}

// appTokenClaims checks an id_token an app was given by the provider's SDK:
// signed with the provider's published keys, by its issuer, for its web
// client or one of the app client ids the panel lists, carrying the nonce.
func (s *Service) appTokenClaims(ctx context.Context, provider *model.SocialProvider, idToken, nonce string) (map[string]any, error) {
	spec := provider.Spec()
	if !spec.NativeTokens() {
		return nil, authreq.ErrSocialUnknown
	}

	return s.checkIDToken(ctx, provider, idToken, nonce, tokenRules{
		audiences: append([]string{provider.ClientID}, provider.NativeClientIDs...),
		issuers:   slices.Clone(spec.TokenIssuers()),
		signed:    true,
	})
}
