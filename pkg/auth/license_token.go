package auth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

// freeLicenseType is the licenseType of a Free Tier signup's token
const freeLicenseType = "free"

type LicenseTokenPayload struct {
	Activated   *bool  `json:"activated"`
	LicenseType string `json:"licenseType"`
	User        struct {
		Email string `json:"email"`
	} `json:"user"`
	// Exp ends the window in which the token can be applied, not the license
	Exp int64 `json:"exp"`
}

func (p LicenseTokenPayload) applyWindowEnded() bool {
	return p.Exp != 0 && time.Now().Unix() >= p.Exp
}

// Unverified: only feeds hints and analytics, the server validates the signature.
func DecodeLicenseToken(token string) LicenseTokenPayload {
	var p LicenseTokenPayload
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return p
	}
	raw, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(parts[1], "="))
	if err != nil {
		return p
	}
	_ = json.Unmarshal(raw, &p)
	return p
}
