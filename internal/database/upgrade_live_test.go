package database_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"slices"
	"testing"

	"gorm.io/gorm"

	"github.com/a1i6ek/id/internal/database"
	"github.com/a1i6ek/id/internal/database/databasetest"
	"github.com/a1i6ek/id/internal/model"
)

// An installation from before version 7 offers phone sign-in once it is
// upgraded, where its defaults are still the ones it started with; a flow
// or application an administrator set otherwise keeps their choice.
func TestLiveAnUpgradeOffersPhoneWhereTheDefaultsStand(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	if !slices.Contains(defaultSteps(t, db), string(model.StepPhoneCode)) {
		t.Fatal("a new installation's default flow does not offer a phone code")
	}
	for _, version := range []string{"7", "6"} {
		if err := database.MigrateDown(db, log); err != nil {
			t.Fatalf("down to %s: %v", version, err)
		}
	}
	if slices.Contains(defaultSteps(t, db), string(model.StepPhoneCode)) {
		t.Fatal("down to 6 left the phone code in the default flow")
	}

	untouched := application(t, db, "untouched", model.ProfileWeb, []string{"openid", "profile", "email"})
	chosen := application(t, db, "chosen", model.ProfileSPA, []string{"openid", "email"})
	machine := application(t, db, "machine", model.ProfileMachine, []string{"openid", "profile", "email"})

	if err := database.Migrate(db, log); err != nil {
		t.Fatalf("up to 7: %v", err)
	}

	if steps := defaultSteps(t, db); !slices.Equal(steps, []string{"identifier", "email_code", "phone_code", "password", "social"}) {
		t.Errorf("after the upgrade the default flow is %v, want a phone code beside the emailed one", steps)
	}
	tests := []struct {
		name string
		id   string
		want []string
	}{
		{"an application on the starting scopes may ask for the number", untouched, []string{"openid", "profile", "email", "phone"}},
		{"an application whose scopes were chosen keeps them", chosen, []string{"openid", "email"}},
		{"a machine signs nobody in and gets no phone scope", machine, []string{"openid", "profile", "email"}},
	}
	for _, tt := range tests {
		var app model.Application
		if err := db.First(&app, "id = ?", tt.id).Error; err != nil {
			t.Fatal(err)
		}
		if !slices.Equal(app.Scopes, tt.want) {
			t.Errorf("%s: scopes are %v, want %v", tt.name, app.Scopes, tt.want)
		}
	}
}

func defaultSteps(t *testing.T, db *gorm.DB) []string {
	t.Helper()
	var flow model.LoginFlow
	if err := db.First(&flow, "slug = ?", "default").Error; err != nil {
		t.Fatal(err)
	}
	steps := make([]string, len(flow.Steps))
	for i, step := range flow.Steps {
		steps[i] = string(step)
	}
	return steps
}

func application(t *testing.T, db *gorm.DB, name string, profile model.Profile, scopes []string) string {
	t.Helper()
	clientID, err := model.NewClientID()
	if err != nil {
		t.Fatal(err)
	}
	app := model.NewApplication(profile)
	app.Name, app.ClientID = name, clientID
	if err := db.Create(&app).Error; err != nil {
		t.Fatal(err)
	}
	// Written as stored, past Normalize, as an older version left it.
	if err := db.Model(&app).UpdateColumn("scopes", gorm.Expr("?::jsonb", toJSON(t, scopes))).Error; err != nil {
		t.Fatal(err)
	}
	return app.ID.String()
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	out, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// An upgrade takes away Expo Go's addresses an application registered while
// version 7 allowed them, and keeps the rest in their order: left in place,
// an exp:// address would still be sent codes.
func TestLiveAnUpgradeRemovesExpoGoRedirects(t *testing.T) {
	t.Parallel()

	db, _ := databasetest.Open(t)
	log := slog.New(slog.NewTextHandler(io.Discard, nil))

	if err := database.MigrateDown(db, log); err != nil {
		t.Fatalf("down to 7: %v", err)
	}
	id := application(t, db, "mobile", model.ProfileNative, []string{"openid"})
	if err := db.Exec(`UPDATE applications SET allow_development_redirects = true,
		redirect_uris = ?::jsonb, post_logout_redirect_uris = ?::jsonb WHERE id = ?`,
		`["com.example.shop:/callback","exp://192.168.1.20:8081/--/callback","com.example.shop.dev:/callback","exps://u.expo.dev/x"]`,
		`["exp://192.168.1.20:8081/--/"]`, id).Error; err != nil {
		t.Fatal(err)
	}

	if err := database.Migrate(db, log); err != nil {
		t.Fatalf("up to 8: %v", err)
	}

	var app model.Application
	if err := db.First(&app, "id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	if want := []string{"com.example.shop:/callback", "com.example.shop.dev:/callback"}; !slices.Equal(app.RedirectURIs, want) {
		t.Errorf("redirect URIs are %v, want %v", app.RedirectURIs, want)
	}
	if len(app.PostLogoutRedirectURIs) != 0 {
		t.Errorf("post-logout redirect URIs are %v, want none", app.PostLogoutRedirectURIs)
	}
}
