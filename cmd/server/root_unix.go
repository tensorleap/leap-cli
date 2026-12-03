//go:build !windows
// +build !windows

package server

import (
	"github.com/spf13/cobra"
	"github.com/tensorleap/helm-charts/cmd/server"
	serverpkg "github.com/tensorleap/helm-charts/pkg/server"
)

func init() {
	serverpkg.SetInitDataDirFunc(initDataDir)
	cobra.OnInitialize(exportInstalledDataDirForServerCommands)
	RootCommand.PersistentFlags().BoolVar(&showInfo, "info", false, "Show server info")
	RootCommand.AddCommand(NewPrepareCmd())
	RootCommand.AddCommand(NewInstallCmd())
	RootCommand.AddCommand(NewUpgradeCmd())
	RootCommand.AddCommand(NewReinstallCmd())
	RootCommand.AddCommand(NewUninstallCmd())
	RootCommand.AddCommand(NewInfoCmd())
	RootCommand.AddCommand(server.NewRunCmd())
	RootCommand.AddCommand(server.NewStopCmd())
	RootCommand.AddCommand(server.NewToolCmd())
	RootCommand.AddCommand(server.NewResetPasswordCmd())
}
