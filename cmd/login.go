package cmd

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/optikklabs/optikk/internal/apiclient"
	"github.com/optikklabs/optikk/internal/browser"
	"github.com/optikklabs/optikk/internal/endpoint"
	"github.com/optikklabs/optikk/internal/oauthloopback"
	"github.com/spf13/cobra"
)

const loopbackTimeout = 5 * time.Minute

func addLoginFlags(cmd *cobra.Command, noLaunchBrowser *bool, appURL *string) {
	cmd.Flags().BoolVar(noLaunchBrowser, "no-launch-browser", false, "use device-code flow instead of opening a local browser callback")
	cmd.Flags().StringVar(appURL, "app-url", "", "web app base URL for browser sign-in (default: "+endpoint.AppURL+")")
}

func newLoginCmd(app *App) *cobra.Command {
	var noLaunchBrowser bool
	var appURL string
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign in via your browser (alias for `optikk auth login`)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runAuthLogin(cmd, app, noLaunchBrowser, appURL)
		},
	}
	addLoginFlags(cmd, &noLaunchBrowser, &appURL)
	return cmd
}

func runAuthLogin(cmd *cobra.Command, app *App, noLaunchBrowser bool, appURL string) error {
	apiBase, err := app.API()
	if err != nil {
		return err
	}
	client := apiclient.New(apiBase)

	var session apiclient.CLISession
	if noLaunchBrowser || app.AgentMode {
		session, err = loginWithDeviceCode(cmd, app, client, apiBase)
	} else {
		if appURL == "" {
			appURL = endpoint.AppURL
		}
		session, err = loginWithLoopback(cmd, client, appURL)
	}
	if err != nil {
		return err
	}
	if err := apiclient.SaveSession(apiBase, session.ToUpdate()); err != nil {
		return err
	}

	doc := authDoc{
		Status:    "authenticated",
		Email:     session.User.Email,
		TenantID:  session.Tenant.ID,
		API:       apiBase,
		TokenPath: tokenPath,
	}
	if app.AgentMode {
		writeNDJSON(cmd.OutOrStdout(), doc)
		return nil
	}
	return writeResult(cmd, app, doc, func(w io.Writer) {
		_, _ = fmt.Fprintf(w, "\n✓ Signed in as %s (tenant %d)\n", session.User.Email, session.Tenant.ID)
		_, _ = fmt.Fprintf(w, "  Session cached at %s\n", tokenPath)
	})
}

func loginWithLoopback(cmd *cobra.Command, client *apiclient.Client, appURL string) (apiclient.CLISession, error) {
	pkce := oauthloopback.GeneratePKCE()
	state := oauthloopback.GenerateState()
	srv, err := oauthloopback.Start(state)
	if err != nil {
		return apiclient.CLISession{}, err
	}
	authURL := oauthloopback.AuthorizeURL(appURL, srv.RedirectURI, state, pkce.Challenge, apiclient.DeviceName())

	w := cmd.ErrOrStderr()
	_, _ = fmt.Fprintf(w, "Opening your browser to sign in:\n\n    %s\n\n", authURL)
	browser.Open(authURL)
	_, _ = fmt.Fprintln(w, "Waiting for approval…")

	ctx, cancel := context.WithTimeout(cmd.Context(), loopbackTimeout)
	defer cancel()

	code, err := srv.Wait(ctx)
	if err != nil {
		return apiclient.CLISession{}, err
	}
	return client.ExchangeCLICode(cmd.Context(), code, pkce.Verifier, srv.RedirectURI)
}

func loginWithDeviceCode(cmd *cobra.Command, app *App, client *apiclient.Client, apiBase string) (apiclient.CLISession, error) {
	code, err := client.StartDeviceAuth(cmd.Context(), apiclient.DeviceName())
	if err != nil {
		return apiclient.CLISession{}, fmt.Errorf("could not start login: %w\n\nIs the API running at %s?", err, apiBase)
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
		_, _ = fmt.Fprintf(w, "First, open this page in your browser:\n\n    %s\n\n", code.VerificationURIComplete)
		_, _ = fmt.Fprintf(w, "and confirm this code:\n\n    %s\n\n", code.UserCode)
		_, _ = fmt.Fprintln(w, "Waiting for approval…")
	}

	return pollDeviceToken(cmd.Context(), client, code)
}

func pollDeviceToken(ctx context.Context, client *apiclient.Client, code apiclient.DeviceCodeResult) (apiclient.CLISession, error) {
	interval := time.Duration(code.Interval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second
	}
	deadline := time.Now().Add(time.Duration(code.ExpiresIn) * time.Second)

	for {
		select {
		case <-ctx.Done():
			return apiclient.CLISession{}, ctx.Err()
		case <-time.After(interval):
		}
		if time.Now().After(deadline) {
			return apiclient.CLISession{}, fmt.Errorf("login timed out; run `optikk auth login` again")
		}

		res, err := client.PollDeviceToken(ctx, code.DeviceCode)
		if err != nil {
			return apiclient.CLISession{}, err
		}
		switch res.Status {
		case "complete":
			if res.Session == nil || res.Session.AccessToken == "" || res.Session.RefreshToken == "" {
				return apiclient.CLISession{}, fmt.Errorf("login completed without session tokens")
			}
			return *res.Session, nil
		case "access_denied":
			return apiclient.CLISession{}, oauthloopback.ErrAccessDenied
		case "slow_down":
			interval += 5 * time.Second
		case "expired_token":
			return apiclient.CLISession{}, fmt.Errorf("login code expired; run `optikk auth login` again")
		case "authorization_pending":
			// keep waiting
		default:
			return apiclient.CLISession{}, fmt.Errorf("unexpected device token status: %q", res.Status)
		}
	}
}
