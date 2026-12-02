package server

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/tensorleap/helm-charts/pkg/local"
)

// machineDataDirRecord is the installer's login-shell drop-in. Every install and upgrade on Linux rewrites it as
// root with `export TL_DATA_DIR=<data dir>`, so it is the one record of the data dir that every local user can
// read. Only login shells source it; a non-login shell (cron, CI, an SSM command, an AI assistant's terminal) has
// to read it here. Tests point it elsewhere.
var machineDataDirRecord = "/etc/profile.d/tensorleap.sh"

const dataDirExportPrefix = "export " + local.DATA_DIR_ENV_NAME + "="

// machineRecordedDataDir is the data dir the last install wrote to machineDataDirRecord, or "" without one
func machineRecordedDataDir() string {
	f, err := os.Open(machineDataDirRecord)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, dataDirExportPrefix) {
			continue
		}
		return strings.Trim(strings.TrimPrefix(line, dataDirExportPrefix), `'"`)
	}
	return ""
}

// holdsInstall says whether dir is the data dir of an install: the installer keeps its parameters there
func holdsInstall(dir string) bool {
	if dir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(dir, local.MANIFEST_DIR_NAME, local.INSTALLATION_PARAMS_FILE_NAME))
	return err == nil
}

// installedDataDir is the data dir of this machine's install: the first of $TL_DATA_DIR, the machine record and
// the user's config that holds an install, or "" when none does. The user's config alone is not enough: each OS
// user has their own, so it is missing for a user who never ran leap and stale after another user moved the data
// dir, and acting on it then reported no install (`leap server info`) or built a new, empty one (`upgrade`).
func installedDataDir() string {
	for _, dir := range []string{os.Getenv(local.DATA_DIR_ENV_NAME), machineRecordedDataDir(), getConfigureDataDir()} {
		if holdsInstall(dir) {
			return dir
		}
	}
	return ""
}

// installedOrConfiguredDataDir is the data dir a command that acts on the install uses ahead of $TL_DATA_DIR:
// the install's, else the one saved in the user's config, else "" (then $TL_DATA_DIR, then the default, applies)
func installedOrConfiguredDataDir() string {
	if dir := installedDataDir(); dir != "" {
		return dir
	}
	return getConfigureDataDir()
}

// exportInstalledDataDir sets $TL_DATA_DIR to the install's data dir when the shell has none, so the installer
// package's commands (`leap server tools kubectl`, run, stop, ...) find the install from any shell. A
// $TL_DATA_DIR the user set is left alone: it is also how an install is moved to another dir.
func exportInstalledDataDir() {
	if os.Getenv(local.DATA_DIR_ENV_NAME) != "" {
		return
	}
	if dir := installedDataDir(); dir != "" {
		_ = os.Setenv(local.DATA_DIR_ENV_NAME, dir)
	}
}
