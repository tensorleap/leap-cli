package auth

import (
	"github.com/spf13/cobra"
	"github.com/tensorleap/leap-cli/pkg/auth"
)

func NewLicenseCmd() *cobra.Command {
	licenseFlag := auth.NewLicenseFlag()

	cmd := &cobra.Command{
		Use:   "license",
		Short: "Set license",
		Long:  `Set license. With no flag, applies the license that leap mcp config saved on this machine.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			named := licenseFlag.HasLicense()
			licenseFlag.ResolveWithSaved()
			licenseFlag.LogSharedSource()
			var licenseToken, err = licenseFlag.PrepareLicenseToken()
			if err != nil {
				return err
			}

			ctx, err := auth.InitMaybeUnauthedContext(cmd.Context(), auth.KnownServerUrl())
			if err != nil {
				return err
			}

			if !named {
				return auth.SetSavedLicense(ctx, licenseToken)
			}
			return auth.SetLicense(ctx, licenseToken)
		},
	}

	licenseFlag.AddShortFlags(cmd)

	return cmd
}

func init() {
	RootCommand.AddCommand(NewLicenseCmd())
}
