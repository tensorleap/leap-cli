package server

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	servercmd "github.com/tensorleap/helm-charts/cmd/server"
	"github.com/tensorleap/helm-charts/pkg/local"
	"github.com/tensorleap/helm-charts/pkg/server"
	"github.com/tensorleap/leap-cli/pkg/analytics"
	"github.com/tensorleap/leap-cli/pkg/auth"
	"github.com/tensorleap/leap-cli/pkg/config"
	"github.com/tensorleap/leap-cli/pkg/log"
)

type sentEvent struct {
	Event analytics.EventType
	Props map[string]interface{}
}

// runs install or reinstall with every step that touches the machine replaced, and returns the events
// it sent and the token it would apply to the new server
func runWithStubs(t *testing.T, newCmd func() *cobra.Command, failAt string, args ...string) ([]sentEvent, string) {
	var events []sentEvent
	var applied string
	oldSend, oldVersion, oldInit, oldInstall, oldReinstall, oldApply, oldNotes := sendEvent, installedVersion, initDataDir, runInstall, runReinstall, applyLicense, ensureNotes
	t.Cleanup(func() {
		sendEvent, installedVersion, initDataDir, runInstall, runReinstall, applyLicense, ensureNotes = oldSend, oldVersion, oldInit, oldInstall, oldReinstall, oldApply, oldNotes
	})
	ensureNotes = func() {}
	t.Setenv(local.DATA_DIR_ENV_NAME, t.TempDir())
	sendEvent = func(e analytics.EventType, props map[string]interface{}) {
		events = append(events, sentEvent{e, props})
	}
	installedVersion = func(context.Context) string { return "" }
	initDataDir = func(_ context.Context, _ string) (bool, error) {
		if failAt == "init_data_dir" {
			return false, errors.New("data dir failed")
		}
		return false, nil
	}
	failRun := func() (*server.InstallationResult, error) {
		if failAt == "run" {
			return nil, errors.New("helm failed")
		}
		return &server.InstallationResult{}, nil
	}
	runInstall = func(*cobra.Command, *servercmd.InstallFlags) (*server.InstallationResult, error) { return failRun() }
	runReinstall = func(*cobra.Command, *servercmd.ReinstallFlags, bool) (*server.InstallationResult, error) {
		return failRun()
	}
	applyLicense = func(_ *cobra.Command, f *auth.LicenseFlag) error {
		if f.HasLicense() {
			applied, _ = f.PrepareLicenseToken()
			log.Info("License set successfully")
		}
		return nil
	}

	cmd := newCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	// --airgap skips the internet check; the file is never opened because the install itself is stubbed
	cmd.SetArgs(append([]string{"--airgap", "/nonexistent/airgap.tar", "--data-dir", "/tmp/tl-test"}, args...))
	err := cmd.Execute()
	if (err != nil) != (failAt != "") {
		t.Fatalf("failAt=%q, got err %v", failAt, err)
	}
	return events, applied
}

// no test in this package reads a license that a real account shared on this machine, or the host's install
func TestMain(m *testing.M) {
	shared, err := os.MkdirTemp("", "shared-licenses")
	if err != nil {
		panic(err)
	}
	auth.SharedLicenseDir = shared
	machineDataDirRecord = filepath.Join(shared, "absent-profile.sh") // never the host's own install
	_ = os.Unsetenv(local.DATA_DIR_ENV_NAME)
	code := m.Run()
	_ = os.RemoveAll(shared)
	os.Exit(code)
}

func isolateSharedLicenses(t *testing.T) {
	old := auth.SharedLicenseDir
	auth.SharedLicenseDir = t.TempDir()
	t.Cleanup(func() { auth.SharedLicenseDir = old })
}

