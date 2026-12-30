package cmd

import (
	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/optikklabs/optikk/v2/internal/config"
	"github.com/optikklabs/optikk/v2/internal/endpoint"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/spf13/cobra"
)

type App struct {
	Cfg config.Config

	APIBase    string
	apiBaseErr error

	AgentMode bool
	ColorMode string
	Fields    []string
}

// API returns the resolved TLS gRPC target, deferred from load so repair
// commands like `config set-context` still run when a saved context is invalid.
func (a *App) API() (string, error) {
	if a.apiBaseErr != nil {
		return "", a.apiBaseErr
	}
	return a.APIBase, nil
}

type rootFlags struct {
	configFile string
	verbose    bool
	grpcAddr   string
	tenantID   int64
	output     string
	colorMode  string
	fields     []string
	agentMode  bool
}

func newRootCmd(app *App) *cobra.Command {
	f := &rootFlags{}

	root := &cobra.Command{
		Use:   "optikk",
		Short: "Query the Optikk observability stack over gRPC",
		Long:  "Query traces, logs, metrics, errors, infra, dashboards, monitors, and LLM telemetry from the terminal.",
		Example: `  optikk auth login
  optikk traces search --query "service:api" --from 1h
  optikk logs tail --query "severity_text:ERROR"
  optikk metrics list --from 1h
  optikk dashboards list
  optikk monitors watch`,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			return app.load(cmd, f)
		},
	}

	pf := root.PersistentFlags()
	pf.StringVar(&f.configFile, "config", "", "config file (default: ~/.config/optikk/config or ~/.optikk/config)")
	pf.BoolVarP(&f.verbose, "verbose", "v", false, "verbose output")
	pf.StringVar(&f.grpcAddr, "grpc-addr", "", "query gRPC TLS address (OPTIKK_GRPC_ADDR, default "+endpoint.GRPCAddr+")")
	pf.Int64Var(&f.tenantID, "tenant-id", 0, "tenant context for x-tenant-id metadata (OPTIKK_TENANT_ID)")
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
		newUsersCmd(app),
	)
	root.AddCommand(newLinkCmds()...)

	wireUsageErrors(root)
	return root
}

func (a *App) load(cmd *cobra.Command, f *rootFlags) error {
	cfg, err := config.Load(f.configFile)
	if err != nil {
		return err
	}
	if cmd.Flags().Changed("verbose") {
		cfg.Verbose = f.verbose
	}
	if cmd.Flags().Changed("grpc-addr") {
		cfg.GRPCAddr = f.grpcAddr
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

	var contextAddr string
	if ctx, err := apiclient.CurrentContext(); err == nil {
		contextAddr = ctx.GRPCAddr
		if cfg.TenantID == 0 {
			cfg.TenantID = ctx.TenantID
		}
	}
	a.APIBase, a.apiBaseErr = endpoint.Resolve(cfg.GRPCAddr, contextAddr)
	a.Cfg = cfg
	return nil
}
