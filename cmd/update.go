package cmd

import (
	"fmt"
	"io"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/spf13/cobra"
)

const ExitCodeUpdateAvailable = 10

type SilentExitError struct{ Code int }

func (e SilentExitError) Error() string { return fmt.Sprintf("exit status %d", e.Code) }

func newUpdateCmd(app *App) *cobra.Command {
	var check bool
	cmd := &cobra.Command{
		Use:   "update",
		Short: "Check for newer optikk releases and show upgrade commands",
		Long: "Checks the latest CLI version via MetaService.GetLatestCLIVersion over gRPC.\n" +
			"Upgrades are installed via Homebrew, install.sh, or go install.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			st := checkVersion(cmd, app)
			if st.Error != "" {
				return fmt.Errorf("check latest version: %s", st.Error)
			}
			if !st.UpdateAvailable {
				return writeResult(cmd, app, st, func(io.Writer) {
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "optikk %s is up to date.\n", st.Current)
				})
			}
			if err := writeResult(cmd, app, st, func(io.Writer) {
				errOut := cmd.ErrOrStderr()
				_, _ = fmt.Fprintf(errOut, "Update available: %s → %s\n", st.Current, st.Latest)
				_, _ = fmt.Fprintf(errOut, "  brew upgrade optikklabs/tap/optikk\n")
				_, _ = fmt.Fprintf(errOut, "  curl -fsSL https://optikk.in/install.sh | sh\n")
				_, _ = fmt.Fprintf(errOut, "  go install github.com/optikklabs/optikk/v2@%s\n", st.Latest)
			}); err != nil {
				return err
			}
			if check {
				return SilentExitError{Code: ExitCodeUpdateAvailable}
			}
			return nil
		},
	}
	cmd.Flags().BoolVar(&check, "check", false, "exit 10 when a newer release is available")
	return cmd
}

func checkVersion(cmd *cobra.Command, app *App) versionStatus {
	st := versionStatus{Current: version, DevBuild: version == "0.1.0-dev"}
	target, err := app.API()
	if err != nil {
		st.Error = err.Error()
		return st
	}
	info, err := apiclient.LatestCLIVersion(cmd.Context(), target)
	if err != nil {
		st.Error = err.Error()
		return st
	}
	st.Latest = info.LatestVersion
	st.UpdateAvailable = info.LatestVersion != "" && info.LatestVersion != version && !st.DevBuild
	return st
}