func TestSavedLicenseSendsTheSameEventsAsTheFlags(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	isolateSharedLicenses(t)
	dir := t.TempDir()
	if err := config.InitConfig(filepath.Join(dir, "config.yaml")); err != nil {
		t.Fatal(err)
	}
	enc := base64.RawURLEncoding.EncodeToString
	token := enc([]byte(`{"alg":"RS256"}`)) + "." + enc([]byte(`{"activated":false,"user":{"email":"a@b.c"}}`)) + ".sig"
	file := filepath.Join(dir, "license.jwt")
	_ = os.WriteFile(file, []byte(token+"\n"), 0o600)

	commands := map[string]func() *cobra.Command{"install": NewInstallCmd, "reinstall": NewReinstallCmd}
	for name, newCmd := range commands {
		for _, failAt := range []string{"", "init_data_dir", "run"} {
			t.Run(fmt.Sprintf("%s/fail=%q", name, failAt), func(t *testing.T) {
				viper.Set("license.token", "")
				byToken, appliedToken := runWithStubs(t, newCmd, failAt, "--license-token", token)
				byFile, appliedFile := runWithStubs(t, newCmd, failAt, "--license-file", file)
				if err := auth.SaveLicense(token); err != nil {
					t.Fatal(err)
				}
				bySaved, appliedSaved := runWithStubs(t, newCmd, failAt)

				if len(byToken) < 2 {
					t.Fatalf("expected started and a result event, got %v", byToken)
				}
				for _, e := range byToken {
					if e.Props["email"] != "a@b.c" {
						t.Errorf("%s: email %v", e.Event, e.Props["email"])
					}
				}
				if !reflect.DeepEqual(byToken, byFile) || !reflect.DeepEqual(byToken, bySaved) {
					t.Fatalf("events differ:\n--license-token %v\n--license-file  %v\nsaved           %v", byToken, byFile, bySaved)
				}
				if strings.Contains(fmt.Sprint(bySaved), token) {
					t.Fatal("the token itself must never reach an event")
				}
				wantApplied := token
				if failAt != "" {
					wantApplied = ""
				}
				if appliedToken != wantApplied || appliedFile != wantApplied || appliedSaved != wantApplied {
					t.Fatalf("license applied after install: token=%v file=%v saved=%v", appliedToken != "", appliedFile != "", appliedSaved != "")
				}
				for i := range byToken {
					t.Logf("%-28s --license-token email=%v | saved email=%v", byToken[i].Event, byToken[i].Props["email"], bySaved[i].Props["email"])
				}
			})
		}
	}
}

func TestInstallWithoutALicenseSaysSoOnlyOnAFirstInstall(t *testing.T) {
	old := isFirstInstall
	t.Cleanup(func() { isFirstInstall = old })
	run := func(first bool) string {
		isFirstInstall = func(context.Context) bool { return first }
		var out strings.Builder
		cmd := &cobra.Command{}
		cmd.SetOut(&out)
		if err := handleLicenseAfterInstall(cmd, auth.NewLicenseFlag()); err != nil {
			t.Fatal(err)
		}
		return out.String()
	}
	if got := run(true); !strings.Contains(got, "installed without a license") || !strings.Contains(got, "leap auth license -t <token>") {
		t.Fatalf("a first install without a license should say how to apply one, got:\n%q", got)
	}
	if got := run(false); got != "" {
		t.Fatalf("a server that already has accounts needs no license hint, got:\n%q", got)
	}
}

func TestInstallUsesALicenseAnotherAccountShared(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	isolateSharedLicenses(t)
	enc := base64.RawURLEncoding.EncodeToString
	token := enc([]byte(`{"alg":"RS256"}`)) + "." + enc([]byte(`{"activated":false,"licenseType":"free","user":{"email":"a+b@c.d"}}`)) + ".sig"
	if err := auth.ShareLicense(token); err != nil {
		t.Fatal(err)
	}
	for name, newCmd := range map[string]func() *cobra.Command{"install": NewInstallCmd, "reinstall": NewReinstallCmd} {
		events, applied := runWithStubs(t, newCmd, "")
		if applied != token {
			t.Fatalf("%s: the shared license was not passed on to the new server, got %q", name, applied)
		}
		if len(events) == 0 || events[0].Props["email"] != "a+b@c.d" {
			t.Fatalf("%s: the started event should carry the license's email, got %v", name, events)
		}
	}
}

func TestASavedLicenseIsNotAppliedToAServerAlreadySetUp(t *testing.T) {
	old := isFirstInstall
	t.Cleanup(func() { isFirstInstall = old })
	isFirstInstall = func(context.Context) bool { return false }
	for name, save := range map[string]func(string) error{"own": auth.SaveLicense, "shared": auth.ShareLicense} {
		t.Run(name, func(t *testing.T) {
			viper.Reset()
			t.Cleanup(viper.Reset)
			isolateSharedLicenses(t)
			t.Setenv(local.DATA_DIR_ENV_NAME, t.TempDir())
			if err := config.InitConfig(filepath.Join(t.TempDir(), "config.yaml")); err != nil {
				t.Fatal(err)
			}
			if err := save(licenseToken(`{"user":{"email":"a@b.c"}}`)); err != nil {
				t.Fatal(err)
			}
			flag := auth.NewLicenseFlag()
			flag.ResolveWithSaved()
			if !flag.HasLicense() {
				t.Fatal("the saved license was not found")
			}
			var out strings.Builder
			cmd := &cobra.Command{}
			cmd.SetOut(&out)
			// returning before any request is the proof: the test has no server to apply a license to
			if err := handleLicenseAfterInstall(cmd, flag); err != nil {
				t.Fatal(err)
			}
			// the server already runs a license or reports none itself (whoami, push, UI), so advice here would only mislead
			if got := out.String(); got != "" {
				t.Fatalf("a server already set up should hear nothing about the saved license, got:\n%q", got)
			}
		})
	}
}

func licenseToken(payload string) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"RS256"}`)) + "." + enc([]byte(payload)) + ".sig"
}
