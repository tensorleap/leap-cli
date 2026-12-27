package server

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	servercmd "github.com/tensorleap/helm-charts/cmd/server"
	"github.com/tensorleap/helm-charts/pkg/local"
	"github.com/tensorleap/helm-charts/pkg/server"
	"github.com/tensorleap/leap-cli/pkg/analytics"
)

const twoReleases = `# Release Notes - v1.6.131

## ⚠️ Action required on upgrade

No ticket in this release was marked as requiring action.

---

# Release Notes - v1.6.130

## ⚠️ Action required on upgrade

### [EN-11](https://jira.example/browse/EN-11): H5 model import removed

- Who: anyone who uploads models
- Do: before the upgrade, convert each H5 model to ONNX
`

type upgradeRun struct {
	out     string
	saved   string
	fetches int
	err     error
}

func runUpgradeWithStubs(t *testing.T, from, to string, notesErr error, keepFile string) upgradeRun {
	t.Helper()
	oldSend, oldVersion, oldInit, oldUpgrade, oldNotes, oldFetch := sendEvent, installedVersion, initDataDir, runUpgrade, ensureNotes, fetchReleaseNotes
	t.Cleanup(func() {
		sendEvent, installedVersion, initDataDir, runUpgrade, ensureNotes, fetchReleaseNotes = oldSend, oldVersion, oldInit, oldUpgrade, oldNotes, oldFetch
	})
	var run upgradeRun
	saved := filepath.Join(t.TempDir(), nextStepsFile)
	t.Setenv(local.DATA_DIR_ENV_NAME, filepath.Dir(saved))
	if keepFile != "" {
		if err := os.WriteFile(saved, []byte(keepFile), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ensureNotes = func() {}
	sendEvent = func(analytics.EventType, map[string]interface{}) {}
	initDataDir = func(context.Context, string) (bool, error) { return false, nil }
	upgraded := false
	installedVersion = func(context.Context) string {
		if upgraded {
			return to
		}
		return from
	}
	runUpgrade = func(*cobra.Command, *servercmd.UpgradeFlags) (*server.InstallationResult, error) {
		upgraded = true
		return &server.InstallationResult{}, nil
	}
	fetchReleaseNotes = func(context.Context) (string, error) {
		run.fetches++
		return twoReleases, notesErr
	}

	var out bytes.Buffer
	cmd := NewUpgradeCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--airgap", "/nonexistent/airgap.tar"})
	run.err = cmd.Execute()
	run.out = out.String()
	content, _ := os.ReadFile(saved)
	run.saved = string(content)
	return run
}

func TestUpgradePrintsAndSavesTheActionsOfTheReleasesItCrossed(t *testing.T) {
	run := runUpgradeWithStubs(t, "1.6.129", "1.6.131", nil, "")
	if run.err != nil {
		t.Fatal(run.err)
	}
	for _, want := range []string{
		"Action required on upgrade (1.6.129 to 1.6.131):",
		"v1.6.130: H5 model import removed",
		"Do: before the upgrade, convert each H5 model to ONNX",
	} {
		if !strings.Contains(run.out, want) {
			t.Errorf("output misses %q:\n%s", want, run.out)
		}
		if !strings.Contains(run.saved, want) {
			t.Errorf("%s misses %q:\n%s", nextStepsFile, want, run.saved)
		}
	}
	if strings.Contains(run.out, "Not checked") {
		t.Errorf("both releases were assessed:\n%s", run.out)
	}
}

func TestUpgradeSucceedsAndSaysSoWhenTheNotesCannotBeRead(t *testing.T) {
	run := runUpgradeWithStubs(t, "1.6.129", "1.6.131", errors.New("no route to host"), "")
	if run.err != nil {
		t.Fatalf("the upgrade itself worked: %v", run.err)
	}
	want := "Upgrade actions for 1.6.129 to 1.6.131 were not checked: the release notes could not be read."
	if !strings.Contains(run.out, want) || !strings.Contains(run.saved, want) {
		t.Fatalf("output:\n%s\nsaved:\n%s", run.out, run.saved)
	}
}

func TestUpgradeToTheSameVersionReadsNoNotesAndKeepsTheSavedSteps(t *testing.T) {
	run := runUpgradeWithStubs(t, "1.6.131", "1.6.131", nil, "Next, register\n")
	if run.err != nil || run.fetches != 0 || run.saved != "Next, register\n" || strings.Contains(run.out, "upgrade action") {
		t.Fatalf("err=%v fetches=%d saved=%q out=%q", run.err, run.fetches, run.saved, run.out)
	}
}
