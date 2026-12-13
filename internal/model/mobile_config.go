package model

import (
	"net/url"
	"strings"
)

// A mobile app's config.json (format id-mobile-config): what its build ships
// to sign in with, every value public.
const (
	MobileConfigFormat  = "id-mobile-config"
	MobileConfigVersion = 1
)

// PrivateUseRedirect is the first redirect URI with a private-use scheme
// (RFC 8252 §7.1), which the app registers as its own: a social sign-in in
// the browser comes back to it.
func (a Application) PrivateUseRedirect() (string, bool) {
	for _, raw := range a.RedirectURIs {
		if _, ok := privateUseScheme(raw); ok {
			return raw, true
		}
	}
	return "", false
}

// privateUseScheme is a redirect URI's scheme when it is a private-use one:
// a reverse domain name, so with a dot, which the web's and Expo Go's never
// have.
func privateUseScheme(raw string) (string, bool) {
	parsed, err := url.Parse(raw)
	if err != nil {
		return "", false
	}
	scheme := strings.ToLower(parsed.Scheme)
	if !strings.Contains(scheme, ".") {
		return "", false
	}
	return scheme, true
}

// AndroidBuild is the listed Android build with the package, the first when
// none is named.
func (a Application) AndroidBuild(packageName string) (AndroidApp, bool) {
	for _, app := range a.AndroidApps {
		if packageName == "" || app.PackageName == packageName {
			return app, true
		}
	}
	return AndroidApp{}, packageName == ""
}

// IOSBuild is the listed iOS app ID, the first when none is named.
func (a Application) IOSBuild(appID string) (string, bool) {
	for _, id := range a.IOSAppIDs {
		if appID == "" || id == appID {
			return id, true
		}
	}
	return "", appID == ""
}

// SplitIOSAppID is an iOS app ID's team and bundle IDs.
func SplitIOSAppID(appID string) (teamID, bundleID string) {
	teamID, bundleID, _ = strings.Cut(appID, ".")
	return teamID, bundleID
}
