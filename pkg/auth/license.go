package auth

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
)

const LicenseContact = "freetier@tensorleap.ai"
const FreeTierMaxEvaluateSamples = 5000
const freeTierDefaultMaxProjects = 1

// LicenseActivated is false only for a colored (not yet activated) license.
func LicenseActivated(lic *tensorleapapi.LicenseMetadata) bool {
	return activatedField(lic)
}

// activatedField reads `activated` through the JSON form, so it works whether the
// generated client keeps the field in AdditionalProperties (clients generated before
// node-server's spec named it) or as a typed field (after the next regeneration).
// A missing field means activated, as before.
func activatedField(v any) bool {
	b, err := json.Marshal(v)
	if err != nil {
		return true
	}
	var f struct {
		Activated *bool `json:"activated"`
	}
	if json.Unmarshal(b, &f) != nil || f.Activated == nil {
		return true
	}
	return *f.Activated
}

// LicenseLine renders the server's license for `leap auth whoami`; "" when the
// server reports no license.
func LicenseLine(info *tensorleapapi.GetEnvironmentInfoResponse) string {
	if info == nil {
		return ""
	}
	lic, ok := info.GetLicenseMetadataOk()
	if !ok || lic == nil {
		return ""
	}
	maxProjects := int(lic.GetMaxProjects())
	notActivated := ""
	if !LicenseActivated(lic) {
		notActivated = ", not activated"
	}
	if lic.GetType() == tensorleapapi.LICENSETYPE_FREE {
		if maxProjects == 0 {
			maxProjects = freeTierDefaultMaxProjects
		}
		return fmt.Sprintf(
			"License: Free Tier%s, %s, evaluate up to %s samples, no dataset curation or sample analysis; contact %s to unlock the full platform",
			notActivated, projectsPhrase(maxProjects), formatThousands(FreeTierMaxEvaluateSamples), LicenseContact,
		)
	}
	parts := []string{string(lic.GetType()) + notActivated}
	if exp, ok := lic.GetExpirationDateOk(); ok && exp != nil {
		parts = append(parts, "expires "+exp.Format("2006-01-02"))
	}
	if maxProjects > 0 {
		parts = append(parts, projectsPhrase(maxProjects))
	}
	return "License: " + strings.Join(parts, ", ")
}

// LicenseInUse renders the license the server works under now; "" when it has none, or one that has ended
func LicenseInUse(info *tensorleapapi.GetEnvironmentInfoResponse) string {
	if info == nil {
		return ""
	}
	lic, ok := info.GetLicenseMetadataOk()
	if !ok || lic == nil {
		return ""
	}
	if exp, ok := lic.GetExpirationDateOk(); ok && exp != nil && exp.Before(time.Now()) {
		return ""
	}
	return LicenseLine(info)
}

func projectsPhrase(n int) string {
	if n == 1 {
		return "1 project"
	}
	return fmt.Sprintf("%d projects", n)
}

func formatThousands(n int) string {
	s := fmt.Sprintf("%d", n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
