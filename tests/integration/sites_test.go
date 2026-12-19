package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/a1i6ek/id/internal/app/apptest"
	"github.com/a1i6ek/id/internal/brand"
	"github.com/a1i6ek/id/internal/http/session"
	"github.com/a1i6ek/id/internal/model"
)

// myPrefixes are the account's own routes, on the My API: the account app
// calls them with the person's token. Every other path a browser helper is
// given is the sign-in pages', on the auth API, with the session cookie.
var myPrefixes = []string{"/me", "/password", "/email", "/sessions", "/connected-applications", "/two-step"}

func isMyPath(path string) bool {
	for _, prefix := range myPrefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") || strings.HasPrefix(path, prefix+"?") {
			return true
		}
	}
	return false
}

// myGrant is the account app's token for the session a browser held when it
// was issued.
type myGrant struct {
	session string
	access  string
}

// send calls an endpoint as the page would: the sign-in pages' with the
// browser's cookies, the account's as the account app does, with the token
// it got for the browser's session (myToken). A browser with no session, or
// one the account app could not sign in with, is answered as the My API
// answers no token.
func (b *browser) send(method, path string, body any, header http.Header) (int, http.Header, []byte) {
	b.t.Helper()
	return b.sendTo(isMyPath(path), method, path, body, header)
}

// signInPage calls the sign-in pages' API whatever the path, with the
// browser's cookies: its GET /me is who the sign-in pages greet.
func (b *browser) signInPage(method, path string, body any, out any) int {
	b.t.Helper()

	status, _, raw := b.sendTo(false, method, path, body, nil)
	if out != nil {
		_ = json.Unmarshal(raw, out)
	}
	return status
}

func (b *browser) sendTo(my bool, method, path string, body any, header http.Header) (int, http.Header, []byte) {
	b.t.Helper()

	encoded, _ := json.Marshal(body)
	target := b.s.root + "/api/v1/auth" + path
	client := b.http

	var token string
	if my {
		target = b.s.my + "/api/v1/my" + path
		token = b.myToken()
		client = http.DefaultClient
	}

	req, err := http.NewRequest(method, target, bytes.NewReader(encoded))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	for key, values := range header {
		req.Header[key] = values
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	res, err := client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer res.Body.Close()

	raw, _ := io.ReadAll(res.Body)
	return res.StatusCode, res.Header, raw
}

// myToken signs the account app in for the browser's session, as the app
// does: authorization code with PKCE and its secret, for the My API. It is
// kept for that session; "" when the browser has none, or the session
// cannot pass without a page (agreements, a second factor).
func (b *browser) myToken() string {
	b.t.Helper()

	current := b.cookieOf(session.UserCookie, "/")
	if current == "" {
		return ""
	}
	if b.my != nil && b.my.session == current {
		return b.my.access
	}

	verifier, challenge := pkce(b.t)
	redirect := apptest.MyURL + model.MyCallbackPath
	query := url.Values{
		"response_type":         {"code"},
		"client_id":             {model.MyClientID},
		"redirect_uri":          {redirect},
		"scope":                 {"openid profile " + model.ScopeMyRead + " " + model.ScopeMyWrite},
		"resource":              {brand.MyAPIIdentifier},
		"state":                 {"my-state"},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
	}

	res, err := b.http.Get(b.s.root + "/oauth2/authorize?" + query.Encode())
	if err != nil {
		b.t.Fatal(err)
	}
	res.Body.Close()

	back, err := url.Parse(res.Header.Get("Location"))
	if res.StatusCode != http.StatusFound || err != nil || !strings.HasPrefix(back.String(), redirect+"?") || back.Query().Get("code") == "" {
		return ""
	}

	form := url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {back.Query().Get("code")},
		"redirect_uri":  {redirect},
		"code_verifier": {verifier},
	}
	req, err := http.NewRequest(http.MethodPost, b.s.root+"/oauth2/token", strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.SetBasicAuth(model.MyClientID, apptest.MyClientSecret)

	answer, err := http.DefaultClient.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	defer answer.Body.Close()

	var tokens struct {
		AccessToken string `json:"access_token"`
	}
	if answer.StatusCode != http.StatusOK || json.NewDecoder(answer.Body).Decode(&tokens) != nil {
		b.t.Fatalf("the account app's token request = %d", answer.StatusCode)
	}

	b.my = &myGrant{session: current, access: tokens.AccessToken}
	return tokens.AccessToken
}

// TestLiveEachAPIAnswersOnItsOwnListenerOnly holds the split of ADR 0030
// end to end: a path is served on its own listener, and the others answer
// it 404, whatever cookie or token comes with it.
func TestLiveEachAPIAnswersOnItsOwnListenerOnly(t *testing.T) {
	t.Parallel()
	s := newLiveServer(t)

	for _, tt := range []struct {
		name, root, path string
		want             int
	}{
		{"discovery on auth", s.root, "/.well-known/openid-configuration", http.StatusOK},
		{"discovery on my", s.my, "/.well-known/openid-configuration", http.StatusNotFound},
		{"discovery on admin", s.admin, "/.well-known/openid-configuration", http.StatusNotFound},
		{"the sign-in options on auth", s.root, "/api/v1/auth/login-options", http.StatusOK},
		{"the sign-in options on my", s.my, "/api/v1/auth/login-options", http.StatusNotFound},
		{"the sign-in options on admin", s.admin, "/api/v1/auth/login-options", http.StatusNotFound},
		{"the account on my", s.my, "/api/v1/my/me", http.StatusUnauthorized},
		{"the account on auth", s.root, "/api/v1/my/me", http.StatusNotFound},
		{"the account on admin", s.admin, "/api/v1/my/me", http.StatusNotFound},
		{"the admin API on admin", s.admin, "/api/v1/admin/setup", http.StatusOK},
		{"the admin API on auth", s.root, "/api/v1/admin/setup", http.StatusNotFound},
		{"the admin API on my", s.my, "/api/v1/admin/setup", http.StatusNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			res, err := http.Get(tt.root + tt.path)
			if err != nil {
				t.Fatal(err)
			}
			res.Body.Close()
			if res.StatusCode != tt.want {
				t.Errorf("GET %s = %d, want %d", tt.path, res.StatusCode, tt.want)
			}
		})
	}
}

