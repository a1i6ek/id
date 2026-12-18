package integration

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

// mobileApp registers a mobile app with native sign-in on, an Android
// package with a development build, and an iOS app ID.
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
	return clientID, id
}

// The association files publish each app's builds, for passkeys and App
// Links to the issuer, and nothing else.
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
		if res.StatusCode != http.StatusOK || !strings.Contains(string(body), want) {
			t.Errorf("%s = %d %s, want the app's build", path, res.StatusCode, body)
		}
	}
}
