// Package passkey is the WebAuthn relying party both kinds of sign-in use:
// the sign-in pages' for users, the panel's for administrators. Each is its
// own site, so a passkey made on one is never offered on the other.
package passkey

import (
	"errors"
	"fmt"
	"net/url"
	"slices"

	"github.com/go-webauthn/webauthn/webauthn"

	"github.com/a1i6ek/id/internal/brand"
)

// RelyingParty is the passkey relying party of the sites at siteURLs, where
// its ceremonies run (the sign-in pages and the account, for users): its
// passkeys are bound to rpID, a domain every site is at or under
// (config.PasskeyRPID), or the first site's host when "".
func RelyingParty(rpID string, siteURLs ...string) (*webauthn.WebAuthn, error) {
	var origins []string
	for _, site := range siteURLs {
		parsed, err := url.Parse(site)
		if err != nil || parsed.Hostname() == "" {
			return nil, fmt.Errorf("passkey: %q has no host for passkeys", site)
		}
		if rpID == "" {
			rpID = parsed.Hostname()
		}
		if origin := parsed.Scheme + "://" + parsed.Host; !slices.Contains(origins, origin) {
			origins = append(origins, origin)
		}
	}
	if len(origins) == 0 {
		return nil, errors.New("passkey: no site to make passkeys on")
	}

	return webauthn.New(&webauthn.Config{
		RPID:          rpID,
		RPDisplayName: brand.Name,
		RPOrigins:     origins,
	})
}
