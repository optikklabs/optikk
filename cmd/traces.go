package cmd

import (
	"fmt"
	"math"
	"time"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/clitime"
	"github.com/optikklabs/optikk/v2/internal/dsl"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newTracesCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "traces",
		Short: "Search, tail, and inspect distributed traces",
	}
	cmd.AddCommand(
		newTracesSearchCmd(app),
		newTracesTailCmd(app),
		newTracesGetCmd(app),
		newTracesTrendCmd(app),
		newTraceAnalysisCmd(app, "critical-path", "Show the critical path through a trace", "criticalPath"),
		newTraceAnalysisCmd(app, "error-path", "Show the error propagation path through a trace", "errorPath"),
		newTraceAnalysisCmd(app, "service-map", "Show the service dependency map for a trace", "serviceMap"),
		newTracesRelatedCmd(app),
		newTraceAnalysisCmd(app, "errors", "Show the errors within a trace", "errors"),
		newTracesFacetsCmd(app),
		newSuggestCmd(app, "traces"),
		newTraceSpanEventsCmd(app),
		newTraceSpanAttributesCmd(app),
		newTracesCompareCmd(app),
	)
	return cmd
}

func newTracesTailCmd(app *App) *cobra.Command {
	var query string
	var pollMs int
	cmd := &cobra.Command{
		Use:     "tail",
		Short:   "Stream live traces matching a DSL query",
		Example: `  optikk traces tail --query "service:api has_error:true"`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			var filters dsl.TraceFilters
			if query != "" {
				filters, err = parseFilters(query, dsl.TraceKnownFields, dsl.MapToTraceFilters)
				if err != nil {
					return err
				}
			}
			out := resolveOutput(cmd, app)
			cursor := ""
			for {
				cursor, err = client.TailTraces(cmd.Context(), filters, cursor, pollMs, func(t queryclient.Trace, _ string) error {
					if out.Format == output.FormatJSON || out.Format == output.FormatYAML || app.AgentMode {
						writeNDJSON(out.Out, t)
						return nil
					}
					dur := time.Duration(math.Round(t.DurationMs * float64(time.Millisecond)))
					_, werr := fmt.Fprintf(out.Out, "%s  %s  %-16s %s  %s\n",
						time.UnixMilli(t.StartMs).Format("15:04:05"), t.TraceID, t.RootService, t.RootOperation, dur)
					return werr
				})
				if cmd.Context().Err() != nil {
					return nil
				}
				if err != nil {
					return err
				}
			}
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "DSL filter expression")
	cmd.Flags().IntVar(&pollMs, "poll-ms", 2000, "server poll interval in milliseconds (1000-10000)")
	return cmd
}

func newTraceAnalysisCmd(app *App, use, short, field string) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:   use + " <traceId>",
		Short: short,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			detail, err := client.GetTraceRange(cmd.Context(), args[0], startMs, endMs)
			if err != nil {
				return err
			}
			val, ok := detail[field]
			if !ok {
				return fmt.Errorf("trace detail response does not contain %s", field)
			}
			return out.WriteDocument(val)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newTracesRelatedCmd(app *App) *cobra.Command {
	var from, to, service, operation string
	var limit int
	cmd := &cobra.Command{
		Use:     "related <traceId>",
		Short:   "Show traces sharing a service+operation with a trace",
		Args:    cobra.ExactArgs(1),
		Example: `  optikk traces related <id> --service api --operation "GET /users" --from 1h`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if service == "" || operation == "" {
				return clierr.New(clierr.Usage, "--service and --operation are required", "run: optikk traces related --help")
			}
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			resp, err := client.GetRelatedTraces(cmd.Context(), args[0], service, operation, startMs, endMs, limit)
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "service name (required)")
	cmd.Flags().StringVar(&operation, "operation", "", "operation name (required)")
	cmd.Flags().IntVar(&limit, "limit", 10, "max related traces")
	return cmd
}

