package cmd

import (
	"strconv"

	"github.com/spf13/cobra"
)

func newServicesNativeCommands(app *App) []*cobra.Command {
	return []*cobra.Command{
		newServiceFleetOverviewCmd(app),
		newServiceSeriesCmd(app, "request-rate", "Show request rate over time", "request-rate", false),
		newServiceSeriesCmd(app, "request-error-rate", "Show request and error rate over time", "request-and-error-rate", false),
		newServiceSeriesCmd(app, "status-timeseries", "Show HTTP status classes over time", "status-timeseries", false),
		newServiceSeriesCmd(app, "latency-timeseries", "Show latency percentiles over time", "latency-percentiles-timeseries", false),
		newServiceSeriesCmd(app, "endpoint-timeseries", "Show RED metrics by endpoint", "red-by-endpoint", true),
		newServiceSeriesCmd(app, "saturation-timeseries", "Show service saturation over time", "saturation-timeseries", false),
		newServiceTopDBQueriesCmd(app),
		newServiceOperationBaselineCmd(app),
	}
}

func newServiceFleetOverviewCmd(app *App) *cobra.Command {
	var from, to string
	var services []string
	var compare bool
	cmd := &cobra.Command{Use: "fleet-overview", Short: "Show fleet RED totals and service rows", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		if len(services) == 1 {
			params.Set("serviceName", services[0])
		}
		if len(services) > 1 {
			for _, service := range services {
				params.Add("services", service)
			}
		}
		if compare {
			params.Set("compareTo", "previous_period")
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/spans/red/fleet-overview", params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringSliceVar(&services, "services", nil, "services to include")
	cmd.Flags().BoolVar(&compare, "compare", false, "include the previous-period comparison")
	return cmd
}

func newServiceSeriesCmd(app *App, use, short, suffix string, withLimit bool) *cobra.Command {
	var from, to string
	var services []string
	var limit int
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		if len(services) == 1 {
			params.Set("serviceName", services[0])
		}
		if len(services) > 1 {
			for _, service := range services {
				params.Add("services", service)
			}
		}
		if withLimit {
			params.Set("limit", strconv.Itoa(limit))
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/spans/red/"+suffix, params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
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
	var compare bool
	cmd := &cobra.Command{Use: "top-db-queries", Short: "Show the busiest database queries", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		params.Set("limit", strconv.Itoa(limit))
		if service != "" {
			params.Set("serviceName", service)
		}
		if cursor != "" {
			params.Set("cursor", cursor)
		}
		if compare {
			params.Set("compareTo", "previous_period")
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/spans/red/top-db-queries", params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "service filter")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor")
	cmd.Flags().IntVar(&limit, "limit", 50, "max results")
	cmd.Flags().BoolVar(&compare, "compare", false, "include the previous-period comparison")
	return cmd
}

func newServiceOperationBaselineCmd(app *App) *cobra.Command {
	var from, to, service, operation string
	cmd := &cobra.Command{Use: "operation-baseline", Short: "Show the latency baseline for an operation", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		params := rangeValues(startMs, endMs)
		params.Set("service", service)
		params.Set("operation", operation)
		result, err := client.GetJSON(cmd.Context(), "/v1/spans/red/operation-baseline", params)
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "service name (required)")
	cmd.Flags().StringVar(&operation, "operation", "", "operation name (required)")
	_ = cmd.MarkFlagRequired("service")
	_ = cmd.MarkFlagRequired("operation")
	return cmd
}
