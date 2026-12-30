package cmd

import (
	"fmt"
	"time"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/clitime"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newServicesCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "services",
		Short: "Inspect the service fleet and dependency topology",
		Long:  "Inspect RED metrics, dependency topology, and error groups.",
	}
	cmd.AddCommand(
		newServicesListCmd(app),
		newServicesTopologyCmd(app),
		newServicesErrorsCmd(app),
		newServicesSummaryCmd(app),
		newServicesTopEndpointsCmd(app),
		newServiceFleetOverviewCmd(app),
		newServiceSeriesCmd(app, "request-rate", "Show request rate over time", "request-rate", false),
		newServiceSeriesCmd(app, "request-error-rate", "Show request and error rate over time", "request-and-error-rate", false),
		newServiceSeriesCmd(app, "status-timeseries", "Show HTTP status classes over time", "status-timeseries", false),
		newServiceSeriesCmd(app, "latency-timeseries", "Show latency percentiles over time", "latency-percentiles-timeseries", false),
		newServiceSeriesCmd(app, "endpoint-timeseries", "Show RED metrics by endpoint", "red-by-endpoint", true),
		newServiceSeriesCmd(app, "saturation-timeseries", "Show service saturation over time", "saturation-timeseries", false),
		newServiceTopDBQueriesCmd(app),
		newServiceOperationBaselineCmd(app),
	)
	return cmd
}

func newServicesListCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List RED metrics for every service in the fleet",
		Example: `  optikk services list --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			startMs, endMs, err := clitime.ParseRange(from, to, time.Now())
			if err != nil {
				return err
			}
			rows, err := client.ListFleetServices(cmd.Context(), startMs, endMs)
			if err != nil {
				return err
			}
			headers := []string{"SERVICE", "REQUESTS", "ERRORS", "P50 ms", "P95 ms", "P99 ms"}
			return output.WriteItems(out, headers, rows, func(s queryclient.ServiceREDMetric) []string {
				return []string{
					s.ServiceName,
					fmt.Sprintf("%d", s.RequestCount),
					fmt.Sprintf("%d", s.ErrorCount),
					formatOptional("%.1f", s.P50Ms),
					formatOptional("%.1f", s.P95Ms),
					formatOptional("%.1f", s.P99Ms),
				}
			})
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newServicesTopologyCmd(app *App) *cobra.Command {
	var from, to, service string
	cmd := &cobra.Command{
		Use:     "topology",
		Short:   "Show the service dependency graph",
		Example: `  optikk services topology --service api --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			startMs, endMs, err := clitime.ParseRange(from, to, time.Now())
			if err != nil {
				return err
			}
			resp, err := client.GetTopology(cmd.Context(), startMs, endMs, service)
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "focus the graph on one service")
	return cmd
}

func newServicesErrorsCmd(app *App) *cobra.Command {
	var from, to, service, cursor string
	var limit int
	cmd := &cobra.Command{
		Use:     "errors",
		Short:   "List aggregated error groups",
		Example: `  optikk services errors --service api --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			startMs, endMs, err := clitime.ParseRange(from, to, time.Now())
			if err != nil {
				return err
			}
			resp, err := client.ListErrorGroups(cmd.Context(), startMs, endMs, service, limit, cursor)
			if err != nil {
				return err
			}
			headers := []string{"SERVICE", "OPERATION", "STATUS", "MESSAGE", "COUNT", "SAMPLE TRACE"}
			return writePage(out, headers, resp, func(g queryclient.ErrorGroup) []string {
				msg := g.StatusMessage
				if len(msg) > 60 {
					msg = msg[:57] + "..."
				}
				return []string{
					g.ServiceName,
					g.OperationName,
					formatOptional("%d", g.HTTPStatus),
					msg,
					fmt.Sprintf("%d", g.ErrorCount),
					g.SampleTraceID,
				}
			})
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&cursor, "cursor", "", "Continue from pageInfo.nextCursor")
	cmd.Flags().StringVar(&service, "service", "", "filter to one service")
	cmd.Flags().IntVar(&limit, "limit", 20, "max groups")
	return cmd
}

func newServicesSummaryCmd(app *App) *cobra.Command {
	var from, to, service string
	cmd := &cobra.Command{
		Use:     "summary",
		Short:   "Show the RED summary for one service",
		Example: `  optikk services summary --service api --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if service == "" {
				return clierr.New(clierr.Usage, "--service is required", "run: optikk services summary --help")
			}
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			resp, err := client.ServiceSeries(cmd.Context(), "summary", startMs, endMs, []string{service})
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "service name (required)")
	return cmd
}

func newServicesTopEndpointsCmd(app *App) *cobra.Command {
	var from, to, service, cursor string
	var limit int
	cmd := &cobra.Command{
		Use:     "top-endpoints",
		Short:   "Show the busiest endpoints across the fleet or one service",
		Example: `  optikk services top-endpoints --service api --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			var services []string
			if service != "" {
				services = []string{service}
			}
			resp, err := client.ServicePage(cmd.Context(), "top-endpoints", startMs, endMs, services, limit, cursor)
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "filter to one service")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor")
	cmd.Flags().IntVar(&limit, "limit", 50, "max results")
	return cmd
}

func newServiceFleetOverviewCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "fleet-overview", Short: "Show fleet RED totals and service rows", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		rows, err := client.ListFleetServices(cmd.Context(), startMs, endMs)
		if err != nil {
			return err
		}
		return out.WriteDocument(map[string]any{"services": rows})
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newServiceSeriesCmd(app *App, use, short, kind string, withLimit bool) *cobra.Command {
	var from, to string
	var services []string
	var limit int
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		var (
			result any
		)
		if withLimit {
			result, err = client.ServicePage(cmd.Context(), kind, startMs, endMs, services, limit, "")
		} else {
			result, err = client.ServiceSeries(cmd.Context(), kind, startMs, endMs, services)
		}
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringSliceVar(&services, "services", nil, "services to include")
	if withLimit {
		cmd.Flags().IntVar(&limit, "limit", 10, "max endpoints")
	}
	return cmd
}

func newServiceTopDBQueriesCmd(app *App) *cobra.Command {
	var from, to, service, cursor string
	var limit int
	cmd := &cobra.Command{Use: "top-db-queries", Short: "Show the busiest database queries", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		var services []string
		if service != "" {
			services = []string{service}
		}
		result, err := client.ServicePage(cmd.Context(), "top-db-queries", startMs, endMs, services, limit, cursor)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "service filter")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor")
	cmd.Flags().IntVar(&limit, "limit", 50, "max results")
	return cmd
}

func newServiceOperationBaselineCmd(app *App) *cobra.Command {
	var from, to, service, operation string
	cmd := &cobra.Command{Use: "operation-baseline", Short: "Show the latency baseline for an operation", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.GetOperationBaseline(cmd.Context(), startMs, endMs, service, operation)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "service name (required)")
	cmd.Flags().StringVar(&operation, "operation", "", "operation name (required)")
	_ = cmd.MarkFlagRequired("service")
	_ = cmd.MarkFlagRequired("operation")
	return cmd
}

func formatOptional[T float64 | uint16](format string, v *T) string {
	if v == nil {
		return "—"
	}
	return fmt.Sprintf(format, *v)
}