// The account app's token is the person in their browser: it may set up a
// second factor, as the browser could, and it ends with the session that
// signed in. Another application's My API token is the person only through
// that application, never the browser.
func TestLiveTheAccountAppsTokenHoldsToItsSession(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	f.withSteps("identifier", "password", "social", "totp")

	b := f.s.browser()
	if status := b.account(http.MethodPost, "/login", map[string]string{"email": adaEmail, "password": adaPassword}, nil); status != http.StatusOK {
		t.Fatalf("sign-in = %d", status)
	}
	token := b.myToken()
	if token == "" {
		t.Fatal("the account app could not sign in for a signed-in browser")
	}
	my := f.s.my + "/api/v1/my"

	if status, body := f.bearer(http.MethodPost, my+"/two-step/authenticator", token, map[string]any{"current_password": adaPassword}); status != http.StatusOK {
		t.Errorf("starting an authenticator from the account app = %d %v, want 200", status, body)
	}

	// An application allowed my.write signs the same person in for itself.
	apiID, scopes := f.systemAPI(model.SystemMyAPI)
	f.allow(f.appID, apiID, scopes, model.ScopeMyRead, model.ScopeMyWrite)
	verifier, challenge := pkce(t)
	back := f.signInWith(f.s.browser(), challenge, url.Values{"resource": {brand.MyAPIIdentifier}, "scope": {"openid " + model.ScopeMyWrite}})
	other := f.exchange(back.Query().Get("code"), verifier).str("access_token")
	if status, body := f.bearer(http.MethodPost, my+"/two-step/authenticator", other, map[string]any{"current_password": adaPassword}); status != http.StatusForbidden || body["code"] != "browser_session_required" {
		t.Errorf("starting an authenticator from another application = %d %v, want 403 browser_session_required", status, body)
	}

	// Signing out of the sign-in pages ends the account app's token with
	// the session, before it would have expired.
	if status := b.account(http.MethodPost, "/logout", map[string]string{}, nil); status != http.StatusOK {
		t.Fatalf("signing out = %d", status)
	}
	if status, body := f.bearer(http.MethodGet, my+"/me", token, nil); status != http.StatusUnauthorized || body["code"] != "my_token_refused" {
		t.Errorf("the account app's token after signing out = %d %v, want 401 my_token_refused", status, body)
	}

	// The My API reads no cookie, even the session's own.
	signedIn := f.s.browser()
	signedIn.account(http.MethodPost, "/login", map[string]string{"email": adaEmail, "password": adaPassword}, nil)
	res, err := signedIn.http.Get(f.s.my + "/api/v1/my/me")
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != http.StatusUnauthorized {
		t.Errorf("GET /me with only the session cookie = %d, want 401", res.StatusCode)
	}
}

// One field takes an address or a number, and the server decides which:
// an address gets an emailed code, anything else has to be an
// international number.
func TestLiveOneFieldStartsTheSignInItHolds(t *testing.T) {
	t.Parallel()

	s := newLiveServer(t)
	s.superAdmin()

	var started struct {
		Kind string `json:"kind"`
		Code struct {
			Handle string `json:"handle"`
			Email  string `json:"email"`
		} `json:"code"`
	}
	b := s.browser()
	if status := b.account(http.MethodPost, "/login/start", map[string]string{"identifier": "  Grace@Example.com "}, &started); status != http.StatusOK {
		t.Fatalf("starting with an address = %d", status)
	}
	if started.Kind != "email" || started.Code.Handle == "" || started.Code.Email == "grace@example.com" {
		t.Errorf("started = %+v, want an emailed code to a masked address", started)
	}
	s.mail.wait(t, "grace@example.com")

	for _, typed := range []string{"Grace <grace@example.com>", "grace", "0555123456", "a@b@c", strings.Repeat("9", 300)} {
		var refused problemAnswer
		if status := b.account(http.MethodPost, "/login/start", map[string]string{"identifier": typed}, &refused); status != http.StatusBadRequest || refused.Code != "identifier_invalid" && refused.Code != "validation.max" {
			t.Errorf("starting with %q = %d %q, want 400 identifier_invalid", typed, status, refused.Code)
		}
	}

	// A number, with no channel set up to send its code by.
	var refused problemAnswer
	if status := b.account(http.MethodPost, "/login/start", map[string]string{"identifier": "+996 555 123 456"}, &refused); status != http.StatusConflict || refused.Code != "phone_channel_unavailable" {
		t.Errorf("starting with a number and no channel = %d %q, want 409 phone_channel_unavailable", status, refused.Code)
	}
}
