package http

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// A browser never reaches the API directly: each app's server answers its
// origin and passes on only the paths in its API_PATHS
// (web/<app>/src/lib/server/api.ts). A route outside them would reach the
// API's tests and nobody else, so the list is held to the routes here.
func TestEveryRouteIsReachableThroughItsApp(t *testing.T) {
	tests := []struct {
		name   string
		engine *gin.Engine
		source string
	}{
		{"the auth API, through the sign-in pages", testEngine(), "../../web/auth/src/lib/server/api.ts"},
		{"the My API, through the account app", testMyEngine(testConfig("http://localhost:5173", "http://localhost:5174", "http://localhost:5175")), "../../web/my/src/lib/server/api.ts"},
		{"the admin API, through the admin panel", testAdminEngine(testConfig("http://localhost:5173", "http://localhost:5174", "http://localhost:5175")), "../../web/admin/src/lib/server/api.ts"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			paths := apiPaths(t, read(t, test.source))

			for _, route := range test.engine.Routes() {
				// The orchestrator's, asked on the API's own port.
				if route.Path == "/healthz" || route.Path == "/readyz" {
					continue
				}

				if !anyPrefix(paths, concrete(route.Path)) {
					t.Errorf("%s %s is not passed on to the API by %s", route.Method, route.Path, test.source)
				}
			}
		})
	}
}

// The account app reads a few of the sign-in pages' public settings at the
// auth API, without the session. Each must be a route there that reads, so
// nothing of the person can be sent through it.
func TestTheAccountAppReadsOnlyPublicSettingsAtTheAuthAPI(t *testing.T) {
	engine := testEngine()
	reads := map[string]bool{}
	for _, route := range engine.Routes() {
		if route.Method == "GET" {
			reads[route.Path] = true
		}
	}

	for _, path := range quotedList(t, read(t, "../../web/my/src/lib/server/api.ts"), "PUBLIC_AUTH_PATHS") {
		if !reads[path] {
			t.Errorf("%s is not a route of the auth API that reads", path)
		}
		if !strings.HasPrefix(path, "/api/v1/auth/") {
			t.Errorf("%s is not under /api/v1/auth", path)
		}
	}
	for _, private := range []string{"/api/v1/auth/me", "/api/v1/auth/consent", "/api/v1/auth/device"} {
		if anyPrefix(quotedList(t, read(t, "../../web/my/src/lib/server/api.ts"), "PUBLIC_AUTH_PATHS"), private) {
			t.Errorf("the account app passes %s on, which holds the person's own", private)
		}
	}
}

