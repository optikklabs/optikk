package cmd

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/spf13/cobra"
)

func newWhoamiCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "whoami",
		Short:   "Show who you are signed in as",
		Long:    "Prints the account, tenant, and API the current session belongs to.",
		Args:    cobra.NoArgs,
		Aliases: []string{"me"},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return writeResult(cmd, app, currentSession(app).doc(), func(w io.Writer) {
				printSession(w, app, "")
			})
		},
	}
}

// firstLine reduces a multi-line error to its headline. The long form, with
// its remediation steps, belongs in a command that fails — not squeezed into
// a field of a status report.
func firstLine(err error) string {
	line, _, _ := strings.Cut(err.Error(), "\n")
	return line
}

// session is the resolved identity behind the current invocation.
type session struct {
	Authenticated    bool
	Source           string
	APIBase          string
	Email            string
	TenantID         int64
	Expiry           time.Time
	RefreshExpiresAt string
	HasRefresh       bool
}

// currentSession resolves the active session without contacting the API.
func currentSession(app *App) session {
	s := session{APIBase: app.APIBase, TenantID: app.Cfg.TenantID}
	if _, err := app.API(); err != nil {
		s.APIBase = fmt.Sprintf("(unusable — %s)", firstLine(err))
	}

	token := app.Cfg.Token
	s.Source = "OPTIKK_TOKEN"
	if token == "" {
		ctx, err := apiclient.CurrentContext()
		if err != nil || !hasSession(ctx) {
			return s
		}
		token = ctx.Token
		s.Source = tokenPath
		s.Email = ctx.Email
		s.RefreshExpiresAt = ctx.RefreshExpiresAt
		s.HasRefresh = ctx.RefreshToken != ""
		if ctx.TenantID > 0 && s.TenantID == 0 {
			s.TenantID = ctx.TenantID
		}
	}

	s.Authenticated = true
	claims := apiclient.DecodeJWTClaims(token)
	if s.Email == "" {
		s.Email, _ = claims["email"].(string)
	}
	if exp, ok := claims["exp"].(float64); ok && exp > 0 {
		s.Expiry = time.Unix(int64(exp), 0)
	}
	return s
}

// Expired reports whether the cached access token's expiry has passed.
func (s session) Expired() bool {
	return !s.Expiry.IsZero() && time.Now().After(s.Expiry)
}

// sessionDoc is the machine-readable session shape shared by whoami,
// auth status, and status.
type sessionDoc struct {
	Authenticated    bool   `json:"authenticated"`
	Source           string `json:"source,omitempty"`
	API              string `json:"api"`
	Email            string `json:"email,omitempty"`
	TenantID         int64  `json:"tenant_id,omitempty"`
	ExpiresAt        string `json:"expires_at,omitempty"`
	RefreshExpiresAt string `json:"refresh_expires_at,omitempty"`
	Expired          bool   `json:"expired"`
}

func (s session) doc() sessionDoc {
	d := sessionDoc{
		Authenticated:    s.Authenticated,
		API:              s.APIBase,
		Email:            s.Email,
		TenantID:         s.TenantID,
		RefreshExpiresAt: s.RefreshExpiresAt,
		Expired:          s.Expired(),
	}
	if s.Authenticated {
		d.Source = s.Source
	}
	if !s.Expiry.IsZero() {
		d.ExpiresAt = s.Expiry.Format(time.RFC3339)
	}
	return d
}

// printSession renders the shared identity block used by `whoami`, `status`,
// and `auth status`, so the three never drift apart.
func printSession(w io.Writer, app *App, indent string) {
	s := currentSession(app)
	if !s.Authenticated {
		_, _ = fmt.Fprintf(w, "%s✗ Not authenticated\n", indent)
		_, _ = fmt.Fprintf(w, "%s  Run: optikk auth login\n", indent)
		return
	}

	_, _ = fmt.Fprintf(w, "%s✓ Authenticated\n", indent)
	_, _ = fmt.Fprintf(w, "%s  Source:  %s\n", indent, s.Source)
	_, _ = fmt.Fprintf(w, "%s  API:     %s\n", indent, s.APIBase)
	if s.Email != "" {
		_, _ = fmt.Fprintf(w, "%s  Email:   %s\n", indent, s.Email)
	}
	if s.TenantID > 0 {
		_, _ = fmt.Fprintf(w, "%s  Tenant:  %d\n", indent, s.TenantID)
	}
	if !s.Expiry.IsZero() {
		suffix := ""
		if s.Expired() && !s.HasRefresh {
			suffix = " (EXPIRED — run: optikk auth login)"
		} else if s.Expired() {
			suffix = " (will auto-refresh)"
		}
		_, _ = fmt.Fprintf(w, "%s  Access:  %s%s\n", indent, s.Expiry.Format(time.RFC3339), suffix)
	}
	if s.RefreshExpiresAt != "" {
		_, _ = fmt.Fprintf(w, "%s  Refresh: %s\n", indent, s.RefreshExpiresAt)
	}
}
