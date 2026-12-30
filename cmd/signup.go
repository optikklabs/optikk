package cmd

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/endpoint"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newSignupCmd(app *App) *cobra.Command {
	var si signupInput
	cmd := &cobra.Command{
		Use:   "signup",
		Short: "Create an Optikk account, tenant and ingest API key",
		Long: "Self-serve signup via AuthService.Signup over gRPC: creates your account and tenant,\n" +
			"prints the tenant's ingest API key, and stores the CLI session in the OS keyring\n" +
			"(with metadata at ~/.config/optikk/config.json).",
		Example: "  optikk signup\n  optikk signup --email founder@startup.dev --org startup --name Founder",
		RunE: func(cmd *cobra.Command, _ []string) error {
			apiBase, err := app.API()
			if err != nil {
				return err
			}
			client := apiclient.New(apiBase)
			defer func() { _ = client.Close() }()
			res, err := signupInteractive(cmd, client, apiBase, si, allowPrompt(cmd, app))
			if err != nil {
				return err
			}
			doc := newSignupDoc(res, apiBase)
			return writeResult(cmd, app, doc, func(w io.Writer) {
				if doc.Status == signupStatusPending {
					_, _ = fmt.Fprintf(w, "✓ %s\n", doc.Message)
					_, _ = fmt.Fprintf(w, "\nOnce verified, run `optikk login` to authenticate this device.\n")
					return
				}
				_, _ = fmt.Fprintf(w, "✓ Account created\n")
				_, _ = fmt.Fprintf(w, "  Tenant:    %s (id %d)\n", doc.Tenant.Name, doc.Tenant.ID)
				_, _ = fmt.Fprintf(w, "  API key: %s\n", doc.APIKey)
				_, _ = fmt.Fprintf(w, "  Session saved (%s)\n\n", tokenPath)
				printOTLPSnippet(w, doc.OTLP)
			})
		},
	}
	addSignupFlags(cmd, &si)
	return cmd
}

// addSignupFlags registers the account-creation flags shared by signup and
// onboard, so the two commands cannot drift apart.
func addSignupFlags(cmd *cobra.Command, si *signupInput) {
	cmd.Flags().StringVar(&si.Email, "email", "", "account email (prompted if omitted)")
	cmd.Flags().StringVar(&si.Password, "password", "", "account password (prompted if omitted)")
	cmd.Flags().StringVar(&si.Name, "name", "", "your full name (prompted if omitted)")
	cmd.Flags().StringVar(&si.Org, "org", "", "organization name, becomes your tenant (prompted if omitted)")
	cmd.Flags().BoolVar(&si.AcceptTerms, "accept-terms", false, "accept the Terms of Service and Privacy Policy (prompted if omitted)")
}

const (
	signupStatusCreated = "created"
	signupStatusPending = "verification_pending"
)

// signupDoc is the machine-readable signup result.
type signupDoc struct {
	Status      string      `json:"status"`
	Message     string      `json:"message,omitempty"`
	Next        string      `json:"next,omitempty"`
	Email       string      `json:"email,omitempty"`
	Tenant      *tenantInfo `json:"tenant,omitempty"`
	APIKey      string      `json:"api_key,omitempty"`
	TokenCached bool        `json:"token_cached,omitempty"`
	OTLP        *otlpInfo   `json:"otlp,omitempty"`
	DocsURL     string      `json:"docs_url,omitempty"`
}

type tenantInfo struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

// otlpInfo is the env pair a service needs to export telemetry to Optikk.
type otlpInfo struct {
	Endpoint string `json:"endpoint"`
	Headers  string `json:"headers"`
}

func newSignupDoc(res apiclient.SignupResult, apiBase string) signupDoc {
	if res.Message != "" {
		return signupDoc{Status: signupStatusPending, Message: res.Message, Next: "optikk login"}
	}
	return signupDoc{
		Status:      signupStatusCreated,
		Tenant:      &tenantInfo{ID: res.Tenant.ID, Name: res.Tenant.Name},
		APIKey:      res.APIKey,
		TokenCached: res.AccessToken != "",
		OTLP:        newOTLPInfo(apiBase, res.APIKey),
		DocsURL:     endpoint.DocsURL,
	}
}

