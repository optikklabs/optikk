package cmd

import (
	"fmt"
	"net/url"

	"github.com/optikklabs/optikk/internal/dsl"
	"github.com/spf13/cobra"
)

func newErrorsNativeCommands(app *App) []*cobra.Command {
	return []*cobra.Command{
		newErrorsAggregateCmd(app, "facets", "Show facet counts over matching errors", "/v1/errors/facets"),
		newErrorsAggregateCmd(app, "overview", "Show error KPIs and trend", "/v1/errors/overview"),
		newErrorGroupFacetsCmd(app),
		newErrorsRangeGetCmd(app, "service-rate", "Show service error rate", "/v1/errors/service-error-rate", true),
		newErrorsRangeGetCmd(app, "hotspots", "Show error hotspots", "/v1/spans/error-hotspot", false),
	}
}

func newErrorsAggregateCmd(app *App, use, short, path string) *cobra.Command {
	var query, from, to string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		body := struct {
			StartTime int64 `json:"startTime"`
			EndTime   int64 `json:"endTime"`
			dsl.TraceFilters
		}{StartTime: startMs, EndTime: endMs}
		if query != "" {
			parsed := dsl.Parse(query, dsl.TraceKnownFields)
			for _, parseErr := range parsed.Errors {
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s (at offset %d)\n", parseErr.Message, parseErr.Offset)
			}
			body.TraceFilters = dsl.MapToTraceFilters(parsed.Filters)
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
	cmd := &cobra.Command{Use: "group-facets <group-id>", Short: "Show environment, version, pod, and host facets for an error group", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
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
			params.Set("serviceName", service)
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
