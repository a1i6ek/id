// The auth site: OAuth 2.0 and OpenID Connect, social and enterprise sign-in,
// the sign-in pages' API (/api/v1/auth) and native sign-in, on ID_AUTH_ADDR.
// Everything about signing in and proving who someone is, and nothing else.

package http

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/id/internal/authreq"
	"github.com/a1i6ek/id/internal/cache"
	"github.com/a1i6ek/id/internal/config"
	"github.com/a1i6ek/id/internal/crypto/jose"
	"github.com/a1i6ek/id/internal/http/auth/login"
	"github.com/a1i6ek/id/internal/http/auth/native"
	"github.com/a1i6ek/id/internal/http/auth/oauth"
	"github.com/a1i6ek/id/internal/http/auth/phonehook"
	"github.com/a1i6ek/id/internal/http/auth/steps"
	"github.com/a1i6ek/id/internal/http/csrf"
	"github.com/a1i6ek/id/internal/http/ratelimit"
	"github.com/a1i6ek/id/internal/http/services"
	"github.com/a1i6ek/id/internal/http/session"
	"github.com/a1i6ek/id/internal/store"
)

func newAuth(cfg config.Config, st *store.Store, sealer *jose.Sealer, log *slog.Logger, provider *services.Provider, shared *cache.Redis) (*gin.Engine, error) {
	r, err := engine(cfg, log, "auth", cfg.Issuer)
	if err != nil {
		return nil, err
	}

	r.Use(session.CookieMode(cfg.SecureUserCookies))

	registerAuthRoutes(r, authHandlers{
		oauth:  oauth.New(oauth.Deps{Requests: provider.Requests, SignIn: provider.SignIn, OAuth: provider.OAuth, OIDC: provider.OIDC, Federation: provider.Federation, Signing: provider.Signing, Log: log, SecureCookies: cfg.SecureUserCookies}),
		login:  login.New(login.Deps{Requests: provider.Requests, SignIn: provider.SignIn, OAuth: provider.OAuth, OIDC: provider.OIDC, Federation: provider.Federation, Log: log, SecureCookies: cfg.SecureUserCookies}),
		steps:  steps.New(steps.Deps{OAuth: provider.OAuth, Log: log}),
		native: native.New(native.Deps{OAuth: provider.OAuth, SignIn: provider.SignIn, Federation: provider.Federation, Log: log, Issuer: cfg.Issuer}),
		hook:   phonehook.New(phonehook.Deps{Store: st, Sealer: sealer, Log: log}),
		limit:  ratelimit.New(cfg.RateLimit).Shared(shared.SessionDB(), "auth").Middleware(),
		tokens: ratelimit.New(cfg.RateLimit*TokenLimitMultiple).Shared(shared.SessionDB(), "token").Middleware(),
		csrf:   csrf.New([]string{config.Origin(cfg.SignInURL)}),
		ready:  ready(provider.OIDC),
	})

	return r, nil
}

type authHandlers struct {
	oauth  *oauth.Handler
	login  *login.Handler
	steps  *steps.Handler
	native *native.Handler
	hook   *phonehook.Handler
	limit  gin.HandlerFunc
	tokens gin.HandlerFunc
	csrf   gin.HandlerFunc
	ready  gin.HandlerFunc
}

