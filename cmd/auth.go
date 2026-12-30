package cmd

import (
	"fmt"
	"io"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/spf13/cobra"
)

// tokenPath is where CLI session metadata and contexts are stored.
const tokenPath = "~/.config/optikk/config.json"

type authDoc struct {
	Status    string `json:"status"`
	Email     string `json:"email,omitempty"`
	TenantID  int64  `json:"tenant_id,omitempty"`
	API       string `json:"api,omitempty"`
	TokenPath string `json:"token_path,omitempty"`
}

type authAccountDoc struct {
	Context          string `json:"context"`
	Active           bool   `json:"active"`
	Email            string `json:"email,omitempty"`
	TenantID         int64  `json:"tenant_id,omitempty"`
	GRPCAddr         string `json:"grpc_addr"`
	Authenticated    bool   `json:"authenticated"`
	RefreshExpiresAt string `json:"refresh_expires_at,omitempty"`
}

func newAuthCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "auth",
		Short: "Authenticate with the Optikk API",
		Long:  "Manage browser and headless CLI authentication sessions.",
		Example: "  optikk auth login\n" +
			"  optikk auth login --no-launch-browser\n" +
			"  optikk auth list\n" +
			"  optikk auth switch prod\n" +
			"  optikk auth status\n" +
			"  optikk auth print-access-token\n" +
			"  optikk auth logout",
	}
	cmd.AddCommand(
		newAuthLoginCmd(app),
		newAuthListCmd(app),
		newAuthSwitchCmd(app),
		newAuthStatusCmd(app),
		newAuthPrintAccessTokenCmd(app),
		newAuthLogoutCmd(app),
		newAuthForgotPasswordCmd(app),
		newAuthResetPasswordCmd(app),
		newAuthChangePasswordCmd(app),
		newAuthVerifyEmailCmd(app),
		newAuthApproveDeviceCmd(app),
	)
	return cmd
}

func newAuthLoginCmd(app *App) *cobra.Command {
	var noLaunchBrowser bool
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in via device authorization",
		Long:  "Starts RFC 8628 device authorization over gRPC and streams approval completion.",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthLogin(cmd, app, noLaunchBrowser)
		},
	}
	addLoginFlags(cmd, &noLaunchBrowser)
	return cmd
}

func newAuthListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List cached CLI accounts and contexts",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			names, contexts, current, err := apiclient.ListContexts()
			if err != nil {
				return err
			}
			docs := make([]authAccountDoc, 0, len(names))
			for _, name := range names {
				c := contexts[name]
				docs = append(docs, authAccountDoc{
					Context:          name,
					Active:           name == current,
					Email:            c.Email,
					TenantID:         c.TenantID,
					GRPCAddr:         c.GRPCAddr,
					Authenticated:    hasSession(c),
					RefreshExpiresAt: c.RefreshExpiresAt,
				})
			}
			return writeResult(cmd, app, docs, func(w io.Writer) {
				if len(docs) == 0 {
					_, _ = fmt.Fprintln(w, "no accounts yet; run: optikk auth login")
					return
				}
				_, _ = fmt.Fprintf(w, "%-2s %-12s %-26s %-8s %-28s %s\n", "", "CONTEXT", "EMAIL", "TENANT", "GRPC_ADDR", "STATUS")
				for _, d := range docs {
					marker := ""
					if d.Active {
						marker = "*"
					}
					status := "signed out"
					if d.Authenticated {
						status = "active"
					}
					email := d.Email
					if email == "" {
						email = "-"
					}
					_, _ = fmt.Fprintf(w, "%-2s %-12s %-26s %-8d %-28s %s\n", marker, d.Context, email, d.TenantID, d.GRPCAddr, status)
				}
			})
		},
	}
}

func newAuthSwitchCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "switch <context>",
		Short: "Switch the active account context",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := apiclient.UseContext(args[0]); err != nil {
				return err
			}
			return writeResult(cmd, app, map[string]string{"status": "switched", "context": args[0]}, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "✓ Switched to context %q\n", args[0])
			})
		},
	}
}

func newAuthStatusCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show current authentication status",
		RunE: func(cmd *cobra.Command, _ []string) error {
			return writeResult(cmd, app, currentSession(app).doc(), func(w io.Writer) {
				printSession(w, app, "")
			})
		},
	}
}

func newAuthPrintAccessTokenCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "print-access-token",
		Short: "Print a valid (auto-refreshed) access token for the active context",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if app.Cfg.Token != "" {
				_, err := fmt.Fprintln(cmd.OutOrStdout(), app.Cfg.Token)
				return err
			}
			apiBase, err := app.API()
			if err != nil {
				return err
			}
			token, err := apiclient.EnsureAccessToken(cmd.Context(), apiBase)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), token)
			return err
		},
	}
}

func newAuthLogoutCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "logout",
		Aliases: []string{"revoke"},
		Short:   "Revoke the current CLI session and clear cached tokens",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, err := apiclient.CurrentContext()
			if err != nil {
				return err
			}
			revoked := true
			if ctx.RefreshToken != "" {
				apiBase, err := app.API()
				if err != nil {
					return err
				}
				client := apiclient.New(apiBase)
				defer func() { _ = client.Close() }()
				if err := client.RevokeCLIToken(cmd.Context(), ctx.RefreshToken); err != nil {
					revoked = false
					_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "warning: failed to revoke session on server: %v\n", err)
				}
			}
			if err := apiclient.ClearSession(); err != nil {
				return err
			}
			status, msg := "logged_out", "✓ Logged out (session revoked and cleared)"
			if !revoked {
				status, msg = "cleared_locally", "✓ Logged out (cleared locally; server revoke failed)"
			}
			return writeResult(cmd, app, authDoc{Status: status}, func(w io.Writer) {
				_, _ = fmt.Fprintln(w, msg)
			})
		},
	}
}

func hasSession(c apiclient.Context) bool {
	return c.Token != "" || c.RefreshToken != ""
}

func newAuthApproveDeviceCmd(app *App) *cobra.Command {
	var isDryRun bool
	cmd := &cobra.Command{Use: "approve-device <user-code>", Short: "Approve a pending device login", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if isDryRun {
			return dryRun(cmd, app, "AuthService.ApproveDevice", map[string]string{"userCode": args[0]})
		}
		client, err := adminClient(cmd, app)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		if err := client.ApproveDevice(cmd.Context(), args[0]); err != nil {
			return err
		}
		return writeResult(cmd, app, map[string]string{"status": "approved", "userCode": args[0]}, func(w io.Writer) { _, _ = fmt.Fprintln(w, "Device login approved.") })
	}}
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	return cmd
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
		defer func() { _ = client.Close() }()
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
		defer func() { _ = client.Close() }()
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
	var isDryRun bool
	cmd := &cobra.Command{Use: "change-password", Short: "Change the authenticated user's password", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if isDryRun {
			return dryRun(cmd, app, "AuthService.ChangePassword", map[string]bool{"currentPasswordSet": currentPassword != "", "newPasswordSet": newPassword != ""})
		}
		client, err := adminClient(cmd, app)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		if err := client.ChangePassword(cmd.Context(), currentPassword, newPassword); err != nil {
			return err
		}
		return writeResult(cmd, app, map[string]string{"status": "changed"}, func(w io.Writer) { _, _ = fmt.Fprintln(w, "Password changed successfully.") })
	}}
	cmd.Flags().StringVar(&currentPassword, "current-password", "", "current password (required)")
	cmd.Flags().StringVar(&newPassword, "new-password", "", "new password (required)")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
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
		defer func() { _ = client.Close() }()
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