func newOTLPInfo(apiBase, apiKey string) *otlpInfo {
	return &otlpInfo{
		Endpoint: otlpEndpoint(apiBase),
		Headers:  "x-api-key=" + apiKey,
	}
}

// printOTLPSnippet renders the copy-pasteable SDK env pair for humans.
func printOTLPSnippet(w io.Writer, o *otlpInfo) {
	_, _ = fmt.Fprintf(w, "Point your OpenTelemetry SDK at Optikk:\n")
	_, _ = fmt.Fprintf(w, "  OTEL_EXPORTER_OTLP_ENDPOINT=%s\n", o.Endpoint)
	_, _ = fmt.Fprintf(w, "  OTEL_EXPORTER_OTLP_HEADERS=%s\n", o.Headers)
}

// signupInput carries signup fields; empty account fields are prompted when
// prompting is allowed. Org is the organization name, which becomes the
// tenant name.
type signupInput struct {
	Email, Password, Name, Org string
	AcceptTerms                bool
}

// missingFlags lists the flags a non-interactive signup still needs.
func (si signupInput) missingFlags() []string {
	var missing []string
	if si.Email == "" {
		missing = append(missing, "--email")
	}
	if si.Password == "" {
		missing = append(missing, "--password")
	}
	if si.Name == "" {
		missing = append(missing, "--name")
	}
	if si.Org == "" {
		missing = append(missing, "--org")
	}
	if !si.AcceptTerms {
		missing = append(missing, "--accept-terms")
	}
	return missing
}

// allowPrompt reports whether this invocation may ask the user questions:
// never in agent mode, and never without a terminal on stdin.
func allowPrompt(cmd *cobra.Command, app *App) bool {
	return !app.AgentMode && stdinIsTerminal(cmd)
}

// stdinIsTerminal reports whether the command's input is an interactive TTY.
func stdinIsTerminal(cmd *cobra.Command) bool {
	f, ok := cmd.InOrStdin().(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}

// signupInteractive completes any missing fields (by prompting, when allowed),
// signs up, and caches the JWT.
func signupInteractive(cmd *cobra.Command, client *apiclient.Client, apiBase string, si signupInput, allowPrompt bool) (apiclient.SignupResult, error) {
	if !allowPrompt {
		if missing := si.missingFlags(); len(missing) > 0 {
			return apiclient.SignupResult{}, clierr.New(clierr.Usage,
				"missing required flags for non-interactive signup: "+strings.Join(missing, " "),
				"pass every flag (--accept-terms records the user's consent to https://optikk.in/terms), or run interactively in a terminal")
		}
	} else if err := promptSignupInput(cmd, &si); err != nil {
		return apiclient.SignupResult{}, err
	}

	res, err := client.Signup(cmd.Context(), apiclient.SignupRequest{
		Email: si.Email, Password: si.Password, Name: si.Name, TenantName: si.Org,
		AcceptedTerms: si.AcceptTerms,
	})
	if err != nil {
		return apiclient.SignupResult{}, fmt.Errorf("signup failed: %w", err)
	}
	if res.AccessToken != "" {
		if err := apiclient.SaveSession(apiBase, apiclient.SessionUpdate{
			AccessToken: res.AccessToken,
			Email:       si.Email,
			TenantID:    res.Tenant.ID,
		}); err != nil {
			return apiclient.SignupResult{}, err
		}
	}
	return res, nil
}

// promptSignupInput fills empty fields from the terminal.
func promptSignupInput(cmd *cobra.Command, si *signupInput) error {
	in := bufio.NewReader(cmd.InOrStdin())
	var err error
	if si.Email, err = promptIfEmpty(cmd, in, "Email", si.Email); err != nil {
		return err
	}
	if si.Name, err = promptIfEmpty(cmd, in, "Your name", si.Name); err != nil {
		return err
	}
	if si.Org, err = promptIfEmpty(cmd, in, "Organization", si.Org); err != nil {
		return err
	}
	if si.Password == "" {
		if si.Password, err = promptPassword(cmd, in); err != nil {
			return err
		}
	}
	return confirmTerms(cmd, in, si)
}

// confirmTerms requires the user to accept the Terms and Privacy Policy. The
// --accept-terms flag records consent non-interactively; otherwise we prompt.
func confirmTerms(cmd *cobra.Command, in *bufio.Reader, si *signupInput) error {
	if si.AcceptTerms {
		return nil
	}
	out := cmd.OutOrStdout()
	if _, err := fmt.Fprintf(out, "By continuing you agree to the Terms of Service (https://optikk.in/terms)\n"); err != nil {
		return fmt.Errorf("write terms prompt: %w", err)
	}
	if _, err := fmt.Fprintf(out, "and Privacy Policy (https://optikk.in/privacy).\n"); err != nil {
		return fmt.Errorf("write terms prompt: %w", err)
	}
	if _, err := fmt.Fprint(out, "Accept? [y/N]: "); err != nil {
		return fmt.Errorf("write confirmation prompt: %w", err)
	}
	line, err := in.ReadString('\n')
	if err != nil {
		return fmt.Errorf("read confirmation: %w", err)
	}
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		si.AcceptTerms = true
		return nil
	default:
		return fmt.Errorf("signup requires accepting the Terms of Service and Privacy Policy")
	}
}

