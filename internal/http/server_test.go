package http

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/a1i6ek/id/internal/config"
	"github.com/a1i6ek/id/internal/http/services"
)

func init() {
	gin.SetMode(gin.TestMode)
}

// testEngine builds the real auth router, with its logging discarded.
func testEngine() *gin.Engine {
	r, err := newAuth(testConfig("http://localhost:5173", "http://localhost:5176", "http://localhost:5174"), nil, nil, discard(), &services.Provider{}, nil)
	if err != nil {
		panic(err)
	}
	return r
}

func testMyEngine(cfg config.Config) *gin.Engine {
	r, err := newMy(cfg, discard(), &services.Provider{}, nil)
	if err != nil {
		panic(err)
	}
	return r
}

func testAdminEngine(cfg config.Config) *gin.Engine {
	r, err := newAdmin(cfg, nil, nil, discard(), &services.Provider{}, nil)
	if err != nil {
		panic(err)
	}
	return r
}

func testConfig(issuer, myURL, adminURL string) config.Config {
	return config.Config{Issuer: issuer, SignInURL: issuer, MyURL: myURL, AdminURL: adminURL}
}

func discard() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

// sites builds the three sites as New does, each with an address of its own.
func sites(t *testing.T, issuer, myURL, adminURL string) Handlers {
	t.Helper()

	h, err := New(testConfig(issuer, myURL, adminURL), nil, nil, discard(), &services.Provider{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// Each site has its own paths, and only those: no route can be reached on
// another site's listener, with its cookies, origin and limits (ADR 0030).
func TestEachSiteServesItsOwnPathsOnly(t *testing.T) {
	h := sites(t, "http://auth.test", "http://my.test", "http://admin.test")
	auth, my, admin := h.Auth.(*gin.Engine), h.My.(*gin.Engine), h.Admin.(*gin.Engine)

	shared := []string{"/healthz", "/readyz"}
	for _, site := range []struct {
		name   string
		router *gin.Engine
		owns   func(path string) bool
	}{
		{"auth", auth, func(path string) bool {
			return !anyPrefix([]string{"/api/v1/my", "/api/v1/admin"}, path)
		}},
		{"my", my, func(path string) bool { return anyPrefix([]string{"/api/v1/my"}, path) }},
		{"admin", admin, func(path string) bool { return anyPrefix([]string{"/api/v1/admin"}, path) }},
	} {
		for _, route := range site.router.Routes() {
			if !site.owns(route.Path) && !slices.Contains(shared, route.Path) {
				t.Errorf("%s %s is on the %s site, which does not own it", route.Method, route.Path, site.name)
			}
		}
	}

	for _, tt := range []struct {
		site string
		h    http.Handler
		path string
	}{
		{"auth", h.Auth, "/api/v1/admin/me"},
		{"auth", h.Auth, "/api/v1/admin/setup"},
		{"auth", h.Auth, "/api/v1/my/me"},
		{"my", h.My, "/api/v1/admin/me"},
		{"my", h.My, "/api/v1/auth/me"},
		{"my", h.My, "/.well-known/openid-configuration"},
		{"my", h.My, "/oauth2/authorize"},
		{"admin", h.Admin, "/api/v1/my/me"},
		{"admin", h.Admin, "/api/v1/auth/login-options"},
		{"admin", h.Admin, "/oauth2/authorize"},
	} {
		if w := do(tt.h, http.MethodGet, tt.path, nil); w.Code != http.StatusNotFound {
			t.Errorf("%s GET %s = %d, want 404", tt.site, tt.path, w.Code)
		}
	}
}

// The My API reads no cookie: without a token it refuses, whatever else
// the request carries.
func TestTheMyAPITakesOnlyABearerToken(t *testing.T) {
	my := testMyEngine(testConfig("http://auth.test", "http://my.test", "http://admin.test"))

	for name, headers := range map[string]map[string]string{
		"nothing":            nil,
		"the session cookie": {"Cookie": "id_session=abc"},
		"another scheme":     {"Authorization": "Basic YTpi"},
	} {
		w := do(my, http.MethodGet, "/api/v1/my/me", headers)
		if w.Code != http.StatusUnauthorized || !strings.Contains(w.Body.String(), `"my_token_refused"`) {
			t.Errorf("%s: GET /api/v1/my/me = %d %s, want 401 my_token_refused", name, w.Code, w.Body)
		}
		if got := w.Header().Get("WWW-Authenticate"); !strings.HasPrefix(got, "Bearer ") {
			t.Errorf("%s: WWW-Authenticate = %q, want a Bearer challenge", name, got)
		}
	}
}

// Each site takes changes from its own origin only.
func TestEachSiteTakesChangesFromItsOwnOriginOnly(t *testing.T) {
	h := sites(t, "http://auth.test", "http://my.test", "http://admin.test")

	for _, tt := range []struct {
		name, path, origin string
		site               http.Handler
	}{
		{"the sign-in pages' origin on the admin API", "/api/v1/admin/auth/login", "http://auth.test", h.Admin},
		{"the account app's origin on the admin API", "/api/v1/admin/auth/login", "http://my.test", h.Admin},
		{"the admin panel's origin on the sign-in API", "/api/v1/auth/login", "http://admin.test", h.Auth},
		{"the account app's origin on the sign-in API", "/api/v1/auth/login", "http://my.test", h.Auth},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := do(tt.site, http.MethodPost, tt.path, map[string]string{"Origin": tt.origin})
			if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"cross_origin"`) {
				t.Errorf("POST %s from %s = %d %s, want 403 cross_origin", tt.path, tt.origin, w.Code, w.Body)
			}
		})
	}
}

// Each site's HSTS follows its own address.
func TestEachSiteHasItsOwnHSTS(t *testing.T) {
	for _, tt := range []struct {
		issuer, myURL, adminURL string
		onAuth, onMy, onAdmin   bool
	}{
		{"http://auth.test", "https://my.test", "https://admin.test", false, true, true},
		{"https://auth.test", "http://my.test", "http://admin.test", true, false, false},
	} {
		h := sites(t, tt.issuer, tt.myURL, tt.adminURL)

		for name, check := range map[string]struct {
			site http.Handler
			want bool
		}{"auth": {h.Auth, tt.onAuth}, "my": {h.My, tt.onMy}, "admin": {h.Admin, tt.onAdmin}} {
			got := do(check.site, http.MethodGet, "/healthz", nil).Header().Get("Strict-Transport-Security") != ""
			if got != check.want {
				t.Errorf("issuer %s, my %s, admin %s: HSTS on %s = %v, want %v", tt.issuer, tt.myURL, tt.adminURL, name, got, check.want)
			}
		}
	}
}

// An app passes on whatever starts with its paths, and the API decodes an
// escaped slash the app did not: no such path climbs to another API.
func TestNoEscapedPathClimbsToAnotherAPI(t *testing.T) {
	h := sites(t, "http://auth.test", "http://my.test", "http://admin.test")

	for _, path := range []string{
		"/api/v1/auth/..%2fadmin/me",
		"/api/v1/auth/..%2Fmy%2Fme",
		"/api/v1/auth/%2e%2e%2fadmin/me",
		"/api/v1/auth/..%5cadmin/me",
		"/oauth2/..%2fapi/v1/admin/me",
		"/.well-known/..%2fapi%2fv1%2fmy%2fme",
		"//api/v1/admin/me",
		"//api/v1/my/me",
		"/api/v1/administrators",
	} {
		if w := do(h.Auth, http.MethodGet, path, nil); w.Code != http.StatusNotFound {
			t.Errorf("auth GET %s = %d, want 404", path, w.Code)
		}
	}
	for _, path := range []string{"/api/v1/my/..%2fadmin/me", "/api/v1/my/%2e%2e%2fauth/me"} {
		if w := do(h.My, http.MethodGet, path, nil); w.Code != http.StatusNotFound && w.Code != http.StatusUnauthorized {
			t.Errorf("my GET %s = %d, want 404 or the token's 401", path, w.Code)
		}
	}
}

// do sends a request through the handler and returns the response.
func do(r http.Handler, method, path string, headers map[string]string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w
}

func TestRoutes(t *testing.T) {
	tests := []struct {
		name     string
		method   string
		path     string
		wantCode int
		wantBody map[string]any
		// wantType is the answer's media type, when it says.
		wantType string
	}{
		{
			name: "health check", method: http.MethodGet, path: "/healthz",
			wantCode: http.StatusOK, wantBody: map[string]any{"status": "ok"},
		},
		{
			name: "unknown path", method: http.MethodGet, path: "/nope",
			wantCode: http.StatusNotFound, wantType: "application/problem+json",
			wantBody: map[string]any{"code": "not_found", "detail": "There is nothing here.", "title": "Not Found", "status": float64(404), "type": "http://localhost:5173/problems/not_found"},
		},
		{
			name: "unknown path under the api group", method: http.MethodGet, path: "/api/v1/nope",
			wantCode: http.StatusNotFound, wantType: "application/problem+json",
			wantBody: map[string]any{"code": "not_found", "detail": "There is nothing here.", "title": "Not Found", "status": float64(404), "type": "http://localhost:5173/problems/not_found"},
		},
	}

	r := testEngine()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := do(r, tt.method, tt.path, nil)

			if w.Code != tt.wantCode {
				t.Fatalf("status = %d, want %d (body: %s)", w.Code, tt.wantCode, w.Body)
			}

			if tt.wantType != "" && !strings.HasPrefix(w.Header().Get("Content-Type"), tt.wantType) {
				t.Errorf("Content-Type = %q, want %s", w.Header().Get("Content-Type"), tt.wantType)
			}
			var got map[string]any
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
				t.Fatalf("body is not JSON: %s", w.Body)
			}
			for key, want := range tt.wantBody {
				if got[key] != want {
					t.Errorf("body[%q] = %v, want %v", key, got[key], want)
				}
			}
		})
	}
}

// The matrix of who may call the API lives with the middleware, in
// cors/cors_test.go. What matters here is that the engine actually
// mounts it: a server that forgot to would pass every test over there.
func TestEngineAppliesCORS(t *testing.T) {
	r := testEngine()

	w := do(r, http.MethodOptions, "/oauth2/token", map[string]string{"Origin": "https://spa.example.com"})
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("a preflight to the token endpoint: Access-Control-Allow-Origin = %q, want *", got)
	}

	w = do(r, http.MethodGet, "/healthz", map[string]string{"Origin": "http://localhost:5173"})
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Errorf("Access-Control-Allow-Origin = %q, want it unset", got)
	}
}

// A caller cannot choose the address it is recorded under: with no proxy
// trusted, X-Forwarded-For is ignored.
func TestForwardedForIsNotTrustedByDefault(t *testing.T) {
	r := testEngine()

	var seen string
	r.GET("/ip", func(c *gin.Context) { seen = c.ClientIP() })

	req := httptest.NewRequest(http.MethodGet, "/ip", nil)
	req.RemoteAddr = "203.0.113.7:4000"
	req.Header.Set("X-Forwarded-For", "10.0.0.1")
	r.ServeHTTP(httptest.NewRecorder(), req)

	if seen != "203.0.113.7" {
		t.Errorf("ClientIP() = %q, want the connection's own address", seen)
	}
}

func TestNewRefusesABadTrustedProxy(t *testing.T) {
	cfg := config.Config{TrustedProxies: []string{"not an address"}}

	if _, err := newAuth(cfg, nil, nil, discard(), &services.Provider{}, nil); err == nil {
		t.Error("New() accepted a trusted proxy that is not an address")
	}
}
