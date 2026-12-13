package applications

import (
	"testing"

	"github.com/a1i6ek/id/internal/http/apitypes"
)

// Each answer has the fields of its type in web/admin's types.ts.
func TestAnswersMatchTheAppsTypes(t *testing.T) {
	apitypes.Match(t, apitypes.Admin, "Application", applicationResponse{})
	apitypes.Match(t, apitypes.Admin, "ApplicationWithSecret", secretResponse{})
	apitypes.Match(t, apitypes.Admin, "ApplicationPage", pageResponse{})
	apitypes.Match(t, apitypes.Admin, "APIAccess", accessAPI{})
	apitypes.Match(t, apitypes.Admin, "LogoutDelivery", logoutDelivery{})
	apitypes.Match(t, apitypes.Admin, "MobileConfig", mobileConfigResponse{})
	apitypes.Match(t, apitypes.Admin, "MobileConfigApplication", mobileApplication{})
	apitypes.Match(t, apitypes.Admin, "MobileConfigAndroid", mobileAndroid{})
	apitypes.Match(t, apitypes.Admin, "MobileConfigIOS", mobileIOS{})
	apitypes.Match(t, apitypes.Admin, "MobileConfigSocial", mobileSocial{})
}