// otlpEndpoint maps a gRPC target (host:port or grpcs://host:port) to the
// public OTLP/HTTP entrypoint (:4318), swapping a leading grpc label to ingest.
func otlpEndpoint(target string) string {
	if v := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"); v != "" {
		return v
	}
	raw := strings.TrimSpace(target)
	scheme := "https"
	hostport := raw
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil || u.Host == "" {
			return raw
		}
		hostport = u.Host
	}
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	if label, rest, found := strings.Cut(host, "."); found && label == "grpc" {
		host = "ingest." + rest
	}
	if host == "localhost" || host == "127.0.0.1" || host == "::1" {
		if !strings.Contains(raw, "://") {
			scheme = "http"
		}
	}
	return scheme + "://" + net.JoinHostPort(host, "4318")
}

// promptIfEmpty returns value, or reads one line from in after printing label.
func promptIfEmpty(cmd *cobra.Command, in *bufio.Reader, label, value string) (string, error) {
	if value != "" {
		return value, nil
	}
	if _, err := fmt.Fprintf(cmd.OutOrStdout(), "%s: ", label); err != nil {
		return "", fmt.Errorf("write %s prompt: %w", strings.ToLower(label), err)
	}
	line, err := in.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read %s: %w", strings.ToLower(label), err)
	}
	return strings.TrimSpace(line), nil
}

// promptPassword reads without echo on a TTY, falling back to line input.
func promptPassword(cmd *cobra.Command, in *bufio.Reader) (string, error) {
	if _, err := fmt.Fprint(cmd.OutOrStdout(), "Password (min 8 chars): "); err != nil {
		return "", fmt.Errorf("write password prompt: %w", err)
	}
	if f, ok := cmd.InOrStdin().(*os.File); ok && term.IsTerminal(int(f.Fd())) {
		b, err := term.ReadPassword(int(f.Fd()))
		_, writeErr := fmt.Fprintln(cmd.OutOrStdout())
		if err != nil {
			return "", fmt.Errorf("read password: %w", err)
		}
		if writeErr != nil {
			return "", fmt.Errorf("write password prompt: %w", writeErr)
		}
		return string(b), nil
	}
	line, err := in.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("read password: %w", err)
	}
	return strings.TrimSpace(line), nil
}
