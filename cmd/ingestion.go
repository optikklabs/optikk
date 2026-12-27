package cmd

import "github.com/optikklabs/optikk/internal/queryclient"

import "github.com/spf13/cobra"

func newIngestionCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "ingestion", Short: "Inspect telemetry ingestion and cost"}
	cmd.AddCommand(newIngestionOverviewCmd(app))
	return cmd
}

func newIngestionOverviewCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "overview", Short: "Show ingestion volume, cost, cardinality, and top services", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/ingestion/overview", queryclient.RangeParams(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}
