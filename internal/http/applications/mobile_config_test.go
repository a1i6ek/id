package applications

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/a1i6ek/id/internal/model"
)

// The format FORMAT.md fixes, with the Telegram provider of its example:
// exactly these keys and values, so the app reads it unchanged. A provider's
// own app redirects are the app's to keep: the server sends none.
func TestAMobileConfigIsExactlyTheFormatTheAppReads(t *testing.T) {
	t.Parallel()

	telegram := model.SocialProvider{
		Slug: "telegram", Kind: model.SocialTelegram, Name: "Telegram",
		ClientID: "7491884325", ClientSecret: []byte("provider-secret"),
	}
	app := model.Application{
		ClientID: "client", Name: "Shop", ClientSecretHash: "application-secret", SecretHint: "app-hint",
		Scopes:                       []string{"openid", "profile", "email", "phone", "offline_access"},
		NativeSignIn:                 true,
		PlayIntegrityVerificationKey: "play-key",
	}

	config := newMobileConfig(app, "https://id.example.com", "com.example.shop:/oauth2redirect",
		"com.example.shop", "ABCDE12345.com.example.shop",
		[]mobileSocial{newMobileSocial(telegram)})
	got, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}

	want := `{"format":"id-mobile-config","version":1,"issuer":"https://id.example.com",` +
		`"application":{"client_id":"client","name":"Shop","redirect_uri":"com.example.shop:/oauth2redirect",` +
		`"scopes":["openid","profile","email","phone","offline_access"],"native_sign_in":true},` +
		`"android":{"package":"com.example.shop","play_cloud_project_number":""},` +
		`"ios":{"bundle_id":"com.example.shop","team_id":"ABCDE12345"},` +
		`"social":[{"slug":"telegram","kind":"telegram","name":"Telegram","app_client_id":"7491884325"}]}`
	if string(got) != want {
		t.Errorf("config.json =\n%s\nwant\n%s", got, want)
	}

	for _, secret := range []string{"provider-secret", "application-secret", "app-hint", "play-key"} {
		if strings.Contains(string(got), secret) {
			t.Errorf("config.json holds %q", secret)
		}
	}
}
