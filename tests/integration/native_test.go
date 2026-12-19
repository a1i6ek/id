package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"testing"
)

const nativeRedirect = "com.example.shop:/callback"

// nativeStep is where a native sign-in stands after a call.
type nativeStep struct {
	Status           string `json:"status"`
	Code             string `json:"code"`
	State            string `json:"state"`
	Issuer           string `json:"iss"`
	SecondFactor     string `json:"second_factor"`
	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
	Consent          *struct {
		Scopes []struct {
			Name string `json:"name"`
		} `json:"scopes"`
	} `json:"consent"`
}

// nativeApp registers a mobile app allowed to sign people in from its own
// screens, and returns its client id and id.
func (f *oauthFixture) nativeApp(nativeSignIn bool) (clientID, id string) {
	clientID, _, id = f.register(map[string]any{
		"name": "Shop for iOS", "profile": "native",
		"grant_types":    []string{"authorization_code", "refresh_token"},
		"redirect_uris":  []string{nativeRedirect},
		"scopes":         []string{"openid", "profile", "email", "offline_access"},
		"native_sign_in": nativeSignIn,
	})
	return clientID, id
}

// native calls the native sign-in API as an app does: no cookie, no Origin.
func (s *liveServer) native(path string, body any, out any) int {
	s.t.Helper()

	encoded, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, s.root+"/api/v1/native"+path, bytes.NewReader(encoded))
	if err != nil {
		s.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		s.t.Fatal(err)
	}
	defer res.Body.Close()

	if out != nil {
		_ = json.NewDecoder(res.Body).Decode(out)
	}
	return res.StatusCode
}

type nativeStart struct {
	Request string `json:"request"`
	Login   struct {
		Steps []string `json:"steps"`
	} `json:"login"`
	AppNonce string `json:"app_nonce"`

	Error            string `json:"error"`
	ErrorDescription string `json:"error_description"`
}

// startNative starts a native sign-in for the app and returns its handle.
func (f *oauthFixture) startNative(clientID, challenge string) nativeStart {
	f.s.t.Helper()

	var started nativeStart
	if status := f.s.native("/start", map[string]any{
		"client_id": clientID, "redirect_uri": nativeRedirect, "scope": "openid profile email offline_access",
		"state": "app-state", "code_challenge": challenge, "code_challenge_method": "S256",
	}, &started); status != http.StatusCreated || started.Request == "" {
		f.s.t.Fatalf("starting a native sign-in = %d %+v", status, started)
	}
	return started
}

type problem struct {
	Code string `json:"code"`
}

// A mobile app signs people in from its own screens, as its flow allows, and
// is handed a code it can spend only with its PKCE verifier, once.
func TestLiveANativeAppSignsInFromItsOwnScreens(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	clientID, _ := f.nativeApp(true)
	verifier, challenge := pkce(t)

	started := f.startNative(clientID, challenge)
	if !slices.Contains(started.Login.Steps, "password") {
		t.Errorf("the app was told the steps %v, want the default flow's password", started.Login.Steps)
	}
	if started.AppNonce == "" {
		t.Error("no nonce was given for a provider's SDK")
	}

	var wrong problem
	if status := f.s.native("/password", map[string]any{
		"request": started.Request, "email": adaEmail, "password": "not-ada-password",
	}, &wrong); status != http.StatusUnauthorized || wrong.Code != "invalid_credentials" {
		t.Errorf("a wrong password = %d %+v, want invalid_credentials", status, wrong)
	}

	var step nativeStep
	if status := f.s.native("/password", map[string]any{
		"request": started.Request, "email": adaEmail, "password": adaPassword,
	}, &step); status != http.StatusOK || step.Status != "authorized" || step.Code == "" {
		t.Fatalf("signing in = %d %+v, want a code", status, step)
	}
	if step.State != "app-state" || step.Issuer == "" {
		t.Errorf("the code came with state %q and iss %q", step.State, step.Issuer)
	}

	exchange := func(verifier string) tokenResult {
		return f.token("/oauth2/token", clientID, "", url.Values{
			"grant_type": {"authorization_code"}, "code": {step.Code},
			"redirect_uri": {nativeRedirect}, "code_verifier": {verifier},
		})
	}

	stolen, _ := pkce(t)
	if got := exchange(stolen); got.status != http.StatusBadRequest {
		t.Errorf("the code with another verifier = %d %v, want it refused", got.status, got.body)
	}

	// A code tried with the wrong verifier is spent, as any other: sign in
	// again for one that works.
	started = f.startNative(clientID, challenge)
	if status := f.s.native("/password", map[string]any{
		"request": started.Request, "email": adaEmail, "password": adaPassword,
	}, &step); status != http.StatusOK || step.Status != "authorized" {
		t.Fatalf("signing in again = %d %+v", status, step)
	}

	tokens := exchange(verifier)
	if tokens.status != http.StatusOK || tokens.str("access_token") == "" || tokens.str("refresh_token") == "" || tokens.str("id_token") == "" {
		t.Fatalf("exchanging the code = %d %v", tokens.status, tokens.body)
	}
	if again := exchange(verifier); again.status != http.StatusBadRequest {
		t.Errorf("the same code twice = %d, want it refused", again.status)
	}

	// The request is finished: its handle signs nobody in again.
	var done problem
	if status := f.s.native("/password", map[string]any{
		"request": started.Request, "email": adaEmail, "password": adaPassword,
	}, &done); status != http.StatusGone || done.Code != "request_expired" {
		t.Errorf("a finished request = %d %+v, want request_expired", status, done)
	}
}