// The provider takes form posts from other origins and from none: a backend
// redeeming a code, an SPA at the token endpoint, a SAML or Apple answer. A
// built SvelteKit app refuses those before its hooks run, so the auth app
// turns that check off — which is safe only while the app has no form action
// or endpoint of its own for the check to protect.
func TestTheAuthAppLetsTheProviderTakeFormPosts(t *testing.T) {
	vite := read(t, "../../web/auth/vite.config.ts")
	if !regexp.MustCompile(`csrf:\s*\{\s*trustedOrigins:\s*\['\*'\]\s*\}`).MatchString(vite) {
		t.Error("web/auth/vite.config.ts does not set csrf: { trustedOrigins: ['*'] }; the token endpoint answers 403 through the built app")
	}

	err := filepath.WalkDir("../../web/auth/src/routes", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := entry.Name()
		switch {
		case strings.HasPrefix(name, "+server."):
			t.Errorf("%s: an endpoint of the auth app's own, with SvelteKit's CSRF check off", path)
		case strings.HasPrefix(name, "+page.server.") && strings.Contains(read(t, path), "actions"):
			t.Errorf("%s: a form action, with SvelteKit's CSRF check off", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// Each app's pages hold who is signed in, so its policy refuses what would
// let an injected tag do anything with them: no script but its own, no
// plugin, no <base> pointing its links elsewhere, no form sending what was
// typed to another site, and no frame around it.
func TestTheAppsPoliciesHoldTheirPagesIn(t *testing.T) {
	for _, app := range []string{"auth", "my", "admin"} {
		config := read(t, "../../web/"+app+"/vite.config.ts")
		for _, directive := range []string{
			`'script-src': ['self']`,
			`'object-src': ['none']`,
			`'base-uri': ['none']`,
			`'form-action': ['self']`,
			`'frame-ancestors': ['none']`,
		} {
			if !strings.Contains(config, directive) {
				t.Errorf("web/%s/vite.config.ts: the policy does not say %s", app, directive)
			}
		}
	}
}

// adapter-node no longer reads ORIGIN at run time: an app knows its own
// address only if it was built with it, and without it takes https, so the
// admin panel refuses its own forms over plain http. Each app reads ORIGIN as it
// is built, and the stack builds each with its own address.
func TestEachAppIsBuiltWithItsOwnAddress(t *testing.T) {
	for _, app := range []string{"auth", "my", "admin"} {
		if config := read(t, "../../web/"+app+"/vite.config.ts"); !strings.Contains(config, "paths: { origin: process.env.ORIGIN") {
			t.Errorf("web/%s/vite.config.ts does not take its origin from ORIGIN as it is built", app)
		}
	}

	// docker-compose.yml fills the stack's ${...} from .env.prod: without it
	// each app is built with an empty address.
	if include := read(t, "../../docker-compose.yml"); !strings.Contains(include, "  - path: docker-compose.stack.yml\n    env_file: .env.prod\n") {
		t.Error("docker-compose.yml does not include docker-compose.stack.yml with env_file .env.prod")
	}

	compose := read(t, "../../docker-compose.stack.yml")
	for app, url := range map[string]string{"web/auth": "ID_ISSUER", "web/my": "ID_MY_URL", "web/admin": "ID_ADMIN_URL"} {
		if !strings.Contains(compose, "dockerfile: "+app+"/Dockerfile\n      args: { VERSION: \"${VERSION:-dev}\", ORIGIN: \"${"+url+"?set "+url+" in .env.prod}\" }") {
			t.Errorf("docker-compose.stack.yml does not build %s with ORIGIN ${%s}", app, url)
		}
		if dockerfile := read(t, "../../"+app+"/Dockerfile"); !strings.Contains(dockerfile, `ORIGIN="${ORIGIN}" bun run build`) {
			t.Errorf("%s/Dockerfile does not build the app with its ORIGIN", app)
		}
		// Each image is built from the repository root with everything
		// ignored but what its ignore file lets in: its own folder.
		if ignore := read(t, "../../"+app+"/Dockerfile.dockerignore"); !strings.Contains(ignore, "\n!"+app+"\n") {
			t.Errorf("%s/Dockerfile.dockerignore does not let %s into the build", app, app)
		}
	}
}

func read(t *testing.T, path string) string {
	t.Helper()

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(data)
}

// concrete fills a route's parameters in, giving a path a request could have.
func concrete(route string) string {
	return regexp.MustCompile(`[:*][a-z_]+`).ReplaceAllString(route, "x")
}

// apiPaths reads the `const API_PATHS = [...]` list of an app's api.ts.
func apiPaths(t *testing.T, source string) []string {
	t.Helper()
	return quotedList(t, source, "API_PATHS")
}

// quotedList reads `const name = ['…', …]` from an app's source.
func quotedList(t *testing.T, source, name string) []string {
	t.Helper()

	list := regexp.MustCompile(`(?s)const ` + name + ` = \[(.*?)\]`).FindStringSubmatch(source)
	if list == nil {
		t.Fatalf("the file has no `const %s = [...]`", name)
	}

	var paths []string
	for _, quoted := range regexp.MustCompile(`'([^']+)'`).FindAllStringSubmatch(list[1], -1) {
		paths = append(paths, quoted[1])
	}

	return paths
}

// anyPrefix matches as isApiPath does: the request path is one, or starts
// with one followed by a slash.
func anyPrefix(prefixes []string, path string) bool {
	for _, prefix := range prefixes {
		if path == prefix || strings.HasPrefix(path, prefix+"/") {
			return true
		}
	}

	return false
}
