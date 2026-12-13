package integration

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
)

const (
	telegramBot    = "7491884325"
	telegramSecret = "telegram-provider-secret"
)

// mobileConfig asks for an application's config.json, and answers with its
// body, decoded as it is, and its headers.
func (c *client) mobileConfig(id string, query url.Values) (int, map[string]any, http.Header) {
	c.s.t.Helper()

	path := c.s.url + "/applications/" + id + "/mobile-config"
	if len(query) > 0 {
		path += "?" + query.Encode()
	}
	res, err := c.http.Get(path)
	if err != nil {
		c.s.t.Fatal(err)
	}
	defer res.Body.Close()

	raw, err := io.ReadAll(res.Body)
	if err != nil {
		c.s.t.Fatal(err)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		c.s.t.Fatalf("mobile-config = %d %s", res.StatusCode, raw)
	}
	body["_raw"] = string(raw)
	return res.StatusCode, body, res.Header
}

func keysOf(object any) []string {
	keys := []string{}
	for key := range object.(map[string]any) {
		if key != "_raw" {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

// mobileApp registers the app of the format's example, with an Android
// package, a development build and an iOS app ID, and Telegram offered in it
// with an App Link for the first package, in a flow offering social sign-in.
func mobileApp(t *testing.T, f *oauthFixture) (clientID, id string) {
	t.Helper()

	clientID, _, id = f.register(map[string]any{
		"name": "Shop", "profile": "native",
		"grant_types":    []string{"authorization_code", "refresh_token"},
		"redirect_uris":  []string{"https://shop.example.com/app", nativeRedirect},
		"scopes":         []string{"openid", "profile", "email", "offline_access"},
		"native_sign_in": true,
		"ios_app_ids":    []string{"ABCDE12345.com.example.shop"},
		"android_apps": []map[string]any{
			{"package_name": "com.example.shop", "sha256_cert_fingerprints": []string{strings.Repeat("AB:", 31) + "AB"}},
			{"package_name": "com.example.shop.dev", "sha256_cert_fingerprints": []string{strings.Repeat("CD:", 31) + "CD"}},
		},
	})

	newProvider(t, f, map[string]any{
		"kind": "telegram", "slug": "telegram", "name": "Telegram",
		"client_id": telegramBot, "client_secret": telegramSecret, "is_enabled": true,
	})
	f.super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+defaultFlow(t, f.super),
		map[string]any{"steps": []string{"identifier", "password", "social"}}, nil)

	return clientID, id
}

func TestLiveAMobileAppsConfigIsTheFormatItsAppReads(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	clientID, id := mobileApp(t, f)

	status, config, header := f.super.mobileConfig(id, nil)
	if status != http.StatusOK {
		t.Fatalf("mobile-config = %d %v", status, config)
	}
	if got := header.Get("Content-Disposition"); got != `attachment; filename="config.json"` {
		t.Errorf("Content-Disposition = %q", got)
	}
	if got := header.Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}

	shape := map[string][]string{
		"":            {"android", "application", "format", "ios", "issuer", "social", "version"},
		"application": {"client_id", "name", "native_sign_in", "redirect_uri", "scopes"},
		"android":     {"package", "play_cloud_project_number"},
		"ios":         {"bundle_id", "team_id"},
	}
	for part, want := range shape {
		object := any(config)
		if part != "" {
			object = config[part]
		}
		if got := keysOf(object); !slices.Equal(got, want) {
			t.Errorf("%q has keys %v, want exactly %v", part, got, want)
		}
	}

	social := config["social"].([]any)
	if len(social) != 1 {
		t.Fatalf("social = %v, want Telegram alone", social)
	}
	if got, want := keysOf(social[0]), []string{"app_client_id", "kind", "name", "slug"}; !slices.Equal(got, want) {
		t.Errorf("a social entry has keys %v, want exactly %v", got, want)
	}

	app := config["application"].(map[string]any)
	checks := []struct{ name, got, want any }{
		{"format", config["format"], "id-mobile-config"},
		{"version", config["version"], float64(1)},
		{"issuer", config["issuer"], f.s.cfg.Issuer},
		{"client_id", app["client_id"], clientID},
		{"name", app["name"], "Shop"},
		{"redirect_uri", app["redirect_uri"], nativeRedirect},
		{"native_sign_in", app["native_sign_in"], true},
		{"package", config["android"].(map[string]any)["package"], "com.example.shop"},
		{"play_cloud_project_number", config["android"].(map[string]any)["play_cloud_project_number"], ""},
		{"bundle_id", config["ios"].(map[string]any)["bundle_id"], "com.example.shop"},
		{"team_id", config["ios"].(map[string]any)["team_id"], "ABCDE12345"},
		{"telegram", social[0], map[string]any{
			"slug": "telegram", "kind": "telegram", "name": "Telegram", "app_client_id": telegramBot,
		}},
	}
	for _, check := range checks {
		if g, w := mustJSON(t, check.got), mustJSON(t, check.want); g != w {
			t.Errorf("%s = %s, want %s", check.name, g, w)
		}
	}
	if got := mustJSON(t, app["scopes"]); got != `["openid","profile","email","offline_access"]` {
		t.Errorf("scopes = %s", got)
	}

	// The other build takes its own package.
	_, dev, _ := f.super.mobileConfig(id, url.Values{"android_package": {"com.example.shop.dev"}})
	if got := dev["android"].(map[string]any)["package"]; got != "com.example.shop.dev" {
		t.Errorf("the development build's package = %v", got)
	}
}

func TestLiveAMobileAppsConfigHoldsNoSecret(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	_, id := mobileApp(t, f)

	_, config, _ := f.super.mobileConfig(id, nil)
	raw := config["_raw"].(string)
	for _, secret := range []string{telegramSecret, f.clientSecret, "secret"} {
		if secret != "" && strings.Contains(raw, secret) {
			t.Errorf("config.json holds %q:\n%s", secret, raw)
		}
	}
}

func TestLiveAMobileAppsConfigIsRefusedWhereItCannotBeRight(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	_, id := mobileApp(t, f)
	_, _, noScheme := f.register(map[string]any{
		"name": "Shop links", "profile": "native", "grant_types": []string{"authorization_code"},
		"redirect_uris": []string{"https://shop.example.com/app"}, "scopes": []string{"openid"},
	})

	tests := []struct {
		name   string
		id     string
		query  url.Values
		status int
		code   string
	}{
		{name: "a package it does not list", id: id, query: url.Values{"android_package": {"com.evil.app"}}, status: http.StatusBadRequest, code: "application_build_unknown"},
		{name: "an app ID it does not list", id: id, query: url.Values{"ios_app_id": {"ZZZZZ99999.com.example.shop"}}, status: http.StatusBadRequest, code: "application_build_unknown"},
		{name: "a web application", id: f.appID, status: http.StatusConflict, code: "application_not_mobile"},
		{name: "no private-use redirect", id: noScheme, status: http.StatusConflict, code: "application_no_private_use_redirect"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, body, _ := f.super.mobileConfig(tt.id, tt.query)
			if status != tt.status || body["code"] != tt.code {
				t.Errorf("mobile-config = %d %v, want %d %s", status, body["code"], tt.status, tt.code)
			}
		})
	}

	// An administrator who may not read applications gets nothing of it.
	const email, password = "auditor@example.com", "auditor-password-1"
	var created struct {
		Role idOnly `json:"role"`
	}
	f.super.must(http.StatusCreated, http.MethodPost, "/admin-roles", map[string]any{
		"name": "log_reader", "permissions": []string{"activity.read"},
	}, &created)
	f.super.must(http.StatusCreated, http.MethodPost, "/admins", map[string]any{
		"email": email, "first_name": "Log", "status": "active",
		"password": password, "confirm_password": password,
		"assignments": []map[string]any{{"role_id": created.Role.ID}},
	}, nil)
	reader := f.s.client()
	if status := reader.login(email, password); status != http.StatusOK {
		t.Fatalf("login = %d", status)
	}
	if status, body, _ := reader.mobileConfig(id, nil); status != http.StatusForbidden || body["format"] != nil {
		t.Errorf("without applications.read = %d %v, want 403", status, body)
	}
}

