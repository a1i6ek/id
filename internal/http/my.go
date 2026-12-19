// The my site: each person's own profile and settings (/api/v1/my), on
// ID_MY_ADDR, called by the account app's server with the person's token.

package http

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/id/internal/cache"
	"github.com/a1i6ek/id/internal/config"
	"github.com/a1i6ek/id/internal/http/csrf"
	"github.com/a1i6ek/id/internal/http/my/profile"
	"github.com/a1i6ek/id/internal/http/my/twostep"
	"github.com/a1i6ek/id/internal/http/ratelimit"
	"github.com/a1i6ek/id/internal/http/services"
	"github.com/a1i6ek/id/internal/http/signedin"
)

func newMy(cfg config.Config, log *slog.Logger, provider *services.Provider, shared *cache.Redis) (*gin.Engine, error) {
	r, err := engine(cfg, log, "my", cfg.MyURL)
	if err != nil {
		return nil, err
	}

	registerMyRoutes(r, myHandlers{
		profile: profile.New(profile.Deps{SignIn: provider.SignIn, Log: log}),
		twoStep: twostep.New(twostep.Deps{SignIn: provider.SignIn, Log: log}),
		require: signedin.RequireToken(provider.OAuth, log),
		limit:   ratelimit.New(cfg.RateLimit).Shared(shared.SessionDB(), "my").Middleware(),
		csrf:    csrf.New([]string{config.Origin(cfg.MyURL)}),
		ready:   ready(provider.OIDC),
	})

	return r, nil
}

type myHandlers struct {
	profile *profile.Handler
	twoStep *twostep.Handler
	require gin.HandlerFunc
	limit   gin.HandlerFunc
	csrf    gin.HandlerFunc
	ready   gin.HandlerFunc
}

// registerMyRoutes mounts the account API: the account app's server calls
// it with the person's access token, and nothing else reaches it.
func registerMyRoutes(r *gin.Engine, h myHandlers) {
	r.GET("/healthz", health)
	r.GET("/readyz", h.ready)

	own := r.Group("/api/v1/my", h.csrf, h.require)
	{
		own.GET("/me", h.profile.Me)
		own.PATCH("/me", h.profile.UpdateMe)
		own.DELETE("/me", h.limit, h.profile.DeleteMe)
		own.GET("/avatar", h.profile.Avatar)
		own.PUT("/avatar", h.limit, h.profile.SetAvatar)
		own.DELETE("/avatar", h.limit, h.profile.RemoveAvatar)
		own.POST("/password", h.limit, h.profile.ChangePassword)
		own.POST("/email", h.limit, h.profile.ChangeEmail)
		own.GET("/sessions", h.profile.Sessions)
		own.DELETE("/sessions/:id", h.profile.EndSession)
		own.GET("/connected-applications", h.profile.Applications)
		own.DELETE("/connected-applications/:client_id", h.profile.Disconnect)
		own.GET("/two-step", h.twoStep.TwoStep)
		own.POST("/two-step/authenticator", h.limit, h.twoStep.BeginAuthenticator)
		own.POST("/two-step/authenticator/confirm", h.limit, h.twoStep.ConfirmAuthenticator)
		own.POST("/two-step/passkeys", h.limit, h.twoStep.BeginPasskey)
		own.POST("/two-step/passkeys/finish", h.twoStep.FinishPasskey)
		own.DELETE("/two-step/factors/:id", h.limit, h.twoStep.RemoveFactor)
		own.POST("/two-step/recovery-codes", h.limit, h.twoStep.NewRecoveryCodes)
	}

	r.NoRoute(notFound)
}
