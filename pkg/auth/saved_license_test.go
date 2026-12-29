package auth

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/spf13/viper"
	"github.com/tensorleap/leap-cli/pkg/api"
	"github.com/tensorleap/leap-cli/pkg/config"
)

func testToken(payload string) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"RS256"}`)) + "." + enc([]byte(payload)) + ".sig"
}

func initTestConfig(t *testing.T) string {
	viper.Reset()
	t.Cleanup(viper.Reset)
	oldShared := SharedLicenseDir
	SharedLicenseDir = t.TempDir()
	t.Cleanup(func() { SharedLicenseDir = oldShared })
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := config.InitConfig(path); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLicenseEmailRejectsTokensWithoutAnEmail(t *testing.T) {
	for name, token := range map[string]string{
		"garbage":  "not-a-token",
		"no email": testToken(`{"activated":false,"user":{}}`),
		"not json": testToken(`nope`),
	} {
		if _, err := LicenseEmail(token); err != ErrInvalidLicense {
			t.Errorf("%s: got %v", name, err)
		}
	}
	if email, err := LicenseEmail(" " + testToken(`{"activated":false,"user":{"email":"a@b.c"}}`) + "\n"); err != nil || email != "a@b.c" {
		t.Fatalf("got %q %v", email, err)
	}
}

func TestSavedLicenseIsPrivateAndUsedOnlyWithoutAFlag(t *testing.T) {
	path := initTestConfig(t)
	saved := testToken(`{"activated":false,"user":{"email":"a@b.c"}}`)
	if err := SaveLicense(saved); err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
		t.Fatalf("config mode %v, want 0600", st.Mode().Perm())
	}

	// a later leap run reads it back from the file
	viper.Reset()
	if err := config.InitConfig(path); err != nil {
		t.Fatal(err)
	}
	f := NewLicenseFlag()
	f.ResolveWithSaved()
	if got, err := f.PrepareLicenseToken(); err != nil || got != saved {
		t.Fatalf("saved token not resolved: %q %v", got, err)
	}

	explicit := &LicenseFlag{LicenseToken: "explicit"}
	explicit.ResolveWithSaved()
	fromFile := &LicenseFlag{FilePath: "/some/license"}
	fromFile.ResolveWithSaved()
	if explicit.LicenseToken != "explicit" || fromFile.LicenseToken != "" {
		t.Fatalf("a flag must win over the saved license: %+v %+v", explicit, fromFile)
	}

	viper.Reset()
	none := NewLicenseFlag()
	none.ResolveWithSaved()
	if none.HasLicense() {
		t.Fatal("nothing saved, so no license")
	}
}

// a second OS account is a leap config of its own that sees the same shared directory
func asAnotherAccount(t *testing.T) {
	viper.Reset()
	if err := config.InitConfig(filepath.Join(t.TempDir(), "config.yaml")); err != nil {
		t.Fatal(err)
	}
}

func TestALicenseSavedByOneAccountIsUsedByAnother(t *testing.T) {
	initTestConfig(t)
	saved := testToken(`{"activated":false,"user":{"email":"a@b.c"}}`)
	if err := SaveLicense(saved); err != nil {
		t.Fatal(err)
	}
	if err := ShareLicense(saved + "\n"); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(SharedLicenseDir, sharedLicensePrefix+osAccount())
	if st, err := os.Stat(shared); err != nil || st.Mode().Perm() != 0o644 {
		t.Fatalf("other accounts must be able to read %s: %v %v", shared, st, err)
	}

	asAnotherAccount(t)
	other := NewLicenseFlag()
	other.ResolveWithSaved()
	if other.LicenseToken != saved || other.SharedBy != osAccount() {
		t.Fatalf("the other account should get the shared license and its owner, got %+v", other)
	}

	// a newer signup on the same machine is the one being installed now
	newer := testToken(`{"activated":false,"user":{"email":"new@b.c"}}`)
	newerPath := filepath.Join(SharedLicenseDir, sharedLicensePrefix+"bob")
	if err := os.WriteFile(newerPath, []byte(newer), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newerPath, time.Now(), time.Now().Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	newest := NewLicenseFlag()
	newest.ResolveWithSaved()
	if newest.LicenseToken != newer || newest.SharedBy != "bob" {
		t.Fatalf("the newest shared license should win, got %+v", newest)
	}

	own := testToken(`{"activated":false,"user":{"email":"own@b.c"}}`)
	if err := SaveLicense(own); err != nil {
		t.Fatal(err)
	}
	mine := NewLicenseFlag()
	mine.ResolveWithSaved()
	if mine.LicenseToken != own || mine.SharedBy != "" {
		t.Fatalf("an account's own license must win over a shared one, got %+v", mine)
	}
}

func TestSharedLicensesThatCannotBeAppliedAreIgnored(t *testing.T) {
	initTestConfig(t)
	valid := testToken(`{"activated":false,"user":{"email":"a@b.c"}}`)
	elsewhere := filepath.Join(t.TempDir(), "license")
	if err := os.WriteFile(elsewhere, []byte(valid), 0o644); err != nil {
		t.Fatal(err)
	}
	write := func(account, content string) {
		if err := os.WriteFile(filepath.Join(SharedLicenseDir, sharedLicensePrefix+account), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("garbage", "not-a-token")
	write("expired", testToken(fmt.Sprintf(`{"exp":%d,"user":{"email":"old@b.c"}}`, time.Now().Add(-time.Minute).Unix())))
	write("huge", valid+string(make([]byte, maxSharedLicenseBytes)))
	if err := os.Symlink(elsewhere, filepath.Join(SharedLicenseDir, sharedLicensePrefix+"link")); err != nil {
		t.Fatal(err)
	}
	f := NewLicenseFlag()
	f.ResolveWithSaved()
	if f.HasLicense() {
		t.Fatalf("none of these is a license another account shared, got %+v", f)
	}

	write("fresh", testToken(fmt.Sprintf(`{"exp":%d,"user":{"email":"a@b.c"}}`, time.Now().Add(time.Hour).Unix())))
	f.ResolveWithSaved()
	if f.SharedBy != "fresh" {
		t.Fatalf("a license inside its apply window should be used, got %+v", f)
	}
}

func TestAnExpiredSavedLicenseIsSkipped(t *testing.T) {
	initTestConfig(t)
	if err := SaveLicense(testToken(fmt.Sprintf(`{"exp":%d,"user":{"email":"old@b.c"}}`, time.Now().Add(-time.Minute).Unix()))); err != nil {
		t.Fatal(err)
	}
	f := NewLicenseFlag()
	f.ResolveWithSaved()
	if _, err := f.PrepareLicenseToken(); f.HasLicense() || err != ErrSavedLicenseExpired {
		t.Fatalf("an expired license should be skipped and named as expired, got %+v %v", f, err)
	}

	fresh := testToken(`{"user":{"email":"a@b.c"}}`)
	if err := ShareLicense(fresh); err != nil {
		t.Fatal(err)
	}
	f = NewLicenseFlag()
	f.ResolveWithSaved()
	if f.LicenseToken != fresh {
		t.Fatalf("a shared license that can be applied should replace the expired one, got %+v", f)
	}
}

func TestSharingReplacesALinkPlantedAtItsPath(t *testing.T) {
	initTestConfig(t)
	victim := filepath.Join(t.TempDir(), "victim")
	if err := os.WriteFile(victim, []byte("keep me"), 0o600); err != nil {
		t.Fatal(err)
	}
	shared := filepath.Join(SharedLicenseDir, sharedLicensePrefix+osAccount())
	if err := os.Symlink(victim, shared); err != nil {
		t.Fatal(err)
	}
	token := testToken(`{"user":{"email":"a@b.c"}}`)
	if err := ShareLicense(token); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(victim); string(got) != "keep me" {
		t.Fatalf("sharing wrote through the link: %q", got)
	}
	if st, err := os.Lstat(shared); err != nil || !st.Mode().IsRegular() {
		t.Fatalf("the link should have been replaced by the license file: %v %v", st, err)
	}
	if left, _ := filepath.Glob(filepath.Join(SharedLicenseDir, ".*")); len(left) != 0 {
		t.Fatalf("temporary files left behind: %v", left)
	}
}

func TestWithNoTerminalAndNoKnownServerTheLocalOneIsUsed(t *testing.T) {
	initTestConfig(t)
	old := stdinIsTerminal
	stdinIsTerminal = func() bool { return false }
	t.Cleanup(func() { stdinIsTerminal = old })
	// before: this asked for the URL, which an assistant's shell cannot answer
	ctx, err := InitMaybeUnauthedContext(api.CreateAuthenticatedContext(context.Background(), "", ""), "")
	if err != nil {
		t.Fatal(err)
	}
	if url, _ := api.GetAuthFromContext(ctx); url != "http://localhost:4589/api/v2" {
		t.Fatalf("got %q", url)
	}
}
