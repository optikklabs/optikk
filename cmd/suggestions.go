package cmd

import "github.com/spf13/cobra"

func newSuggestCmd(app *App, scope string) *cobra.Command {
	var from, to, field, prefix string
	var limit int
	cmd := &cobra.Command{Use: "suggest", Short: "Suggest values for a searchable field", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		var result any
		if scope == "logs" {
			result, err = client.SuggestLogs(cmd.Context(), startMs, endMs, field, prefix, limit)
		} else {
			result, err = client.SuggestTraces(cmd.Context(), startMs, endMs, field, prefix, limit)
		}
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&field, "field", "", "field name (required)")
	cmd.Flags().StringVar(&prefix, "prefix", "", "value prefix")
	cmd.Flags().IntVar(&limit, "limit", 10, "max suggestions")
	_ = cmd.MarkFlagRequired("field")
	return cmd
}

func newLogsGetCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "get <id>", Short: "Get one log record", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		result, err := client.GetLog(cmd.Context(), args[0], startMs, endMs)
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}
