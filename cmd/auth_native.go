package cmd

import (
	"fmt"
	"io"

	"github.com/optikklabs/optikk/internal/apiclient"
	"github.com/spf13/cobra"
)

func newAuthNativeCommands(app *App) []*cobra.Command {
	return []*cobra.Command{
		newAuthForgotPasswordCmd(app),
		newAuthResetPasswordCmd(app),
		newAuthChangePasswordCmd(app),
		newAuthVerifyEmailCmd(app),
		newAuthApproveDeviceCmd(app),
	}
}

func newAuthApproveDeviceCmd(app *App) *cobra.Command {
	return &cobra.Command{Use: "approve-device <user-code>", Short: "Approve a pending device login", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		client, err := adminClient(cmd, app)
		if err != nil {
			return err
		}
		if err := client.ApproveDevice(cmd.Context(), args[0]); err != nil {
			return err
		}
		return writeResult(cmd, app, map[string]string{"status": "approved", "userCode": args[0]}, func(w io.Writer) { _, _ = fmt.Fprintln(w, "Device login approved.") })
	}}
}

func publicAPIClient(app *App) (*apiclient.Client, string, error) {
	apiBase, err := app.API()
	if err != nil {
		return nil, "", err
	}
	return apiclient.New(apiBase), apiBase, nil
}

func newAuthForgotPasswordCmd(app *App) *cobra.Command {
	var email string
	cmd := &cobra.Command{Use: "forgot-password", Short: "Request a password-reset email", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, _, err := publicAPIClient(app)
		if err != nil {
			return err
		}
		if err := client.ForgotPassword(cmd.Context(), email); err != nil {
			return err
		}
		return writeResult(cmd, app, map[string]string{"status": "requested"}, func(w io.Writer) { _, _ = fmt.Fprintln(w, "Password reset requested; check your email.") })
	}}
	cmd.Flags().StringVar(&email, "email", "", "account email (required)")
	_ = cmd.MarkFlagRequired("email")
	return cmd
}

func newAuthResetPasswordCmd(app *App) *cobra.Command {
	var token, password string
	cmd := &cobra.Command{Use: "reset-password", Short: "Reset a password using an emailed token", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, _, err := publicAPIClient(app)
		if err != nil {
			return err
		}
		if err := client.ResetPassword(cmd.Context(), token, password); err != nil {
			return err
		}
		return writeResult(cmd, app, map[string]string{"status": "reset"}, func(w io.Writer) { _, _ = fmt.Fprintln(w, "Password reset successfully.") })
	}}
	cmd.Flags().StringVar(&token, "token", "", "password-reset token (required)")
	cmd.Flags().StringVar(&password, "password", "", "new password (required)")
	_ = cmd.MarkFlagRequired("token")
	_ = cmd.MarkFlagRequired("password")
	return cmd
}

func newAuthChangePasswordCmd(app *App) *cobra.Command {
	var currentPassword, newPassword string
	cmd := &cobra.Command{Use: "change-password", Short: "Change the authenticated user's password", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, err := adminClient(cmd, app)
		if err != nil {
			return err
		}
		if err := client.ChangePassword(cmd.Context(), currentPassword, newPassword); err != nil {
			return err
		}
		return writeResult(cmd, app, map[string]string{"status": "changed"}, func(w io.Writer) { _, _ = fmt.Fprintln(w, "Password changed successfully.") })
	}}
	cmd.Flags().StringVar(&currentPassword, "current-password", "", "current password (required)")
	cmd.Flags().StringVar(&newPassword, "new-password", "", "new password (required)")
	_ = cmd.MarkFlagRequired("current-password")
	_ = cmd.MarkFlagRequired("new-password")
	return cmd
}

func newAuthVerifyEmailCmd(app *App) *cobra.Command {
	var token string
	cmd := &cobra.Command{Use: "verify-email", Short: "Verify a signup email address", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, apiBase, err := publicAPIClient(app)
		if err != nil {
			return err
		}
		result, err := client.VerifyEmail(cmd.Context(), token)
		if err != nil {
			return err
		}
		if result.AccessToken != "" {
			if err := apiclient.SaveSession(apiBase, apiclient.SessionUpdate{AccessToken: result.AccessToken}); err != nil {
				return err
			}
		}
		return writeResult(cmd, app, result, func(w io.Writer) { _, _ = fmt.Fprintln(w, "Email verified successfully.") })
	}}
	cmd.Flags().StringVar(&token, "token", "", "email-verification token (required)")
	_ = cmd.MarkFlagRequired("token")
	return cmd
}
