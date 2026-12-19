package login

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
	"github.com/a1i6ek/id/internal/model"
	"github.com/a1i6ek/id/internal/oauth"
	"github.com/a1i6ek/id/internal/signin"
)

// Each answer has the fields of its type in web/auth's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Auth, "DevicePage", oauth.DevicePage{})
	apitypes.Match(t, apitypes.Auth, "DeviceOrigin", oauth.DeviceOrigin{})
	apitypes.Match(t, apitypes.Auth, "ConsentPage", oauth.ConsentPage{})
	apitypes.Match(t, apitypes.Auth, "PhoneChallenge", signin.PhoneChallenge{})
	apitypes.Match(t, apitypes.Auth, "CodeChallenge", signin.CodeChallenge{})
	apitypes.Match(t, apitypes.Auth, "Started", signin.Started{})
	apitypes.Match(t, apitypes.Auth, "SignedInUser", meResponse{})
	apitypes.Match(t, apitypes.Auth, "LoginOptions", model.PublicLoginOptions{})
}
