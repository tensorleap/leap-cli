package server

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"

	"github.com/tensorleap/helm-charts/pkg/local"
	"github.com/tensorleap/leap-cli/pkg/log"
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
		value := strings.TrimPrefix(line, dataDirExportPrefix)
		if end := strings.IndexAny(value, " \t#"); end >= 0 {
			value = value[:end] // a trailing comment a person added
		}
		return strings.Trim(value, `'"`)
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
	found := ""
	for _, dir := range []string{os.Getenv(local.DATA_DIR_ENV_NAME), machineRecordedDataDir(), getConfigureDataDir()} {
		if !holdsInstall(dir) || dir == found {
			continue
		}
		if found == "" {
			found = dir
			continue
		}
		warnTwoInstallsOnce(found, dir)
		break
	}
	return found
}

var warnedTwoInstalls bool

// warnTwoInstallsOnce names both dirs when a second one also holds an install. A data-dir move that had to copy
// and then could not delete the source leaves one behind, and the order above can then pick the stale copy.
func warnTwoInstallsOnce(used, other string) {
	if warnedTwoInstalls {
		return
	}
	warnedTwoInstalls = true
	log.Warnf("Both %s and %s hold a Tensorleap install; using %s. If the server's data is in %s, run with %s=%s",
		used, other, used, other, local.DATA_DIR_ENV_NAME, other)
}

// installedOrConfiguredDataDir is the data dir a command that acts on the install uses ahead of $TL_DATA_DIR:
// the install's, else the one saved in the user's config, else "" (then $TL_DATA_DIR, then the default, applies)
func installedOrConfiguredDataDir() string {
	if dir := installedDataDir(); dir != "" {
		return dir
	}
	return getConfigureDataDir()
}

// runsServerCommand says whether args (the command line after `leap`) run `leap server` or one of its subcommands
func runsServerCommand(args []string) bool {
	cmd, _, err := RootCommand.Root().Find(args)
	if err != nil {
		return false
	}
	for ; cmd != nil; cmd = cmd.Parent() {
		if cmd == RootCommand {
			return true
		}
	}
	return false
}

// exportInstalledDataDirForServerCommands runs before every leap command, `leap server tools kubectl` included,
// whose own pre-run hook replaces the server command's, and exports the data dir only for `leap server` commands
func exportInstalledDataDirForServerCommands() {
	if runsServerCommand(os.Args[1:]) {
		exportInstalledDataDir()
	}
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
