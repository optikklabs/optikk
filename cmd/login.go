package cmd

import (
	"fmt"
	"io"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/optikklabs/optikk/v2/internal/browser"
	"github.com/spf13/cobra"
)

func addLoginFlags(cmd *cobra.Command, noLaunchBrowser *bool) {
	cmd.Flags().BoolVar(noLaunchBrowser, "no-launch-browser", false, "print the verification URL without opening a browser")
}

func newLoginCmd(app *App) *cobra.Command {
	var noLaunchBrowser bool
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in via device authorization (alias for `optikk auth login`)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthLogin(cmd, app, noLaunchBrowser)
		},
	}
	addLoginFlags(cmd, &noLaunchBrowser)
	return cmd
}

func runAuthLogin(cmd *cobra.Command, app *App, noLaunchBrowser bool) error {
	target, err := app.API()
	if err != nil {
		return err
	}
	client := apiclient.New(target)
	defer func() { _ = client.Close() }()

	code, err := client.StartDeviceAuth(cmd.Context(), apiclient.DeviceName())
	if err != nil {
		return fmt.Errorf("could not start login: %w\n\nIs the gRPC server running at %s?", err, target)
	}

	w := cmd.OutOrStdout()
	if app.AgentMode {
		writeNDJSON(w, map[string]any{
			"status":          "approval_pending",
			"verificationURL": code.VerificationURIComplete,
			"userCode":        code.UserCode,
			"expiresIn":       code.ExpiresIn,
		})
	} else {
		_, _ = fmt.Fprintf(w, "Open this page in your browser:\n\n    %s\n\n", code.VerificationURIComplete)
		_, _ = fmt.Fprintf(w, "and confirm this code:\n\n    %s\n\n", code.UserCode)
		if !noLaunchBrowser {
			browser.Open(code.VerificationURIComplete)
		}
		_, _ = fmt.Fprintln(w, "Waiting for approval…")
	}

	session, err := client.WatchDeviceAuth(cmd.Context(), code.DeviceCode)
	if err != nil {
		return err
	}
	if err := apiclient.SaveSession(target, session.ToUpdate()); err != nil {
		return err
	}

	doc := authDoc{
		Status:    "authenticated",
		Email:     session.User.Email,
		TenantID:  session.Tenant.ID,
		API:       target,
		TokenPath: tokenPath,
	}
	if app.AgentMode {
		writeNDJSON(w, doc)
		return nil
	}
	return writeResult(cmd, app, doc, func(out io.Writer) {
		_, _ = fmt.Fprintf(out, "\n✓ Signed in as %s (tenant %d)\n", session.User.Email, session.Tenant.ID)
		_, _ = fmt.Fprintf(out, "  Session cached at %s\n", tokenPath)
	})
}
