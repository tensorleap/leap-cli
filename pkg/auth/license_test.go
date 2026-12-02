package auth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
)

func envInfo(t *testing.T, license string) *tensorleapapi.GetEnvironmentInfoResponse {
	t.Helper()
	raw := `{"clientStoragePrefixUrl":"","schemaVersion":1,"disableDatadogMetrics":false,"isCloud":false,"gatewayUrl":"","proxyUrl":""`
	if license != "" {
		raw += `,"licenseMetadata":` + license
	}
	raw += `}`
	var info tensorleapapi.GetEnvironmentInfoResponse
	if err := json.Unmarshal([]byte(raw), &info); err != nil {
		t.Fatal(err)
	}
	return &info
}

func TestLicenseLine(t *testing.T) {
	cases := []struct{ name, license, want string }{
		{"no license", "", ""},
		{"free default projects", `{"type":"free","maxUsers":1}`,
			"License: Free Tier, 1 project, evaluate up to 5,000 samples, no dataset curation or sample analysis; contact freetier@tensorleap.ai to unlock the full platform"},
		{"paid with limit and expiry", `{"type":"paid","expirationDate":"2027-01-31T00:00:00.000Z","maxProjects":3}`,
			"License: paid, expires 2027-01-31, 3 projects"},
		{"paid not activated", `{"type":"paid","expirationDate":"2027-01-31T00:00:00.000Z","activated":false}`,
			"License: paid, not activated, expires 2027-01-31"},
		{"free not activated", `{"type":"free","activated":false}`,
			"License: Free Tier, not activated, 1 project, evaluate up to 5,000 samples, no dataset curation or sample analysis; contact freetier@tensorleap.ai to unlock the full platform"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := LicenseLine(envInfo(t, c.license)); got != c.want {
				t.Fatalf("got %q\nwant %q", got, c.want)
			}
		})
	}
}

func TestDecodeLicenseToken(t *testing.T) {
	payload := base64.RawURLEncoding.EncodeToString([]byte(`{"activated":false,"user":{"email":"a@b.c"}}`))
	p := DecodeLicenseToken("h." + payload + ".s")
	if p.Activated == nil || *p.Activated || p.User.Email != "a@b.c" {
		t.Fatalf("got %+v", p)
	}
	if p := DecodeLicenseToken("not-a-jwt"); p.Activated != nil || p.User.Email != "" {
		t.Fatalf("got %+v", p)
	}
}

func TestNotActivatedMessage(t *testing.T) {
	token := func(payload string) LicenseTokenPayload {
		return DecodeLicenseToken("h." + base64.RawURLEncoding.EncodeToString([]byte(payload)) + ".s")
	}
	msg, fallback := notActivatedMessage(token(`{"licenseType":"free","activated":false,"activationUrl":"https://license.tensorleap.ai/v1/free-tier/activation/r","user":{"email":"a@b.c"}}`))
	if msg != "Press Activate my license in the email we sent to a@b.c. Tensorleap unlocks by itself." {
		t.Fatalf("free tier: %q", msg)
	}
	if !strings.Contains(fallback, "leap auth license -t <key>") || strings.Contains(msg, "<key>") {
		t.Fatalf("free tier: the key is only the fallback line, got %q / %q", msg, fallback)
	}
	if msg, _ := notActivatedMessage(token(`{"licenseType":"free","activated":false}`)); !strings.Contains(msg, "in the email we sent you.") {
		t.Fatalf("free tier without an email: %q", msg)
	}

	paid := "License installed but not activated. Apply the key from your Tensorleap email with `leap auth license -t <key>` or in the UI (Manage License)"
	if msg, fallback := notActivatedMessage(token(`{"licenseType":"paid","activated":false,"user":{"email":"a@b.c"}}`)); msg != paid || fallback != "" {
		t.Fatalf("other colored licenses keep the old message: %q / %q", msg, fallback)
	}
	for _, p := range []string{`{"licenseType":"free","activated":true}`, `{"licenseType":"free"}`, `{}`} {
		if msg, fallback := notActivatedMessage(token(p)); msg != "" || fallback != "" {
			t.Fatalf("%s is not a colored license: %q / %q", p, msg, fallback)
		}
	}
}

func TestLicenseActivated(t *testing.T) {
	f, tr := false, true
	cases := []struct {
		name string
		lic  any
		want bool
	}{
		// Today's generated client: the field lands in AdditionalProperties.
		{"extra field false", &tensorleapapi.LicenseMetadata{Type: "free", AdditionalProperties: map[string]interface{}{"activated": false}}, false},
		{"extra field true", &tensorleapapi.LicenseMetadata{Type: "free", AdditionalProperties: map[string]interface{}{"activated": true}}, true},
		{"field missing", &tensorleapapi.LicenseMetadata{Type: "paid"}, true},
		// A client regenerated after node-server's spec named the field: a typed pointer.
		{"typed field false", &struct {
			Activated *bool `json:"activated,omitempty"`
		}{&f}, false},
		{"typed field true", &struct {
			Activated *bool `json:"activated,omitempty"`
		}{&tr}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := boolField(c.lic, "activated", true); got != c.want {
				t.Fatalf("got %v, want %v", got, c.want)
			}
		})
	}
}

func TestLicenseInUse(t *testing.T) {
	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	future := time.Now().Add(time.Hour).Format(time.RFC3339)
	for name, tc := range map[string]struct {
		license string
		inUse   bool
	}{
		"no license":            {"", false},
		"trial that ended":      {`{"type":"trial","expirationDate":"` + past + `"}`, false},
		"trial still running":   {`{"type":"trial","expirationDate":"` + future + `"}`, true},
		"paid with no end date": {`{"type":"paid"}`, true},
		"free tier":             {`{"type":"free"}`, true},
		"free tier, not active": {`{"type":"free","activated":false}`, true},
	} {
		if got := LicenseInUse(envInfo(t, tc.license)); (got != "") != tc.inUse {
			t.Errorf("%s: got %q", name, got)
		}
	}
}

func TestNoActiveLicense(t *testing.T) {
	withFlag := func(license, flag string) *tensorleapapi.GetEnvironmentInfoResponse {
		info := envInfo(t, license)
		if flag != "" {
			info.AdditionalProperties = map[string]interface{}{"noActiveLicense": flag == "true"}
		}
		return info
	}
	past := time.Now().Add(-time.Hour).Format(time.RFC3339)
	ended := `{"type":"trial","expirationDate":"` + past + `"}`

	if NoActiveLicense(nil) || NoActiveLicense(withFlag("", "")) || NoActiveLicense(withFlag(`{"type":"paid"}`, "false")) {
		t.Fatal("only a server that says so has no active license; one that predates the field does not say")
	}
	for name, info := range map[string]*tensorleapapi.GetEnvironmentInfoResponse{
		"no license record": withFlag("", "true"),
		"trial that ended":  withFlag(ended, "true"),
	} {
		if !NoActiveLicense(info) || LicenseLine(info) != NoActiveLicenseLine || LicenseInUse(info) != "" {
			t.Errorf("%s: line %q, in use %q", name, LicenseLine(info), LicenseInUse(info))
		}
	}
	// a server that predates the field keeps the line it had
	if got := LicenseLine(withFlag(ended, "")); !strings.HasPrefix(got, "License: trial, expires ") {
		t.Errorf("got %q", got)
	}
}
