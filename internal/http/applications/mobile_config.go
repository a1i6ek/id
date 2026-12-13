package applications

import (
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/id/internal/http/respond"
	"github.com/a1i6ek/id/internal/model"
)

var (
	notMobile     = respond.Define(http.StatusConflict, "application_not_mobile", respond.Admin)
	noAppRedirect = respond.Define(http.StatusConflict, "application_no_private_use_redirect", respond.Admin)
	buildUnknown  = respond.Define(http.StatusBadRequest, "application_build_unknown", respond.Admin)
)

// MobileConfig is a mobile app's config.json: what its build ships to sign
// in with. Every value is public, as anything an app ships is: no secret of
// the application, a provider, Play Integrity or the mail server.
func (h *Handler) MobileConfig(c *gin.Context) {
	app, ok := h.find(c, model.PermApplicationsRead)
	if !ok {
		return
	}
	if app.Profile != model.ProfileNative {
		respond.Fail(c, notMobile)
		return
	}

	android, ok := app.AndroidBuild(c.Query("android_package"))
	if !ok {
		respond.Fail(c, buildUnknown, "build", c.Query("android_package"))
		return
	}
	ios, ok := app.IOSBuild(c.Query("ios_app_id"))
	if !ok {
		respond.Fail(c, buildUnknown, "build", c.Query("ios_app_id"))
		return
	}

	redirect, ok := app.PrivateUseRedirect()
	if !ok {
		respond.Fail(c, noAppRedirect)
		return
	}

	ctx := c.Request.Context()
	flow, err := h.store.EffectiveLoginFlow(ctx, app)
	if err != nil {
		respond.Failure(c, h.log, err, "loading an application's login flow failed")
		return
	}
	offered, err := h.federation.OfferedSocial(ctx, flow.PublicOptions())
	if err != nil {
		respond.Failure(c, h.log, err, "listing the social providers offered failed")
		return
	}
	providers, err := h.store.SocialProviders(ctx, true)
	if err != nil {
		respond.Failure(c, h.log, err, "loading social providers failed")
		return
	}

	// What the sign-in offers, in its order.
	social := make([]mobileSocial, 0, len(offered))
	for _, button := range offered {
		index := slices.IndexFunc(providers, func(p model.SocialProvider) bool { return p.Slug == button.Slug })
		if index >= 0 {
			social = append(social, newMobileSocial(providers[index]))
		}
	}

	c.Header("Content-Disposition", `attachment; filename="config.json"`)
	c.Header("Cache-Control", "no-store")
	c.JSON(http.StatusOK, newMobileConfig(*app, h.issuer, redirect, android.PackageName, ios, social))
}
