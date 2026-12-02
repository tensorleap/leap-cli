package auth

import (
	"context"
	"fmt"
	"strings"

	"github.com/tensorleap/leap-cli/pkg/analytics"
	"github.com/tensorleap/leap-cli/pkg/api"
	"github.com/tensorleap/leap-cli/pkg/log"
	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
)

func GetWhoami(ctx context.Context) (*tensorleapapi.UserData, error) {
	userData, _, err := api.ApiClient.WhoAmI(ctx).Execute()
	if err != nil {
		return nil, err
	}
	return userData, nil
}

func SetLicense(ctx context.Context, licenseToken string) error {
	result, response, err := api.ApiClient.ExtendTrial(ctx).ExtendTrialParams(*tensorleapapi.NewExtendTrialParams(licenseToken)).Execute()
	if err = api.CheckRes(response, err); err != nil {
		return err
	}
	if !result.Success {
		return fmt.Errorf("failed to set license")
	}
	user, hasUser := result.GetRegisteredUserOk()
	if hasUser {
		// the admin the server registered for this license, so this device's events reach that user before any login
		_ = saveAnalyticsUserID(user.Id)
	}
	log.Info("License set successfully")
	if hasUser {
		log.Infof("Open %s and register with %s to finish setup", api.GetBaseUrlFromContext(ctx), user.Email)
	}
	if msg, fallback := notActivatedMessage(DecodeLicenseToken(licenseToken)); msg != "" {
		log.Warn(msg)
		if fallback != "" {
			log.Info(fallback)
		}
	}
	return nil
}

// SetSavedLicense applies a license the user did not name in this command (leap mcp config saved it),
// so it never replaces one the server is working under
func SetSavedLicense(ctx context.Context, licenseToken string) error {
	status, _, err := api.ApiClient.GetAuthStatus(ctx).Execute()
	// before anyone registers there is no license in use, and the server's license cannot be read yet
	if err != nil || status.Status != tensorleapapi.AUTHSTATUS_NO_USERS {
		info, response, err := api.ApiClient.GetEnvironmentInfo(ctx).Execute()
		if err = api.CheckRes(response, err); err != nil {
			return fmt.Errorf("could not read this server's license (%v). Sign in with `leap auth login` and run this again, or name the license: leap auth license -t <token>", err)
		}
		if current := LicenseInUse(info); current != "" {
			return fmt.Errorf("this server already works under a license (%s). To replace it, name the new one: leap auth license -t <token>", strings.TrimPrefix(current, "License: "))
		}
	}
	return SetLicense(ctx, licenseToken)
}

// notActivatedMessage tells how to activate a colored (not yet activated) license; "" for any other.
// A Free Tier signup activates with one press in its email, so the key is only the fallback there.
func notActivatedMessage(p LicenseTokenPayload) (msg, fallback string) {
	if p.Activated == nil || *p.Activated {
		return "", ""
	}
	if p.LicenseType != freeLicenseType {
		return "License installed but not activated. Apply the key from your Tensorleap email with `leap auth license -t <key>` or in the UI (Manage License)", ""
	}
	email := "the email we sent you"
	if p.User.Email != "" {
		email = "the email we sent to " + p.User.Email
	}
	return fmt.Sprintf("Press Activate my license in %s. Tensorleap unlocks by itself.", email),
		"If the button doesn't work, apply the key from that email with `leap auth license -t <key>` or in the UI (Manage License)."
}

// saveAnalyticsUserID is analytics.SaveUserIDIfMissing; tests replace it to keep ~/.tensorleap untouched
var saveAnalyticsUserID = analytics.SaveUserIDIfMissing