// Only an application the panel allows signs in from its own screens, and
// only a sign-in it started that way is answered here: a handle from a
// browser's address cannot be finished without the browser.
func TestLiveNativeSignInIsThePanelsChoice(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	allowed, allowedID := f.nativeApp(true)
	notAllowed, _ := f.nativeApp(false)
	_, challenge := pkce(t)

	start := func(clientID string, change func(map[string]any)) (int, nativeStart) {
		body := map[string]any{
			"client_id": clientID, "redirect_uri": nativeRedirect, "scope": "openid",
			"code_challenge": challenge, "code_challenge_method": "S256",
		}
		if change != nil {
			change(body)
		}
		var started nativeStart
		status := f.s.native("/start", body, &started)
		return status, started
	}

	refusals := []struct {
		name     string
		clientID string
		change   func(map[string]any)
		want     string
	}{
		{name: "an app the panel has not allowed", clientID: notAllowed, want: "unauthorized_client"},
		{name: "a web app", clientID: f.clientID, change: func(b map[string]any) { b["redirect_uri"] = shopRedirect }, want: "unauthorized_client"},
		{name: "no such app", clientID: "nobody", want: "invalid_client"},
		{name: "no PKCE", clientID: allowed, change: func(b map[string]any) { delete(b, "code_challenge") }, want: "invalid_request"},
		{name: "a redirect URI not registered", clientID: allowed, change: func(b map[string]any) { b["redirect_uri"] = "com.evil.app:/callback" }, want: "invalid_request"},
	}
	for _, tt := range refusals {
		t.Run(tt.name, func(t *testing.T) {
			status, got := start(tt.clientID, tt.change)
			if status == http.StatusCreated || got.Error != tt.want {
				t.Errorf("start = %d %+v, want %s", status, got, tt.want)
			}
		})
	}

	// A request the browser started for the same app.
	b := f.s.browser()
	at := b.visit(f.s.root + "/oauth2/authorize?" + url.Values{
		"response_type": {"code"}, "client_id": {allowed}, "redirect_uri": {nativeRedirect},
		"scope": {"openid"}, "code_challenge": {challenge}, "code_challenge_method": {"S256"},
	}.Encode())
	fromBrowser := page(t, at, "/login")

	var refused problem
	if status := f.s.native("/password", map[string]any{
		"request": fromBrowser, "email": adaEmail, "password": adaPassword,
	}, &refused); status != http.StatusForbidden || refused.Code != "native_sign_in_off" {
		t.Errorf("a browser's request = %d %+v, want native_sign_in_off", status, refused)
	}

	// Turning it off stops the sign-ins already started.
	_, started := start(allowed, nil)
	f.super.must(http.StatusOK, http.MethodPatch, "/applications/"+allowedID, map[string]any{"native_sign_in": false}, nil)
	if status := f.s.native("/password", map[string]any{
		"request": started.Request, "email": adaEmail, "password": adaPassword,
	}, &refused); status != http.StatusForbidden || refused.Code != "native_sign_in_off" {
		t.Errorf("after turning it off = %d %+v, want native_sign_in_off", status, refused)
	}

	// A web app cannot be given it at all.
	if status := f.super.do(http.MethodPatch, "/applications/"+f.appID, map[string]any{"native_sign_in": true}, nil); status != http.StatusBadRequest {
		t.Errorf("native sign-in for a web app = %d, want it refused", status)
	}
}

