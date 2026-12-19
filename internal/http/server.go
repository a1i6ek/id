// Package http builds the server's three sites, each a router on a listener
// of its own (ADR 0030), and their route tables: auth (OAuth 2.0 / OpenID
// Connect and the sign-in pages' API), my (the account API, called with the
// account app's tokens) and admin (the admin API). A path exists on one of
// them only.
package http

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/id/internal/cache"
	"github.com/a1i6ek/id/internal/config"
	"github.com/a1i6ek/id/internal/crypto/jose"
	"github.com/a1i6ek/id/internal/http/cors"
	"github.com/a1i6ek/id/internal/http/middleware"
	"github.com/a1i6ek/id/internal/http/respond"
	"github.com/a1i6ek/id/internal/http/services"
	"github.com/a1i6ek/id/internal/oidc"
	"github.com/a1i6ek/id/internal/store"
)

// TokenLimitMultiple loosens the provider's endpoints relative to the sign-in
// pages: one application backend may refresh tokens for a whole company from
// one address.
const TokenLimitMultiple = 10

// Handlers are the three sites, one for each listener.
type Handlers struct {
	Auth  http.Handler
	My    http.Handler
	Admin http.Handler
}

// New builds the three sites. Each keeps a router of its own, because each
// has its own callers, cookies, origin, HSTS and rate limits: which listener
// a request reaches decides all of them at once.
func New(cfg config.Config, st *store.Store, sealer *jose.Sealer, log *slog.Logger, provider *services.Provider, shared *cache.Redis) (Handlers, error) {
	authRouter, err := newAuth(cfg, st, sealer, log, provider, shared)
	if err != nil {
		return Handlers{}, err
	}

	myRouter, err := newMy(cfg, log, provider, shared)
	if err != nil {
		return Handlers{}, err
	}

	adminRouter, err := newAdmin(cfg, st, sealer, log, provider, shared)
	if err != nil {
		return Handlers{}, err
	}

	return Handlers{Auth: authRouter, My: myRouter, Admin: adminRouter}, nil
}

// engine is a site's router, named in its metrics; site is where browsers
// reach it, which says whether it is served over https.
func engine(cfg config.Config, log *slog.Logger, name, site string) (*gin.Engine, error) {
	r := gin.New()

	// Gin believes every X-Forwarded-For header unless told otherwise, which
	// would let any caller choose the address the log records for it.
	if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return nil, fmt.Errorf("trusted proxies: %w", err)
	}

	r.Use(respond.ProblemsAt(cfg.Issuer))
	r.Use(middleware.Chain(name, log, cors.New(), strings.HasPrefix(site, "https://"))...)

	return r, nil
}

// health says the server is up.
func health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

var notReady = respond.Define(http.StatusServiceUnavailable, "not_ready", respond.Both)

// readyTimeout keeps a database that hangs from hanging the orchestrator's
// probe with it.
const readyTimeout = 2 * time.Second

// ready says the server can answer requests: its database answers.
func ready(provider *oidc.Service) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), readyTimeout)
		defer cancel()

		if err := provider.Ready(ctx); err != nil {
			respond.Fail(c, notReady)
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ready"})
	}
}

func notFound(c *gin.Context) {
	respond.Fail(c, respond.NotFoundAny)
}
