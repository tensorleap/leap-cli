package server

import (
	"fmt"
	"os"
	"time"

	"context"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	servercmd "github.com/tensorleap/helm-charts/cmd/server"
	"github.com/tensorleap/helm-charts/pkg/local"
	"github.com/tensorleap/helm-charts/pkg/server"
	"github.com/tensorleap/helm-charts/pkg/server/manifest"
	"github.com/tensorleap/leap-cli/pkg/analytics"
	"github.com/tensorleap/leap-cli/pkg/api"
	"github.com/tensorleap/leap-cli/pkg/auth"
	"github.com/tensorleap/leap-cli/pkg/cli"
	"github.com/tensorleap/leap-cli/pkg/config"
	"github.com/tensorleap/leap-cli/pkg/log"
	"github.com/tensorleap/leap-cli/pkg/tensorleapapi"
	"github.com/tensorleap/leap-cli/pkg/version"
)

const DATA_DIR_CONFIG_PATH = "data_dir"

var ErrUnsupportedManifestVersion = fmt.Errorf(
	`unsupported manifest version. Please update your CLI.
Run the following command to upgrade:
%s`, cli.UpgradeCmd)

var ErrCliUpgradeRequired = fmt.Errorf(
	`please update your CLI to install latest version.
Run the following command to upgrade:
%s`, cli.UpgradeCmd)

var ErrOldManifest = fmt.Errorf(
	`you can't install this old manifest with this CLI. Try to use an newer version`,
)

func mapInstallationErr(err error) error {
	if err == manifest.ErrUnsupportedManifestVersion {
		return ErrUnsupportedManifestVersion
	}
	if err == server.ErrCliUpgradeRequired {
		return ErrCliUpgradeRequired
	}
	if err == server.ErrOldManifest {
		return ErrOldManifest
	}
	return err
}

func getConfigureDataDir() string {
	dataDir := viper.GetString(DATA_DIR_CONFIG_PATH)
	return dataDir
}

// configuredOrDefaultDataDir is where the install is now: the data dir that holds it, else the one saved in the
// CLI config, else the default install location (config deleted, another local user, an install made under
// another account)
func configuredOrDefaultDataDir() string {
	if dir := installedOrConfiguredDataDir(); dir != "" {
		return dir
	}
	return local.DEFAULT_DATA_DIR
}

// tests replace these to run install and reinstall without touching the machine or sending events
var (
	sendEvent        = analytics.SendEvent
	initDataDir      = initLocalDataDir
	runInstall       = servercmd.RunInstallCmd
	runReinstall     = servercmd.RunReinstallCmd
	runUpgrade       = servercmd.RunUpgradeCmd
	runUninstall     = servercmd.RunUninstallCmd
	applyLicense     = handleLicenseAfterInstall
	installedVersion = getServerVersionSafe
	ensureNotes      = ensureInstallNotes
)

// serverURL is where the install serves Tensorleap; the default address when the installer didn't say
func serverURL(res *server.InstallationResult) string {
	if res != nil && res.ServerURL != "" {
		return res.ServerURL
	}
	return fmt.Sprintf("http://localhost:%v", server.DefaultHttpPort)
}

func initLocalDataDir(ctx context.Context, flag string) (bool, error) {
	configureDir := getConfigureDataDir()
	previousDir := configuredOrDefaultDataDir()
	err := local.SetDataDir(previousDir, flag)
	if err != nil {
		return false, err
	}
	currentDir := local.GetServerDataDir()

	isTransfer, err := server.TransferData(ctx)
	if err != nil {
		return false, err
	}
	if isTransfer || configureDir != currentDir {
		log.Infof("Saving data-dir (%s) to config", currentDir)
		viper.Set(DATA_DIR_CONFIG_PATH, currentDir)
		return isTransfer, config.Save()
	} else {
		log.Infof("Using data-dir: %s", currentDir)
	}
	return false, nil
}

func recommendCliUpgradeMessage() {
	currentVersion := version.CliVersion
	latestVersion, err := version.GetLatestVersion()
	if err != nil {
		log.Warnf("Failed to get latest version: %v", err)
		return
	}
	if currentVersion != latestVersion {
		log.Warnf("Your CLI version is %s, but the latest version is %s. Please upgrade your CLI. \n leap cli upgrade -s | bash", currentVersion, latestVersion)
	} else {
		log.Infof("Your CLI version is %s, which is the latest version.", currentVersion)
	}
}