func newTracesSearchCmd(app *App) *cobra.Command {
	var query, from, to, cursor string
	var limit int

	cmd := &cobra.Command{
		Use:     "search",
		Short:   "Search traces by query",
		Example: `  optikk traces search --query "service:api status:error" --from 1h --limit 10`,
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

			req := queryclient.TracesQueryRequest{
				StartMs: startMs,
				EndMs:   endMs,
				Limit:   limit,
				Cursor:  cursor,
			}

			if query != "" {
				req.TraceFilters, err = parseFilters(query, dsl.TraceKnownFields, dsl.MapToTraceFilters)
				if err != nil {
					return err
				}
			}

			resp, err := client.SearchTraces(cmd.Context(), req)
			if err != nil {
				return err
			}

			headers := []string{"TRACE ID", "SERVICE", "OPERATION", "STATUS", "DURATION", "SPANS", "TIME"}
			return writePage(out, headers, resp, func(t queryclient.Trace) []string {
				dur := time.Duration(math.Round(t.DurationMs * float64(time.Millisecond)))
				return []string{
					t.TraceID,
					t.RootService,
					t.RootOperation,
					t.RootStatus,
					dur.String(),
					fmt.Sprintf("%d", t.SpanCount),
					time.UnixMilli(t.StartMs).Format("15:04:05"),
				}
			})
		},
	}

	cmd.Flags().StringVarP(&query, "query", "q", "", `DSL filter (e.g. "service:api has_error:true")`)
	cmd.Flags().StringVar(&from, "from", "1h", "start time (1h, 15m, 7d, ISO8601, epoch-ms)")
	cmd.Flags().StringVar(&to, "to", "now", "end time")
	cmd.Flags().IntVar(&limit, "limit", 20, "max results")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor from previous response")
	return cmd
}

func newTracesGetCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:   "get <traceId>",
		Short: "Get full trace details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			resp, err := client.GetTraceRange(cmd.Context(), args[0], startMs, endMs)
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newTracesTrendCmd(app *App) *cobra.Command {
	var query, from, to string

	cmd := &cobra.Command{
		Use:     "trend",
		Short:   "View trace volume and error trends",
		Example: `  optikk traces trend --query "service:api" --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()

			req := queryclient.TracesTrendRequest{
				StartMs: startMs,
				EndMs:   endMs,
			}
			if query != "" {
				req.TraceFilters, err = parseFilters(query, dsl.TraceKnownFields, dsl.MapToTraceFilters)
				if err != nil {
					return err
				}
			}

			resp, err := client.TraceTrend(cmd.Context(), req)
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}

	cmd.Flags().StringVarP(&query, "query", "q", "", "DSL filter expression")
	cmd.Flags().StringVar(&from, "from", "1h", "start time")
	cmd.Flags().StringVar(&to, "to", "now", "end time")
	return cmd
}

func parseFilters[T any](q string, fields []dsl.KnownField, convert func([]dsl.Filter) T) (T, error) {
	r := dsl.Parse(q, fields)
	if len(r.Errors) > 0 {
		var zero T
		e := r.Errors[0]
		return zero, clierr.New(clierr.Usage, fmt.Sprintf("%s (offset %d)", e.Message, e.Offset), "")
	}
	return convert(r.Filters), nil
}

func newTracesFacetsCmd(app *App) *cobra.Command {
	var query, from, to string
	cmd := &cobra.Command{Use: "facets", Short: "Show facet counts over matching traces", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		req := queryclient.TracesTrendRequest{StartMs: startMs, EndMs: endMs}
		if query != "" {
			req.TraceFilters, err = parseFilters(query, dsl.TraceKnownFields, dsl.MapToTraceFilters)
			if err != nil {
				return err
			}
		}
		result, err := client.TraceFacets(cmd.Context(), req)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	cmd.Flags().StringVarP(&query, "query", "q", "", "DSL filter expression")
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newTraceSpanEventsCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "span-events <trace-id>", Short: "List span events in a trace", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.GetSpanEvents(cmd.Context(), args[0], startMs, endMs)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newTraceSpanAttributesCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "span-attributes <trace-id> <span-id>", Short: "Get all attributes for a span", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.GetSpanAttributes(cmd.Context(), args[0], args[1], startMs, endMs)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newTracesCompareCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "compare <trace-id> <trace-id>", Short: "Fetch two traces for side-by-side comparison", Args: cobra.ExactArgs(2), RunE: func(cmd *cobra.Command, args []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		left, err := client.GetTraceRange(cmd.Context(), args[0], startMs, endMs)
		if err != nil {
			return err
		}
		right, err := client.GetTraceRange(cmd.Context(), args[1], startMs, endMs)
		if err != nil {
			return err
		}
		return out.WriteDocument(map[string]any{"left": left, "right": right})
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}
