package federation

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/crypto/jose"
	"github.com/a1i6ek/id/internal/model"
)

// An id_token an app hands over never passed through this server's own
// exchange with the provider, so it is believed only on the provider's
// signature, from the provider's issuer, for a client the panel lists, and
// for this sign-in's nonce.
func TestAnAppTokenIsHeldToItsProviderAndTheListedApps(t *testing.T) {
	now := time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)
	key := signingKey(t, "google-1")
	service := serviceWithKeys(&publishedKeys{keys: []jose.Key{key}}, &clock{at: now})

	google := &model.SocialProvider{
		Kind: model.SocialGoogle, Slug: "google", ClientID: "web.apps.googleusercontent.com",
		NativeClientIDs: model.StringList{"ios.apps.googleusercontent.com", "android.apps.googleusercontent.com"},
	}
	custom := &model.SocialProvider{Kind: model.SocialOIDC, Slug: "in-house", ClientID: "in-house-app"}

	const nonce = "this-sign-in"
	claims := func(change func(map[string]any)) map[string]any {
		base := map[string]any{
			"iss": "https://accounts.google.com", "aud": "ios.apps.googleusercontent.com",
			"sub": "1170", "exp": now.Add(time.Hour).Unix(), "nonce": nonce,
		}
		if change != nil {
			change(base)
		}
		return base
	}

	tests := []struct {
		name     string
		provider *model.SocialProvider
		token    string
		want     error
	}{
		{name: "an iOS app's token", provider: google, token: signedIDToken(t, key, claims(nil))},
		{
			name: "an Android app's token, for the web client and authorised by the app", provider: google,
			token: signedIDToken(t, key, claims(func(c map[string]any) {
				c["aud"], c["azp"] = "web.apps.googleusercontent.com", "android.apps.googleusercontent.com"
			})),
		},
		{
			name: "the issuer without its scheme, as Google sometimes writes it", provider: google,
			token: signedIDToken(t, key, claims(func(c map[string]any) { c["iss"] = "accounts.google.com" })),
		},
		{
			name: "another app's token", provider: google, want: authreq.ErrSocialUpstream,
			token: signedIDToken(t, key, claims(func(c map[string]any) { c["aud"] = "someone-else.apps.googleusercontent.com" })),
		},
		{
			name: "authorised by an app nobody listed", provider: google, want: authreq.ErrSocialUpstream,
			token: signedIDToken(t, key, claims(func(c map[string]any) { c["azp"] = "someone-else.apps.googleusercontent.com" })),
		},
		{
			name: "another issuer", provider: google, want: authreq.ErrSocialUpstream,
			token: signedIDToken(t, key, claims(func(c map[string]any) { c["iss"] = "https://accounts.example" })),
		},
		{
			name: "another sign-in's nonce", provider: google, want: authreq.ErrSocialUpstream,
			token: signedIDToken(t, key, claims(func(c map[string]any) { c["nonce"] = "another-sign-in" })),
		},
		{
			name: "no nonce", provider: google, want: authreq.ErrSocialUpstream,
			token: signedIDToken(t, key, claims(func(c map[string]any) { delete(c, "nonce") })),
		},
		{name: "not signed", provider: google, token: unsignedIDToken(t, claims(nil)), want: authreq.ErrSocialUpstream},
		{name: "signed by somebody else", provider: google, token: signedIDToken(t, signingKey(t, "google-1"), claims(nil)), want: authreq.ErrSocialUpstream},
		{
			name: "expired", provider: google, want: authreq.ErrSocialExpired,
			token: signedIDToken(t, key, claims(func(c map[string]any) { c["exp"] = now.Add(-time.Hour).Unix() })),
		},
		{
			name: "a kind with no published keys to check it by", provider: custom, want: authreq.ErrSocialUnknown,
			token: unsignedIDToken(t, claims(func(c map[string]any) { c["aud"] = "in-house-app" })),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.appTokenClaims(context.Background(), tt.provider, tt.token, nonce)
			if !errors.Is(err, tt.want) {
				t.Fatalf("appTokenClaims = %v, want %v", err, tt.want)
			}
			if tt.want == nil && claimString(got, "sub") != "1170" {
				t.Errorf("claims = %v", got)
			}
		})
	}
}