// The flow's Consent step is shown by the app's own screen and answered
// there, once; nobody can answer it for a sign-in nobody has finished.
func TestLiveNativeSignInAsksForConsent(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	f.withSteps("identifier", "password", "consent")
	clientID, _ := f.nativeApp(true)
	verifier, challenge := pkce(t)

	signIn := func() (nativeStart, nativeStep) {
		started := f.startNative(clientID, challenge)
		var step nativeStep
		if status := f.s.native("/password", map[string]any{
			"request": started.Request, "email": adaEmail, "password": adaPassword,
		}, &step); status != http.StatusOK {
			t.Fatalf("signing in = %d %+v", status, step)
		}
		return started, step
	}

	// Before anybody signs in there is nothing to answer.
	unanswered := f.startNative(clientID, challenge)
	var early problem
	if status := f.s.native("/consent", map[string]any{"request": unanswered.Request, "yes": true}, &early); status != http.StatusGone {
		t.Errorf("consent before signing in = %d %+v, want request_expired", status, early)
	}

	started, step := signIn()
	if step.Status != "consent" || step.Consent == nil || len(step.Consent.Scopes) == 0 {
		t.Fatalf("the first sign-in = %+v, want the consent step", step)
	}

	var answered nativeStep
	if status := f.s.native("/consent", map[string]any{"request": started.Request, "yes": false}, &answered); status != http.StatusOK ||
		answered.Status != "refused" || answered.Error != "access_denied" {
		t.Errorf("saying no = %d %+v, want access_denied", status, answered)
	}

	started, step = signIn()
	if step.Status != "consent" {
		t.Fatalf("after saying no = %+v, want consent again", step)
	}
	if status := f.s.native("/consent", map[string]any{"request": started.Request, "yes": true}, &answered); status != http.StatusOK ||
		answered.Status != "authorized" || answered.Code == "" {
		t.Fatalf("saying yes = %d %+v, want a code", status, answered)
	}
	tokens := f.token("/oauth2/token", clientID, "", url.Values{
		"grant_type": {"authorization_code"}, "code": {answered.Code},
		"redirect_uri": {nativeRedirect}, "code_verifier": {verifier},
	})
	if tokens.status != http.StatusOK {
		t.Fatalf("exchanging the code = %d %v", tokens.status, tokens.body)
	}

	// Allowed once, it is not asked again.
	if _, step = signIn(); step.Status != "authorized" {
		t.Errorf("the next sign-in = %+v, want a code at once", step)
	}
}

// An emailed code signs in from the app's screens as from the sign-in page,
// under the app's flow.
func TestLiveNativeSignInWithAnEmailedCode(t *testing.T) {
	t.Parallel()

	f := newOAuthFixture(t)
	f.withSteps("identifier", "email_code")
	clientID, _ := f.nativeApp(true)
	_, challenge := pkce(t)
	started := f.startNative(clientID, challenge)

	var refused problem
	if status := f.s.native("/password", map[string]any{
		"request": started.Request, "email": adaEmail, "password": adaPassword,
	}, &refused); status != http.StatusForbidden || refused.Code != "password_not_offered" {
		t.Errorf("a password = %d %+v, want password_not_offered", status, refused)
	}

	var held struct {
		Code struct {
			Handle string `json:"handle"`
		} `json:"code"`
	}
	if status := f.s.native("/login/start", map[string]any{"request": started.Request, "identifier": adaEmail}, &held); status != http.StatusOK || held.Code.Handle == "" {
		t.Fatalf("asking for a code = %d %+v", status, held)
	}

	code := codeIn(t, f.s.mail.wait(t, adaEmail).Body, 6)

	var step nativeStep
	if status := f.s.native("/email/code", map[string]any{"handle": held.Code.Handle, "code": code}, &step); status != http.StatusOK ||
		step.Status != "authorized" || step.Code == "" {
		t.Errorf("the code = %d %+v, want an authorization code", status, step)
	}
}
