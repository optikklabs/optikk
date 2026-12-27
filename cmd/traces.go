package cmd

import (
	"fmt"
	"net/url"
	"time"

	"github.com/optikklabs/optikk/internal/clierr"
	"github.com/optikklabs/optikk/internal/clitime"
	"github.com/optikklabs/optikk/internal/dsl"
	"github.com/optikklabs/optikk/internal/output"
	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newTracesCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "traces",
		Short: "Search and inspect distributed traces",
		Long:  "Query the traces API — search by DSL, get trace details, view trends.",
	}
	cmd.AddCommand(
		newTracesSearchCmd(app),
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

// newTraceAnalysisCmd builds a `traces <verb> <traceId>` command backed by a
// client method that returns analytical JSON for one trace.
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
			resp, err := client.GetTraceRange(cmd.Context(), args[0], startMs, endMs)
			if err != nil {
				return err
			}
			if detail, ok := resp.(map[string]any); ok {
				return out.WriteJSON(detail[field])
			}
			return fmt.Errorf("trace detail response does not contain %s", field)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

// newTracesRelatedCmd handles `traces related` which needs a time range in
// addition to the trace id.
func newTracesRelatedCmd(app *App) *cobra.Command {
	var from, to, service, operation string
	var limit int
	cmd := &cobra.Command{
		Use:     "related <traceId>",
		Short:   "Show traces sharing a service+operation with a trace",
		Args:    cobra.ExactArgs(1),
		Example: `  optikk traces related <id> --service api --operation GET /users --from 1h`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if service == "" || operation == "" {
				return fmt.Errorf("--service and --operation are required")
			}
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			params := rangeValues(startMs, endMs)
			params.Set("service", service)
			params.Set("operation", operation)
			params.Set("limit", fmt.Sprintf("%d", limit))
			resp, err := client.GetJSON(cmd.Context(), "/v1/traces/"+url.PathEscape(args[0])+"/related", params)
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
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
			out := resolveOutput(cmd, app)

			startMs, endMs, err := clitime.ParseRange(from, to, time.Now())
			if err != nil {
				return err
			}

			req := queryclient.TracesQueryRequest{
				StartMs: startMs,
				EndMs:   endMs,
				Limit:     limit,
				Cursor:    cursor,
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
			return output.WriteItems(out, headers, resp.Results, func(t queryclient.Trace) []string {
				dur := time.Duration(t.DurationMs * float64(time.Millisecond))
				return []string{
					t.TraceID,
					t.RootService,
					t.RootOperation,
					t.RootStatus,
					dur.String(),
					fmt.Sprintf("%d", t.SpanCount),
					time.UnixMilli(int64(t.StartMs)).Format("15:04:05"),
				}
			})
		},
	}

	cmd.Flags().StringVarP(&query, "query", "q", "", `Datadog-style DSL (e.g. "service:api has_error:true")`)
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
			resp, err := client.GetTraceRange(cmd.Context(), args[0], startMs, endMs)
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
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
			return out.WriteJSON(resp)
		},
	}

	cmd.Flags().StringVarP(&query, "query", "q", "", "Datadog-style DSL filter")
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
		return out.WriteJSON(result)
	}}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Datadog-style DSL filter")
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newTraceSpanEventsCmd(app *App) *cobra.Command {
	return newTraceRangeSubresourceCmd(app, "span-events <trace-id>", "List span events in a trace", func(args []string) string {
		return "/v1/traces/" + url.PathEscape(args[0]) + "/span-events"
	}, 1)
}

func newTraceSpanAttributesCmd(app *App) *cobra.Command {
	return newTraceRangeSubresourceCmd(app, "span-attributes <trace-id> <span-id>", "Get all attributes for a span", func(args []string) string {
		return "/v1/traces/" + url.PathEscape(args[0]) + "/spans/" + url.PathEscape(args[1]) + "/attributes"
	}, 2)
}

func newTraceRangeSubresourceCmd(app *App, use, short string, path func([]string) string, argCount int) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(argCount), RunE: func(cmd *cobra.Command, args []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		result, err := client.GetJSON(cmd.Context(), path(args), rangeValues(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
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
		left, err := client.GetTraceRange(cmd.Context(), args[0], startMs, endMs)
		if err != nil {
			return err
		}
		right, err := client.GetTraceRange(cmd.Context(), args[1], startMs, endMs)
		if err != nil {
			return err
		}
		return out.WriteJSON(map[string]any{"left": left, "right": right})
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}
