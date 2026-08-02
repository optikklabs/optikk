package cmd

import (
	"fmt"
	"net/url"

	"github.com/optikklabs/optikk/internal/dsl"
	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newTracesFacetsCmd(app *App) *cobra.Command {
	var query, from, to string
	cmd := &cobra.Command{Use: "facets", Short: "Show facet counts over matching traces", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		req := queryclient.TracesTrendRequest{StartTime: startMs, EndTime: endMs}
		if query != "" {
			parsed := dsl.Parse(query, dsl.TraceKnownFields)
			for _, parseErr := range parsed.Errors {
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s (at offset %d)\n", parseErr.Message, parseErr.Offset)
			}
			req.TraceFilters = dsl.MapToTraceFilters(parsed.Filters)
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
