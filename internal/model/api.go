package model

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/a1i6ek/id/internal/brand"
)

type API struct {
	Base

	Name        string `gorm:"size:100;not null" json:"name"`
	Identifier  string `gorm:"size:255;not null;uniqueIndex" json:"identifier"`
	Description string `gorm:"size:255;not null;default:''" json:"description"`

	EnforceRoles bool `gorm:"not null" json:"enforce_roles"`

	// SigningAlgorithm is asymmetric, so the API verifies with published keys
	// and never holds one that signs.
	SigningAlgorithm string `gorm:"type:varchar(16);not null" json:"signing_algorithm"`

	TokenLifetime int `gorm:"not null" json:"token_lifetime"`

	AllowOfflineAccess bool `gorm:"not null" json:"allow_offline_access"`

	System string `gorm:"type:varchar(16);not null;default:''" json:"system,omitempty"`

	Scopes []APIScope `gorm:"constraint:OnDelete:CASCADE" json:"scopes,omitempty"`
}

func (API) TableName() string {
	return "apis"
}

const (
	SystemAdminAPI = "admin"
	SystemMyAPI    = "my"
)

const (
	ScopeMyRead  = "my.read"
	ScopeMyWrite = "my.write"
)

// The applications the server makes itself: admin-cli calls the admin API
// as a service, and my is the account app (my.<domain>), the only one whose
// tokens act as the person in their browser (ADR 0030).
const (
	AdminCLIClientID = "admin-cli"
	MyClientID       = "my"
)

// MyCallbackPath and MyLogoutPath are where the account app takes back a
// sign-in and lands after signing out.
const (
	MyCallbackPath = "/auth/callback"
	MyLogoutPath   = "/"
)

// NewMyApplication is the account app's application: a web app signing in
// with a secret, whose people see no consent page (the account is theirs)
// and whose tokens last only as long as the session that signed in.
func NewMyApplication(myURL string) Application {
	app := NewApplication(ProfileWeb)
	app.Name = "Account"
	app.Description = "The account app (my.<domain>), where people manage their own account. Made by the server; its address and secret follow ID_MY_URL and ID_MY_CLIENT_SECRET."
	app.ClientID = MyClientID
	app.AllowRegistration = false
	app.AssertRoles = false
	app.Scopes = []string{ScopeOpenID, ScopeProfile, ScopePhone, ScopeEmail, ScopeOfflineAccess}
	app.AccessTokenLifetime = 5 * 60
	app.FollowMyURL(myURL)
	return app
}

// FollowMyURL points the account app's redirects at myURL, saying whether
// they changed.
func (a *Application) FollowMyURL(myURL string) bool {
	redirects := []string{myURL + MyCallbackPath}
	logouts := []string{myURL + MyLogoutPath}
	if slices.Equal(a.RedirectURIs, redirects) && slices.Equal(a.PostLogoutRedirectURIs, logouts) {
		return false
	}
	a.RedirectURIs, a.PostLogoutRedirectURIs = redirects, logouts
	return true
}

// UseSecret makes secret the application's only one, saying whether it
// changed. For the account app, whose secret is configured, not issued.
func (a *Application) UseSecret(secret string, now time.Time) bool {
	if a.CheckSecret(secret, now) && a.PreviousSecretHash == "" {
		return false
	}
	sum := sha256.Sum256([]byte(secret))
	a.ClientSecretHash = hex.EncodeToString(sum[:])
	a.SecretHint = secret[len(secret)-4:]
	a.SecretCreatedAt = &now
	a.PreviousSecretHash, a.PreviousSecretExpiresAt = "", nil
	return true
}

// IsBuiltIn says the server made the application and keeps it: it can be
// turned off, never deleted.
func (a Application) IsBuiltIn() bool {
	return a.ClientID == AdminCLIClientID || a.ClientID == MyClientID
}

func SystemAPIs() []API {
	admin := API{
		Name:             "Admin API",
		Identifier:       brand.AdminAPIIdentifier,
		Description:      "This server's admin API, for software managing users and settings as a service.",
		System:           SystemAdminAPI,
		SigningAlgorithm: AlgRS256,
	}
	for _, permission := range AdminPermissions {
		admin.Scopes = append(admin.Scopes, APIScope{
			Name:        permission.Name,
			Description: permission.Description,
			IsDefault:   true,
		})
	}

	my := API{
		Name:             "My API",
		Identifier:       brand.MyAPIIdentifier,
		Description:      "A signed-in person's own account: what the account app (my.<domain>) does.",
		System:           SystemMyAPI,
		SigningAlgorithm: AlgRS256,
		Scopes: []APIScope{
			{Name: ScopeMyRead, Description: "Read the user's profile, sessions and connected applications", IsDefault: true},
			{Name: ScopeMyWrite, Description: "Change the user's profile, password and email, and end their sessions"},
		},
	}

	return []API{admin, my}
}

