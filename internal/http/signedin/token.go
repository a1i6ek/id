package signedin

import (
	"errors"
	"log/slog"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/id/internal/brand"
	"github.com/a1i6ek/id/internal/http/respond"
	"github.com/a1i6ek/id/internal/http/session"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/oauth"
)

var (
	myTokenRefused = respond.Define(http.StatusUnauthorized, "my_token_refused", respond.Public)
	myScopeMissing = respond.Define(http.StatusForbidden, "my_scope_missing", respond.Public)
)

// RequireToken guards the My API (ADR 0030): a Bearer access token for it,
// with my.read, or my.write to change anything. No cookie is read: the
// account app's server holds the person's tokens and sends them, and its
// tokens hold to the session that signed in (oauth.Service.MyCaller).
func RequireToken(provider *oauth.Service, log *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := session.Bearer(c)
		if token == "" {
			refuse(c)
			return
		}

		caller, err := provider.MyCaller(c.Request.Context(), token)
		if errors.Is(err, oauth.ErrTokenRefused) {
			refuse(c)
			return
		}
		if err != nil {
			respond.Failure(c, log, err, "checking a My API token failed")
			c.Abort()
			return
		}

		needed := []string{model.ScopeMyWrite}
		if c.Request.Method == http.MethodGet {
			needed = append(needed, model.ScopeMyRead)
		}
		if !slices.ContainsFunc(caller.Scopes, func(scope string) bool { return slices.Contains(needed, scope) }) {
			c.Header("WWW-Authenticate", `Bearer realm="`+brand.Realm+`", error="insufficient_scope", scope="`+needed[len(needed)-1]+`"`)
			respond.Abort(c, myScopeMissing, "scope", needed[len(needed)-1])
			return
		}

		Set(c, caller.Session)
		c.Next()
	}
}

func refuse(c *gin.Context) {
	c.Header("WWW-Authenticate", `Bearer realm="`+brand.Realm+`", error="invalid_token"`)
	respond.Abort(c, myTokenRefused)
}
