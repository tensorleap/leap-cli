package server

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tensorleap/helm-charts/pkg/local"
	"github.com/tensorleap/leap-cli/pkg/config"
	"github.com/tensorleap/leap-cli/pkg/hint"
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
