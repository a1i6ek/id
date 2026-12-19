package profile

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/my's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.My, "User", userResponse{})
}
