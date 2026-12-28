package auth

import (
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
	"github.com/tensorleap/leap-cli/pkg/config"
	"github.com/tensorleap/leap-cli/pkg/log"
)

// the license leap mcp config saved, so leap server install applies it without the token in an assistant's chat
const savedLicenseKey = "license.token"

// SharedLicenseDir holds one copy of the saved license per OS account, readable by every account on the machine:
// on a shared server the install often runs from another account (the one that owns the data, or has sudo)
// than the one that signed up. /var/tmp, not /tmp: it survives a reboot. Tests replace it.
var SharedLicenseDir = "/var/tmp"

const sharedLicensePrefix = "tensorleap-license-"

// a license is about 1 KB
const maxSharedLicenseBytes = 16 << 10

var ErrInvalidLicense = errors.New("this is not a Tensorleap license token; copy it again from the page you signed up on")

var ErrSavedLicenseExpired = errors.New("the Tensorleap license saved on this machine has expired and can no longer be applied. Apply a new one with: leap auth license -t <token>")

// LicenseEmail checks that a token can be saved and returns the email it was issued to
func LicenseEmail(token string) (string, error) {
	email := DecodeLicenseToken(strings.TrimSpace(token)).User.Email
	if email == "" {
		return "", ErrInvalidLicense
	}
	return email, nil
}

// SaveLicense keeps the token in the leap config, which becomes readable only by the user
func SaveLicense(token string) error {
	viper.Set(savedLicenseKey, strings.TrimSpace(token))
	if err := config.Save(); err != nil {
		return err
	}
	// viper writes 0644 and keeps an existing file's mode
	return os.Chmod(viper.ConfigFileUsed(), 0o600)
}

func osAccount() string {
	if u, err := user.Current(); err == nil && u.Username != "" {
		return u.Username
	}
	return strconv.Itoa(os.Getuid())
}

// ShareLicense lets the other OS accounts on this machine install with this account's license
func ShareLicense(token string) error {
	tmp, err := os.CreateTemp(SharedLicenseDir, "."+sharedLicensePrefix+"*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.WriteString(strings.TrimSpace(token)); err == nil {
		err = tmp.Chmod(0o644)
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	// renamed into place: the directory is world-writable, and a link planted at the path is replaced, never followed
	return os.Rename(tmp.Name(), filepath.Join(SharedLicenseDir, sharedLicensePrefix+osAccount()))
}

// sharedLicense is the newest license an account on this machine shared that can still be applied, with that account's name.
// The server checks the token's signature; here it only has to look like a license.
func sharedLicense() (token, account string) {
	paths, _ := filepath.Glob(filepath.Join(SharedLicenseDir, sharedLicensePrefix+"*"))
	var newest time.Time
	for _, path := range paths {
		st, err := os.Lstat(path)
		// regular files only: reading a planted pipe would block the install forever
		if err != nil || !st.Mode().IsRegular() || st.Size() > maxSharedLicenseBytes || !st.ModTime().After(newest) {
			continue
		}
		content, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		candidate := strings.TrimSpace(string(content))
		payload := DecodeLicenseToken(candidate)
		// past its apply window the server refuses it, which would fail an install that works without a license
		if payload.User.Email == "" || payload.applyWindowEnded() {
			continue
		}
		token, account, newest = candidate, strings.TrimPrefix(filepath.Base(path), sharedLicensePrefix), st.ModTime()
	}
	return token, account
}

// ResolveWithSaved falls back to a saved license when neither --license-token nor --license-file is given:
// this account's own unless it expired, else the newest one another account on this machine shared
func (f *LicenseFlag) ResolveWithSaved() {
	if f.HasLicense() {
		return
	}
	own := viper.GetString(savedLicenseKey)
	f.SavedExpired = DecodeLicenseToken(own).applyWindowEnded()
	if own != "" && !f.SavedExpired {
		f.LicenseToken = own
	} else {
		f.LicenseToken, f.SharedBy = sharedLicense()
	}
	f.Saved = f.LicenseToken != ""
}

// LogSharedSource says whose license is about to be applied, when another account shared it
func (f *LicenseFlag) LogSharedSource() {
	if f.SharedBy != "" {
		log.Infof("Using the Tensorleap license that OS account %s saved on this machine (%s)", f.SharedBy, DecodeLicenseToken(f.LicenseToken).User.Email)
	}
}
