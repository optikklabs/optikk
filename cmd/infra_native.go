package cmd

import (
	"net/url"

	"github.com/spf13/cobra"
)

func newInfraNativeCommands(app *App) []*cobra.Command {
	return []*cobra.Command{
		newInfraAverageCmd(app, "cpu-average", "Show average CPU utilization", "cpu"),
		newInfraAverageCmd(app, "memory-average", "Show average memory utilization", "memory"),
		newInfraRangeDetailCmd(app, "host <host>", "Show host metadata and health", "hosts", false),
		newInfraRangeDetailCmd(app, "host-series <host>", "Show a host metric series", "hosts", true),
		newInfraRangeDetailCmd(app, "pod <pod>", "Show pod metadata and RED health", "pods", false),
		newInfraRangeDetailCmd(app, "pod-series <pod>", "Show a pod metric series", "pods", true),
		newInfraNodeSummaryCmd(app),
		newInfraNodeServicesCmd(app),
	}
}

func newInfraAverageCmd(app *App, use, short, kind string) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/infrastructure/"+kind+"/avg", rangeValues(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newInfraRangeDetailCmd(app *App, use, short, kind string, series bool) *cobra.Command {
	var from, to, metric string
	cmd := &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			path := "/v1/infrastructure/" + kind + "/" + url.PathEscape(args[0])
			if series {
				path += "/series"
			} else {
				path += "/overview"
			}
			params := rangeValues(startMs, endMs)
			if series {
				params.Set("metric", metric)
			}
			result, err := client.GetJSON(cmd.Context(), path, params)
			if err != nil {
				return err
			}
			return out.WriteJSON(result)
		},
	}
	addRangeFlags(cmd, &from, &to)
	if series {
		cmd.Flags().StringVar(&metric, "metric", "", "metric group (required)")
		_ = cmd.MarkFlagRequired("metric")
	}
	return cmd
}

func newInfraNodeSummaryCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "node-summary", Short: "Summarize infrastructure node health", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/infrastructure/nodes/summary", rangeValues(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newInfraNodeServicesCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "node-services <host>", Short: "List services running on a node", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		path := "/v1/infrastructure/nodes/" + url.PathEscape(args[0]) + "/services"
		result, err := client.GetJSON(cmd.Context(), path, rangeValues(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}