// config.json lists what the native start offers the same app, in the same
// order.
func TestLiveAMobileAppsConfigListsWhatItsSignInOffers(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	clientID, id := mobileApp(t, f)
	newProvider(t, f, map[string]any{
		"kind": "google", "slug": "google", "name": "Google", "client_id": "web.apps.googleusercontent.com",
		"client_secret": "google-secret", "is_enabled": true,
	})
	newProvider(t, f, map[string]any{
		"kind": "yandex", "slug": "yandex", "name": "Yandex", "client_id": "yandex", "client_secret": "yandex-secret", "is_enabled": false,
	})

	offered := func() []string {
		_, challenge := pkce(t)
		var started struct {
			Providers []struct {
				Slug string `json:"slug"`
			} `json:"providers"`
		}
		if status := f.s.native("/start", map[string]any{
			"client_id": clientID, "redirect_uri": nativeRedirect, "scope": "openid",
			"code_challenge": challenge, "code_challenge_method": "S256",
		}, &started); status != http.StatusCreated {
			t.Fatalf("start = %d", status)
		}
		slugs := []string{}
		for _, provider := range started.Providers {
			slugs = append(slugs, provider.Slug)
		}
		return slugs
	}
	exported := func() []string {
		_, config, _ := f.super.mobileConfig(id, nil)
		slugs := []string{}
		for _, provider := range config["social"].([]any) {
			slugs = append(slugs, provider.(map[string]any)["slug"].(string))
		}
		return slugs
	}

	// Yandex, off for everyone, is offered nowhere.
	if start, config := offered(), exported(); !slices.Equal(start, config) || len(config) != 2 {
		t.Errorf("start offers %v, config.json lists %v; want the same two enabled", start, config)
	}

	f.super.must(http.StatusOK, http.MethodPatch, "/login-flows/"+defaultFlow(t, f.super),
		map[string]any{"steps": []string{"identifier", "password"}}, nil)
	if start, config := offered(), exported(); len(start) != 0 || len(config) != 0 {
		t.Errorf("without the social step: start offers %v, config.json lists %v; want neither", start, config)
	}
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(encoded)
}

// newProvider registers a social provider and gives its id.
func newProvider(t *testing.T, f *oauthFixture, body map[string]any) string {
	t.Helper()
	var created struct {
		Provider struct {
			ID string `json:"id"`
		} `json:"provider"`
	}
	f.super.must(http.StatusCreated, http.MethodPost, "/social-providers", body, &created)
	return created.Provider.ID
}

// The sign-in origin's association files publish the applications' own
// builds, for their passkeys, and nothing of a provider's.
func TestLiveTheAssociationFilesPublishOnlyTheAppsBuilds(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	mobileApp(t, f)

	for path, want := range map[string]string{
		"/.well-known/apple-app-site-association": "ABCDE12345.com.example.shop",
		"/.well-known/assetlinks.json":            "com.example.shop",
	} {
		res, err := http.Get(f.s.root + path)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		if res.StatusCode != http.StatusOK || !strings.Contains(string(body), want) || strings.Contains(string(body), "tg.dev") {
			t.Errorf("%s = %d %s, want the app's build alone", path, res.StatusCode, body)
		}
	}
}
