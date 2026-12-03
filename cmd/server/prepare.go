//go:build !windows

package server

import (
	"github.com/spf13/cobra"
	"github.com/tensorleap/helm-charts/pkg/local"
	"github.com/tensorleap/leap-cli/pkg/log"
)

func NewPrepareCmd() *cobra.Command {
	var dataDir string
	cmd := &cobra.Command{
		Use:   "prepare",
		Short: "Do the one-time setup that needs root, so later installs and upgrades need no sudo",
		Long: `Do the one-time setup that needs root, so later installs and upgrades need no sudo: create the tensorleap group
with every local user in it, create the data dir, and set up the login-shell profile. Run it with sudo once per machine;
install.sh runs it when it installs the CLI with sudo on Linux.`,
		Example: "  sudo leap server prepare",
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := local.SetDataDir(local.DEFAULT_DATA_DIR, dataDir); err != nil {
				return err
			}
			if err := local.InitStandaloneDir(); err != nil {
				return err
			}
			ensureDataDirOwner()
			if err := local.WriteShellProfile(); err != nil {
				return err
			}
			log.Infof("Ready: leap server install needs no sudo on this machine (data dir %s)", local.GetServerDataDir())
			return nil
		},
	}
	cmd.Flags().StringVarP(&dataDir, "data-dir", "d", "", "Directory the install will use, by default "+local.DEFAULT_DATA_DIR)
	return cmd
}