func checkInternetAvailability(isAirGapInstallation bool) bool {
	internetShouldBeAvailable := !isAirGapInstallation
	if internetShouldBeAvailable {
		internetShouldBeAvailable = hasInternet()
		if !internetShouldBeAvailable {
			log.Warnf("No internet connection found, it may cause some issues during installation")
		}
	}
	return internetShouldBeAvailable
}

func hasInternet() bool {
	client := api.NewDefaultClient()
	client.Timeout = 3 * time.Second
	resp, err := client.Get("https://www.google.com/generate_204")
	if err != nil {
		return false
	}
	_ = resp.Body.Close()
	return resp.StatusCode == 204
}

// getServerVersionSafe attempts to get the current installed Helm chart version.
// Returns an empty string if the version cannot be determined (e.g. no cluster running).
func getServerVersionSafe(ctx context.Context) string {
	v, err := server.GetCurrentInsalledHelmChartVersion(ctx)
	if err != nil {
		return ""
	}
	return v
}

// logCurrentServerVersion fetches the installed Helm chart version, logs it
// under the given label so users can verify which server they're operating on
// before/after an install or upgrade, and stashes it on the analytics package
// so it is included in subsequent Mixpanel events. No-op when no installation
// is found (e.g. fresh install).
func logCurrentServerVersion(ctx context.Context, label string) string {
	v := installedVersion(ctx)
	if v == "" {
		return ""
	}
	log.Infof("%s: %s", label, v)
	analytics.ServerVersion = v
	return v
}

// A token applied before the first account exists registers its owner as the admin, so it comes before "register"
const noLicenseHint = `
Tensorleap was installed without a license.
Without one you can push into one project, and an evaluation cannot start.
Before you register, apply your license token:
    leap auth license -t <token>
No token? Get one at https://www.tensorleap.ai/get-started/
`

// isFirstInstall is true when the server just installed has no account yet; tests replace it.
// A server with accounts was set up earlier, so installing over it again says nothing about a license.
var isFirstInstall = func(ctx context.Context) bool {
	serverCtx, err := installedServerContext(ctx)
	if err != nil {
		return false
	}
	status, _, err := api.ApiClient.GetAuthStatus(serverCtx).Execute()
	return err == nil && status.Status == tensorleapapi.AUTHSTATUS_NO_USERS
}

func installedServerContext(ctx context.Context) (context.Context, error) {
	installationParams, err := server.LoadInstallationParamsFromPrevious()
	if err != nil {
		return nil, err
	}
	baseUrl, err := api.NormalizeAPIUrl(installationParams.CalcUrl())
	if err != nil {
		return nil, err
	}
	return api.CreateAuthenticatedContext(ctx, "", baseUrl), nil
}

func handleLicenseAfterInstall(cmd *cobra.Command, licenseFlag *auth.LicenseFlag) error {
	if !licenseFlag.HasLicense() {
		if isFirstInstall(cmd.Context()) {
			if licenseFlag.SavedExpired {
				log.Warn("The Tensorleap license saved on this machine has expired, so it was not applied.")
			}
			fmt.Fprint(cmd.OutOrStdout(), noLicenseHint)
		}
		return nil
	}
	// A saved license is meant for a server nobody has set up yet; on a running one it would replace the license in use
	if licenseFlag.Saved && !isFirstInstall(cmd.Context()) {
		return nil
	}
	licenseFlag.LogSharedSource()
	ctx, err := installedServerContext(cmd.Context())
	if err != nil {
		return err
	}
	licenseToken, err := licenseFlag.PrepareLicenseToken()
	if err != nil {
		return err
	}
	return auth.SetLicense(ctx, licenseToken)
}

func licenseTokenEmail(licenseFlag *auth.LicenseFlag) string {
	if !licenseFlag.HasLicense() {
		return ""
	}
	token, err := licenseFlag.PrepareLicenseToken()
	if err != nil {
		return ""
	}
	return auth.DecodeLicenseToken(token).User.Email
}

func sendServerEvent(event analytics.EventType, props map[string]interface{}, email string) {
	if email != "" {
		props["email"] = email
	}
	sendEvent(event, props)
}

// helm-charts (pkg/local/reexec_unix.go) sets sharedGroupReexecEnv=1 when it re-runs the whole
// command under `sg tensorleap`, the first time it adds the user to that group
const sharedGroupReexecEnv = "TL_SHARED_GROUP_REEXEC"

// sendStartedEvent counts a start once: the run that re-executed under sg already sent it
func sendStartedEvent(event analytics.EventType, props map[string]interface{}, email string) {
	if os.Getenv(sharedGroupReexecEnv) == "1" {
		return
	}
	sendServerEvent(event, props, email)
}
