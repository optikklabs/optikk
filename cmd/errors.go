package cmd

import (
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/optikklabs/optikk/internal/dsl"
	"github.com/optikklabs/optikk/internal/output"
	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newErrorsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "errors",
		Short: "Investigate error groups",
		Long: "Error groups cluster similar error spans. List them, then pivot into a\n" +
			"group's traces, timeseries, or latest occurrence (message + stacktrace).",
		Example: "  optikk errors list --service checkout --from 1h\n" +
			"  optikk errors latest <group-id>",
	}
	cmd.AddCommand(
		newErrorsListCmd(app),
		newErrorsGetCmd(app),
		newErrorsTracesCmd(app),
		newErrorsTimeseriesCmd(app),
		newErrorsLatestCmd(app),
		newErrorsAggregateCmd(app, "facets", "Show facet counts over matching errors", "/v1/errors/facets"),
		newErrorsAggregateCmd(app, "overview", "Show error KPIs and trend", "/v1/errors/overview"),
		newErrorGroupFacetsCmd(app),
		newErrorsRangeGetCmd(app, "service-rate", "Show service error rate", "/v1/errors/service-error-rate", true),
		newErrorsRangeGetCmd(app, "hotspots", "Show error hotspots", "/v1/errors/hotspot", false),
	)
	return cmd
}

func newErrorsListCmd(app *App) *cobra.Command {
	var service, cursor, from, to string
	var limit int
	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List error groups, most frequent first",
		Example: "  optikk errors list --service checkout --from 1h",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			resp, err := client.ListErrorGroups(cmd.Context(), startMs, endMs, service, limit, cursor)
			if err != nil {
				return err
			}
			return output.WriteItems(out,
				[]string{"GROUP_ID", "SERVICE", "OPERATION", "COUNT", "LAST_SEEN", "SAMPLE_TRACE"},
				resp.Results, func(g queryclient.ErrorGroup) []string {
					return []string{
						g.GroupID, g.ServiceName, g.OperationName,
						strconv.FormatInt(g.ErrorCount, 10),
						time.UnixMilli(g.LastOccurrenceMs).UTC().Format(time.RFC3339),
						g.SampleTraceID,
					}
				})
		},
	}
	cmd.Flags().StringVar(&service, "service", "", "filter to one service")
	cmd.Flags().IntVar(&limit, "limit", 100, "max groups per page")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor from previous response")
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newErrorsGetCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:   "get <group-id>",
		Short: "Show one error group's aggregate detail",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			resp, err := client.GetErrorGroupDetail(cmd.Context(), startMs, endMs, args[0])
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newErrorsTracesCmd(app *App) *cobra.Command {
	var cursor, from, to string
	var limit int
	cmd := &cobra.Command{
		Use:   "traces <group-id>",
		Short: "List trace occurrences of an error group",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			resp, err := client.GetErrorGroupTraces(cmd.Context(), startMs, endMs, args[0], limit, cursor)
			if err != nil {
				return err
			}
			return output.WriteItems(out,
				[]string{"TRACE_ID", "SPAN_ID", "TIMESTAMP", "DURATION_MS", "STATUS"},
				resp.Results, func(t queryclient.ErrorGroupTrace) []string {
					return []string{
						t.TraceID, t.SpanID,
						time.UnixMilli(t.TimestampMs).UTC().Format(time.RFC3339),
						fmt.Sprintf("%.1f", t.DurationMs),
						t.Status,
					}
				})
		},
	}
	cmd.Flags().IntVar(&limit, "limit", 20, "max traces per page (server caps at 20)")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor from previous response")
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newErrorsTimeseriesCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:   "timeseries <group-id>",
		Short: "Show an error group's count over time",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			resp, err := client.GetErrorGroupTimeseries(cmd.Context(), startMs, endMs, args[0])
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newErrorsLatestCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:   "latest <group-id>",
		Short: "Show a group's most recent occurrence (message + stacktrace)",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			resp, err := client.GetErrorGroupLatest(cmd.Context(), startMs, endMs, args[0])
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newErrorsAggregateCmd(app *App, use, short, path string) *cobra.Command {
	var query, from, to string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		body := struct {
			StartMs int64 `json:"startMs"`
			EndMs   int64 `json:"endMs"`
			dsl.TraceFilters
		}{StartMs: startMs, EndMs: endMs}
		if query != "" {
			body.TraceFilters, err = parseFilters(query, dsl.TraceKnownFields, dsl.MapToTraceFilters)
			if err != nil {
				return err
			}
		}
		result, err := client.PostJSON(cmd.Context(), path, body)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	cmd.Flags().StringVarP(&query, "query", "q", "", "Datadog-style DSL filter")
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newErrorGroupFacetsCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "group-facets <group-id>", Short: "Show environment, version, pod, and HTTP route facets for an error group", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		path := "/v1/errors/groups/" + url.PathEscape(args[0]) + "/facets"
		result, err := client.GetJSON(cmd.Context(), path, rangeValues(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newErrorsRangeGetCmd(app *App, use, short, path string, serviceFlag bool) *cobra.Command {
	var from, to, service string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		if service != "" {
			params.Set("service", service)
		}
		result, err := client.GetJSON(cmd.Context(), path, params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	if serviceFlag {
		cmd.Flags().StringVar(&service, "service", "", "service filter")
	}
	return cmd
}
