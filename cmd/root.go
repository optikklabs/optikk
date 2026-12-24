// Package cmd wires the optikk CLI commands onto a shared App context.
package cmd

import (
	"github.com/optikklabs/optikk/internal/apiclient"
	"github.com/optikklabs/optikk/internal/config"
	"github.com/optikklabs/optikk/internal/endpoint"
	"github.com/optikklabs/optikk/internal/output"
	"github.com/spf13/cobra"
)

// App is the shared context injected into every command. Commands depend on
// this, not on globals, so new commands and targets slot in without edits.
type App struct {
	Cfg config.Config

	// APIBase is the resolved, validated HTTPS API URL, and apiBaseErr the
	// reason it could not be resolved. Precedence is applied exactly once per
	// invocation, in load; commands reach it through API().
	APIBase    string
	apiBaseErr error

	// Data-CLI state (populated from persistent flags).
	AgentMode bool
	ColorMode string
	Fields    []string
}

// API returns the API base URL, or the reason it is unusable.
//
// Resolution failures surface here rather than in load so that a bad saved
// context does not brick the very commands needed to repair it: `optikk config
// set-context`, `version`, and `update` never call this.
func (a *App) API() (string, error) {
	if a.apiBaseErr != nil {
		return "", a.apiBaseErr
	}
	return a.APIBase, nil
}

// persistent flag values, resolved into App.Cfg in PersistentPreRunE.
type rootFlags struct {
	configFile string
	verbose    bool

	// Data-CLI flags.
	apiURL    string
	tenantID  int64
	output    string
	colorMode string
	fields    []string
	agentMode bool
}

// NewRootCmd builds the root command and registers every subcommand.
func NewRootCmd() *cobra.Command {
	return newRootCmd(&App{})
}

// newRootCmd wires the command tree onto a caller-owned App, so Execute can
// read the resolved agent mode when rendering errors.
func newRootCmd(app *App) *cobra.Command {
	f := &rootFlags{}

	root := &cobra.Command{
		Use:   "optikk",
		Short: "Query the Optikk observability stack",
		Long:  "optikk provides Datadog Pup-style data commands for traces, logs, metrics, dashboards, and monitors.",
		Example: `  # Data commands (Datadog Pup-style)
  optikk auth login
  optikk traces search --query "service:api" --from 1h
  optikk logs search --query "severity_text:ERROR" --from 15m
  optikk metrics list --from 1h
  optikk dashboards list
  optikk monitors list --status triggered`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return app.load(cmd, f)
		},
	}

	pf := root.PersistentFlags()
	pf.StringVar(&f.configFile, "config", "", "config file (default: ~/.config/optikk/config or ~/.optikk/config)")
	pf.BoolVarP(&f.verbose, "verbose", "v", false, "verbose output")

	// Data-CLI persistent flags (Datadog Pup-style).
	pf.StringVar(&f.apiURL, "api-url", "", "query API base URL, https only (OPTIKK_API_URL, default "+endpoint.APIURL+")")
	pf.Int64Var(&f.tenantID, "tenant-id", 0, "tenant context for X-Tenant-Id header (OPTIKK_TENANT_ID)")
	pf.StringVarP(&f.output, "output", "o", "", "output format: table|json|yaml (auto-detected from TTY)")
	pf.StringVar(&f.colorMode, "color", output.ColorAuto, "color output: auto|always|never (respects NO_COLOR, FORCE_COLOR, TERM=dumb)")
	pf.StringSliceVar(&f.fields, "fields", nil, "comma-separated JSON/YAML fields to include (supports dot paths)")
	pf.BoolVar(&f.agentMode, "agent", false, "agent mode: JSON output, no prompts (OPTIKK_AGENT)")

	root.AddCommand(
		newConfigCmd(app),
		newCompletionCmd(root),
		newVersionCmd(app),
		newUpdateCmd(app),
		newStatusCmd(app),
		newWhoamiCmd(app),
		newOpenCmd(app),
	)
	root.AddCommand(newLinkCmds()...)

	// Data commands (Datadog Pup-style).
	root.AddCommand(
		newAuthCmd(app),
		newLoginCmd(app),
		newSignupCmd(app),
		newOnboardCmd(app),
		newKeysCmd(app),
		newVerifyCmd(app),
		newIngestionCmd(app),
		newTracesCmd(app),
		newErrorsCmd(app),
		newLogsCmd(app),
		newMetricsCmd(app),
		newServicesCmd(app),
		newInfraCmd(app),
		newDeploymentsCmd(app),
		newLLMCmd(app),
		newSaturationCmd(app),
		newDashboardsCmd(app),
		newMonitorsCmd(app),
		newNotificationsCmd(app),
		newAgentCmd(app),
		newUsersCmd(app), // Re-parented from tenant member
	)

	wireUsageErrors(root)
	return root
}

// load merges config file, env, and flags into app.Cfg.
func (a *App) load(cmd *cobra.Command, f *rootFlags) error {
	cfg, err := config.Load(f.configFile)
	if err != nil {
		return err
	}

	// Flags override file/env only when explicitly set.
	if cmd.Flags().Changed("verbose") {
		cfg.Verbose = f.verbose
	}
	if cmd.Flags().Changed("api-url") {
		cfg.ApiURL = f.apiURL
	}
	if cmd.Flags().Changed("tenant-id") {
		cfg.TenantID = f.tenantID
	}
	if cmd.Flags().Changed("output") {
		cfg.Output = f.output
	}
	if err := output.ValidateColorMode(f.colorMode); err != nil {
		return err
	}
	a.ColorMode = f.colorMode
	a.Fields = f.fields
	a.AgentMode = f.agentMode || cfg.AgentMode

	// Resolve the API base once: flag/env → active context → hosted default.
	// A missing or unreadable context is not fatal; it just means no override.
	var contextURL string
	if ctx, err := apiclient.CurrentContext(); err == nil {
		contextURL = ctx.APIURL
		if cfg.TenantID == 0 {
			cfg.TenantID = ctx.TenantID
		}
	}
	a.APIBase, a.apiBaseErr = endpoint.Resolve(cfg.ApiURL, contextURL)
	a.Cfg = cfg
	return nil
}