// registerAuthRoutes mounts every route of the auth site. What a path does is
// in the handler, but that a path exists — and on which site — is only ever
// here.
func registerAuthRoutes(r *gin.Engine, h authHandlers) {
	r.GET("/healthz", health)
	r.GET("/readyz", h.ready)

	r.GET(authreq.PathDiscovery, h.oauth.Discovery)
	r.GET(authreq.PathJWKS, h.oauth.JWKS)
	r.GET(authreq.PathAppleAssociation, h.oauth.AppleAssociation)
	r.GET(authreq.PathAssetLinks, h.oauth.AssetLinks)
	// Authorize writes a row per request, so it shares the token endpoints'
	// loose per-address limit.
	r.GET(authreq.PathAuthorize, h.tokens, h.oauth.Authorize)
	r.POST(authreq.PathAuthorize, h.tokens, h.oauth.Authorize)
	r.POST(authreq.PathToken, h.tokens, h.oauth.Token)
	r.POST(authreq.PathPushedAuthorization, h.tokens, h.oauth.PushAuthorization)
	r.POST(authreq.PathDeviceAuthorization, h.tokens, h.oauth.StartDevice)
	r.POST(authreq.PathRegistration, h.tokens, h.oauth.RegisterClient)
	r.GET(authreq.PathUserInfo, h.oauth.UserInfo)
	r.POST(authreq.PathUserInfo, h.oauth.UserInfo)
	r.GET(authreq.PathLogout, h.oauth.Logout)
	r.POST(authreq.PathLogout, h.oauth.Logout)
	r.POST(authreq.PathRevoke, h.tokens, h.oauth.Revoke)
	r.POST(authreq.PathIntrospect, h.tokens, h.oauth.Introspect)

	// Social sign-in. The callback also answers POST and sits outside CSRF
	// because Apple posts its answer from its own form.
	r.GET(authreq.PathSocialStart, h.limit, h.oauth.SocialStart)
	r.GET(authreq.PathSocialCallback, h.limit, h.oauth.SocialCallback)
	r.POST(authreq.PathSocialCallback, h.limit, h.oauth.SocialCallback)

	// Enterprise SSO. The SAML ACS takes the provider's posted form, so it is
	// outside CSRF, and the browser then comes back to it with a GET; start
	// and ACS are rate limited because anyone can call them.
	r.GET(authreq.PathSSOStart, h.limit, h.oauth.SSOStart)
	r.GET(authreq.PathSSOCallback, h.limit, h.oauth.SSOCallback)
	r.POST(authreq.PathSSOACS, h.limit, h.oauth.SSOAssertion)
	r.GET(authreq.PathSSOACS, h.limit, h.oauth.SSOAssertionReturn)
	r.GET(authreq.PathSSOMetadata, h.oauth.SSOMetadata)
	r.GET(authreq.PathSSOJWKS, h.oauth.SSOJWKS)

	// The organisation's logo, for the sign-in pages: anyone may see it, and
	// the path is the provider's, which puts it in their addresses.
	r.GET(authreq.PathOrganizationLogo, h.login.OrganizationLogo)

	// Meta's WhatsApp webhook: posted from Meta's servers, so outside CSRF,
	// and not rate limited, since a busy hour's reports come from few
	// addresses. A post is taken only with the app secret's signature.
	r.GET(phonehook.Path, h.hook.Verify)
	r.POST(phonehook.Path, h.hook.Receive)

	// Everything under /api/v1 is called by the sign-in pages with the
	// person's session cookie, so it only takes changes from their origin.
	v1 := r.Group("/api/v1", h.csrf)
	{
		pages := v1.Group("/auth")
		pages.GET("/organization", h.login.Organization)
		pages.GET("/social-providers", h.login.SocialProviders)
		pages.GET("/sso", h.login.SSOButtons)
		pages.POST("/sso/discover", h.limit, h.login.DiscoverSSO)
		pages.GET("/requests/:handle", h.login.Request)
		pages.GET("/login-options", h.login.LoginOptions)
		pages.GET("/languages", h.login.Languages)
		pages.GET("/languages/:code", h.login.LanguageText)
		pages.GET("/applications/:client_id", h.login.Application)
		pages.POST("/login", h.limit, h.login.Login)
		pages.POST("/login/start", h.limit, h.login.Start)
		pages.POST("/login/code", h.limit, h.login.Code)
		pages.POST("/login/code/resend", h.limit, h.login.ResendCode)
		pages.POST("/login/phone/code", h.limit, h.login.PhoneCode)
		pages.POST("/login/phone/resend", h.limit, h.login.ResendPhoneCode)
		pages.GET("/login/second-factor", h.login.SecondFactor)
		pages.POST("/login/second-factor", h.limit, h.login.SubmitSecondFactor)
		pages.POST("/login/second-factor/authenticator", h.limit, h.login.BeginEnrolAuthenticator)
		pages.POST("/login/second-factor/authenticator/confirm", h.limit, h.login.EnrolAuthenticator)
		pages.POST("/login/second-factor/passkeys", h.limit, h.login.BeginEnrolPasskey)
		pages.POST("/login/second-factor/passkeys/finish", h.limit, h.login.EnrolPasskey)
		pages.POST("/login/second-factor/leave", h.limit, h.login.LeaveSecondFactor)
		pages.POST("/login/passkey", h.limit, h.login.BeginPasskey)
		pages.POST("/login/passkey/finish", h.limit, h.login.FinishPasskey)
		pages.POST("/register", h.limit, h.login.Register)
		pages.POST("/forgot-password", h.limit, h.login.ForgotPassword)
		pages.GET("/reset-password", h.login.CheckReset)
		pages.POST("/reset-password", h.limit, h.login.ResetPassword)
		pages.POST("/verify-email", h.limit, h.login.VerifyEmail)
		pages.POST("/logout", h.login.Logout)

		// The steps of a sign-in that need the person signed in here.
		signedIn := pages.Group("", h.login.RequireSession)
		signedIn.GET("/me", h.login.Me)
		signedIn.GET("/consent", h.steps.Consent)
		signedIn.POST("/consent", h.steps.AnswerConsent)
		signedIn.POST("/agreements", h.steps.AnswerAgreements)
		signedIn.GET("/device", h.limit, h.steps.Device)
		signedIn.POST("/device", h.limit, h.steps.AnswerDevice)
		signedIn.POST("/step-up", h.limit, h.login.StepUp)

		// Native sign-in (ADR 0027): an application's own screens, which
		// send no Origin and no cookie; every call names its sign-in by a
		// handle in the body.
		apps := v1.Group("/native", h.native.NoStore, h.limit)
		apps.POST("/challenge", h.native.Challenge)
		apps.POST("/start", h.native.Start)
		apps.POST("/password", h.native.Password)
		apps.POST("/register", h.native.Register)
		apps.POST("/forgot-password", h.native.ForgotPassword)
		apps.POST("/login/start", h.native.StartCode)
		apps.POST("/email/code", h.native.EmailCode)
		apps.POST("/email/resend", h.native.ResendEmail)
		apps.POST("/phone/code", h.native.PhoneCode)
		apps.POST("/phone/resend", h.native.ResendPhone)
		apps.POST("/passkey", h.native.BeginPasskey)
		apps.POST("/passkey/finish", h.native.FinishPasskey)
		apps.POST("/social/:slug", h.native.AppToken)
		apps.POST("/second-factor/options", h.native.SecondFactorOptions)
		apps.POST("/second-factor", h.native.SecondFactor)
		apps.POST("/second-factor/authenticator", h.native.BeginAuthenticator)
		apps.POST("/second-factor/authenticator/confirm", h.native.ConfirmAuthenticator)
		apps.POST("/second-factor/leave", h.native.LeaveSecondFactor)
		apps.POST("/agreements", h.native.Agreements)
		apps.POST("/consent", h.native.Consent)
	}

	r.NoRoute(notFound)
}
