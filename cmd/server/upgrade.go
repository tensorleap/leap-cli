package server

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/tensorleap/helm-charts/cmd/server"
	"github.com/tensorleap/leap-cli/pkg/analytics"
	"github.com/tensorleap/leap-cli/pkg/version"
)

func NewUpgradeCmd() *cobra.Command {
	flags := &server.UpgradeFlags{}
	var nonInteractive bool

	cmd := &cobra.Command{
		Use:   "upgrade",
		Short: server.UpgradeCmdDescription,
		Long:  server.UpgradeCmdDescription,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Set non-interactive mode via environment variable
			// This signals to helm-charts to use defaults and skip prompts
			if nonInteractive {
				_ = os.Setenv("TL_USE_DEFAULT_OPTION", "true")
			}

			previousVersion := logCurrentServerVersion(cmd.Context(), "Current server version")

			startProperties := map[string]interface{}{
				"cli_version":    version.CliVersion,
				"tag":            flags.Tag,
				"local":          flags.Local,
				"airgap_install": len(flags.AirGapInstallationFilePath) > 0,
			}
			isInternetAvailable := checkInternetAvailability(len(flags.AirGapInstallationFilePath) > 0)

			sendStartedEvent(analytics.EventServerUpgradeStarted, startProperties, "")

			_, err := initDataDir(cmd.Context(), "")
			if err != nil {
				failProperties := map[string]interface{}{
					"cli_version": version.CliVersion,
					"tag":         flags.Tag,
					"error":       err.Error(),
					"stage":       "init_data_dir",
				}
				sendEvent(analytics.EventServerUpgradeFailed, failProperties)
				return err
			}
			_, err = runUpgrade(cmd, flags)
			ensureNotes()
			if err != nil {
				// Track upgrade failed
				failProperties := map[string]interface{}{
					"cli_version": version.CliVersion,
					"tag":         flags.Tag,
					"error":       err.Error(),
					"stage":       "run_upgrade_cmd",
				}
				sendEvent(analytics.EventServerUpgradeFailed, failProperties)
				return mapInstallationErr(err)
			}

			newVersion := logCurrentServerVersion(cmd.Context(), "Installed server version")

			successProperties := map[string]interface{}{
				"cli_version":    version.CliVersion,
				"tag":            flags.Tag,
				"local":          flags.Local,
				"airgap_install": len(flags.AirGapInstallationFilePath) > 0,
			}

			sendEvent(analytics.EventServerUpgradeSuccess, successProperties)
			if isInternetAvailable {
				recommendCliUpgradeMessage()
			}

			actions := upgradeActions(cmd.Context(), previousVersion, newVersion)
			if actions == "" {
				return nil
			}
			return keepNextSteps(cmd, func() error {
				_, err := fmt.Fprint(cmd.OutOrStdout(), "\n"+actions)
				return err
			})
		},
	}

	flags.SetFlags(cmd)
	cmd.Flags().BoolVarP(&nonInteractive, "yes", "y", false, "Run in non-interactive mode (skip prompts)")

	return cmd
}
