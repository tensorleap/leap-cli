package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tensorleap/helm-charts/pkg/local"
)

// hostLayout builds a machine where ubuntu installed into installDir: the install's parameters there, and the
// installer's profile.d record pointing at it. It returns installDir and an old, empty dir for a stale config.
func hostLayout(t *testing.T) (installDir, oldDir string) {
	t.Helper()
	root := t.TempDir()
	installDir = filepath.Join(root, "data", "tensorleap")
	oldDir = filepath.Join(root, "var", "lib", "tensorleap", "standalone")
	if err := os.MkdirAll(filepath.Join(installDir, local.MANIFEST_DIR_NAME), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(installDir, local.MANIFEST_DIR_NAME, local.INSTALLATION_PARAMS_FILE_NAME), []byte("version: 1.6.114\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(oldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	record := filepath.Join(root, "tensorleap.sh")
	body := "export KUBECONFIG=" + filepath.Join(installDir, "manifests", "kubeconfig.yaml") + "\nexport TL_DATA_DIR=" + installDir + "\n"
	if err := os.WriteFile(record, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	useMachineRecord(t, record)
	return installDir, oldDir
}

func useMachineRecord(t *testing.T, path string) {
	t.Helper()
	prev := machineDataDirRecord
	machineDataDirRecord = path
	t.Cleanup(func() { machineDataDirRecord = prev })
}

func withConfigDataDir(t *testing.T, dir string) {
	t.Helper()
	prev := viper.GetString(DATA_DIR_CONFIG_PATH)
	viper.Set(DATA_DIR_CONFIG_PATH, dir)
	t.Cleanup(func() { viper.Set(DATA_DIR_CONFIG_PATH, prev) })
}

// ssm-user's non-login shell after ubuntu moved the data dir: no TL_DATA_DIR, and ssm-user's config still names
// the old dir. info and uninstall acted on the old dir; upgrade built a new, empty install there.
func TestNonLoginShellWithStaleConfigFindsTheMovedInstall(t *testing.T) {
	installDir, oldDir := hostLayout(t)
	t.Setenv(local.DATA_DIR_ENV_NAME, "")
	if got := runUninstallSeeingDataDir(t, oldDir); got != installDir {
		t.Fatalf("acts on %q, want the install in %q", got, installDir)
	}
	t.Setenv(local.DATA_DIR_ENV_NAME, "") // uninstall exported the dir it used; find it through the record again
	if got := configuredOrDefaultDataDir(); got != installDir {
		t.Fatalf("install and upgrade start from %q, want the install in %q", got, installDir)
	}
}

// A login shell has TL_DATA_DIR from profile.d. Since leap-cli#313 a stale config beat it, so `leap server info`
// found no install after a move.
func TestLoginShellTLDataDirBeatsAStaleConfig(t *testing.T) {
	installDir, oldDir := hostLayout(t)
	useMachineRecord(t, filepath.Join(t.TempDir(), "absent.sh"))
	t.Setenv(local.DATA_DIR_ENV_NAME, installDir)
	if got := runUninstallSeeingDataDir(t, oldDir); got != installDir {
		t.Fatalf("acts on %q, want TL_DATA_DIR's install %q", got, installDir)
	}
}

// `leap server tools kubectl` and the other installer commands read only TL_DATA_DIR
func TestExportInstalledDataDirFillsAnEmptyTLDataDirOnly(t *testing.T) {
	installDir, oldDir := hostLayout(t)
	withConfigDataDir(t, oldDir)

	t.Setenv(local.DATA_DIR_ENV_NAME, "")
	exportInstalledDataDir()
	if got := os.Getenv(local.DATA_DIR_ENV_NAME); got != installDir {
		t.Fatalf("TL_DATA_DIR = %q, want the install in %q", got, installDir)
	}

	// a TL_DATA_DIR the user set is how an install moves to a new dir: keep it
	t.Setenv(local.DATA_DIR_ENV_NAME, "/new/place")
	exportInstalledDataDir()
	if got := os.Getenv(local.DATA_DIR_ENV_NAME); got != "/new/place" {
		t.Fatalf("TL_DATA_DIR = %q, want the user's /new/place", got)
	}
	if got := configuredOrDefaultDataDir(); got != installDir {
		t.Fatalf("a move to TL_DATA_DIR starts from %q, want the install in %q", got, installDir)
	}
}

// The export changes TL_DATA_DIR for the whole process and its children, so only `leap server` commands get it
func TestOnlyServerCommandsExportTheDataDir(t *testing.T) {
	leap := &cobra.Command{Use: "leap"}
	leap.AddCommand(&cobra.Command{Use: "mcp", Run: func(*cobra.Command, []string) {}})
	leap.AddCommand(RootCommand)
	t.Cleanup(func() { leap.RemoveCommand(RootCommand) })

	for args, want := range map[string]bool{"server tools kubectl get nodes": true, "server info": true, "server": true, "mcp": false} {
		if got := runsServerCommand(strings.Fields(args)); got != want {
			t.Errorf("leap %s exports the data dir: %v, want %v", args, got, want)
		}
	}
}
