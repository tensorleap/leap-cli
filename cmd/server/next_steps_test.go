package server

import (
	"encoding/base64"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tensorleap/helm-charts/pkg/local"
	"github.com/tensorleap/leap-cli/pkg/config"
	"github.com/tensorleap/leap-cli/pkg/hint"
	"github.com/tensorleap/leap-cli/pkg/log"
)

func TestInstallKeepsItsClosingLinesForAnAssistantThatMissedThem(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	isolateSharedLicenses(t)
	if err := config.InitConfig(filepath.Join(t.TempDir(), "config.yaml")); err != nil {
		t.Fatal(err)
	}
	hint.SetAssistant("Codex")
	enc := base64.RawURLEncoding.EncodeToString
	token := enc([]byte(`{"alg":"RS256"}`)) + "." + enc([]byte(`{"activated":false,"user":{"email":"a@b.c"}}`)) + ".sig"

	var dataDir string
	runWithStubs(t, func() *cobra.Command {
		dataDir = os.Getenv(local.DATA_DIR_ENV_NAME)
		return NewInstallCmd()
	}, "", "--license-token", token)

	got, err := os.ReadFile(filepath.Join(dataDir, nextStepsFile))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"License set successfully", "Next, open Codex in the repo you want to integrate and ask:", "Write a Tensorleap integration for my model"} {
		if !strings.Contains(string(got), want) {
			t.Errorf("%s misses %q:\n%s", nextStepsFile, want, got)
		}
	}
}

func keepLine(t *testing.T, dataDir, line string) (warnings string) {
	t.Helper()
	t.Setenv(local.DATA_DIR_ENV_NAME, dataDir)
	var logged strings.Builder
	defer log.CopyMessagesTo(&logged)()
	cmd := &cobra.Command{}
	cmd.SetOut(io.Discard)
	err := keepNextSteps(cmd, func() error {
		_, err := fmt.Fprint(cmd.OutOrStdout(), line)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return logged.String()
}

func TestNextStepsReplaceAFileThisUserMayNotWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), nextStepsFile)
	if err := os.WriteFile(path, []byte("installed without a license\n"), 0o444); err != nil {
		t.Fatal(err)
	}
	warnings := keepLine(t, filepath.Dir(path), "No upgrade action is recorded\n")
	if got, _ := os.ReadFile(path); string(got) != "No upgrade action is recorded\n" || warnings != "" {
		t.Fatalf("saved %q, warnings %q", got, warnings)
	}
}

func TestNextStepsSayWhenTheyCannotBeSaved(t *testing.T) {
	dataDir := filepath.Join(t.TempDir(), "missing")
	want := "Could not update " + filepath.Join(dataDir, nextStepsFile)
	if got := keepLine(t, dataDir, "No upgrade action is recorded\n"); !strings.Contains(got, want) {
		t.Fatalf("want a warning with %q, got %q", want, got)
	}
}