// APIScope is one thing a token for an API may allow — "orders:read" — which
// the API checks for.
type APIScope struct {
	Base

	APIID       uuid.UUID `gorm:"type:uuid;not null;uniqueIndex:idx_api_scopes_api_name,priority:1" json:"api_id"`
	Name        string    `gorm:"size:128;not null;uniqueIndex:idx_api_scopes_api_name,priority:2" json:"name"`
	Description string    `gorm:"size:255;not null;default:''" json:"description"`

	// IsDefault adds the scope to every token for the API, subject to the same
	// allowance and role rules.
	IsDefault bool `gorm:"not null" json:"is_default"`
}

// Signing algorithms for access tokens. HS256 is excluded: every API would have
// to hold the signing secret.
const (
	AlgRS256 = "RS256"
	AlgPS256 = "PS256"
	AlgES256 = "ES256"
)

var SigningAlgorithms = []string{AlgRS256, AlgPS256, AlgES256}

const (
	minAPITokenLifetime = 60
	maxAPITokenLifetime = MaxAccessTokenLifetime
)

func (APIScope) TableName() string {
	return "api_scopes"
}

type ApplicationAPI struct {
	ApplicationID uuid.UUID    `gorm:"type:uuid;primaryKey" json:"application_id"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	APIID         uuid.UUID    `gorm:"type:uuid;primaryKey" json:"api_id"`
	API           *API         `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	CreatedAt     time.Time    `gorm:"not null" json:"created_at"`
}

func (ApplicationAPI) TableName() string {
	return "application_apis"
}

type ApplicationAPIScope struct {
	ApplicationID uuid.UUID    `gorm:"type:uuid;primaryKey" json:"application_id"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	APIScopeID    uuid.UUID    `gorm:"type:uuid;primaryKey" json:"api_scope_id"`
	APIScope      *APIScope    `gorm:"constraint:OnDelete:CASCADE" json:"-"`
}

func (ApplicationAPIScope) TableName() string {
	return "application_api_scopes"
}

// APIIntrospector is an application allowed to introspect the access tokens
// issued for an API, whichever client they were issued to: the API's own
// backend, asking whether a token it was handed is still live. Being allowed
// to request tokens for an API (ApplicationAPI) is not this: the answer
// names the token's user, scope and roles, so only the API's own clients are
// listed. Only a confidential application may be.
type APIIntrospector struct {
	APIID         uuid.UUID    `gorm:"type:uuid;primaryKey" json:"api_id"`
	API           *API         `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	ApplicationID uuid.UUID    `gorm:"type:uuid;primaryKey;index:idx_api_introspectors_application" json:"application_id"`
	Application   *Application `gorm:"constraint:OnDelete:CASCADE" json:"-"`
	CreatedAt     time.Time    `gorm:"not null" json:"created_at"`
}

func (APIIntrospector) TableName() string {
	return "api_introspectors"
}

var scopeNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*([:._-][a-z0-9]+)*$`)

// AccessTokenAlgorithm is what the API's access tokens are signed with;
// RS256 for none.
func (a *API) AccessTokenAlgorithm() string {
	if a == nil || a.SigningAlgorithm == "" {
		return AlgRS256
	}
	return a.SigningAlgorithm
}

func (a API) Validate() error {
	if strings.TrimSpace(a.Name) == "" {
		return fmt.Errorf("name is required")
	}

	if a.Identifier == "" {
		return fmt.Errorf("identifier is required")
	}
	if strings.ContainsAny(a.Identifier, " \t\r\n") {
		return fmt.Errorf("identifier must not contain spaces")
	}
	if len(a.Identifier) > 255 {
		return fmt.Errorf("identifier must be at most 255 characters")
	}
	// A client names the API as a resource (RFC 8707 §2), which is an
	// absolute URI without a fragment: https://api.example.com, or a URN.
	if parsed, err := url.Parse(a.Identifier); err != nil || !parsed.IsAbs() || parsed.Fragment != "" || strings.Contains(a.Identifier, "#") {
		return fmt.Errorf("identifier must be an absolute URI, such as https://api.example.com or urn:example:api")
	}

	if !slices.Contains(SigningAlgorithms, a.SigningAlgorithm) {
		return fmt.Errorf("signing_algorithm must be one of: %s", strings.Join(SigningAlgorithms, ", "))
	}

	if a.TokenLifetime != 0 && (a.TokenLifetime < minAPITokenLifetime || a.TokenLifetime > maxAPITokenLifetime) {
		return fmt.Errorf("token_lifetime must be between %d and %d seconds, or 0 to use the application's", minAPITokenLifetime, maxAPITokenLifetime)
	}

	seen := map[string]bool{}
	for _, scope := range a.Scopes {
		switch {
		case !scopeNamePattern.MatchString(scope.Name) || len(scope.Name) > 128:
			return fmt.Errorf("scopes: %q must be lower case words joined by : . - or _, such as orders:read", scope.Name)
		case slices.Contains(Scopes, scope.Name):
			return fmt.Errorf("scopes: %q is an OpenID Connect scope and cannot be an API scope", scope.Name)
		case seen[scope.Name]:
			return fmt.Errorf("scopes: %q is listed twice", scope.Name)
		case len(scope.Description) > 255:
			return fmt.Errorf("scopes: the description of %q must be at most 255 characters", scope.Name)
		}
		seen[scope.Name] = true
	}

	return nil
}
