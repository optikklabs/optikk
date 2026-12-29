package cmd

import (
	"net/url"

	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newLLMCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "llm",
		Short: "Inspect LLM/AI observability data",
		Long:  "Query the LLM API — overview, models, traces, span IO, and scores.",
	}
	cmd.AddCommand(
		newLLMTracesCmd(app),
		newLLMTraceGetCmd(app),
		newLLMRangeGetCmd(app, "overview", "Show the LLM observability overview", "/v1/llm/overview"),
		newLLMRangeGetCmd(app, "insights", "Show LLM insights", "/v1/llm/insights"),
		newLLMRangeGetCmd(app, "models", "Show usage grouped by model", "/v1/llm/models"),
		newLLMSpanIOCmd(app),
		newLLMScoresCmd(app),
	)
	return cmd
}

func newLLMTracesCmd(app *App) *cobra.Command {
	var from, to, cursor, status string
	var services, vendors, models []string
	var limit int
	var minDurationMs, maxDurationMs float64
	cmd := &cobra.Command{
		Use:     "traces",
		Short:   "Search LLM traces",
		Example: `  optikk llm traces --from 1h --limit 20`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			body := map[string]any{"startMs": startMs, "endMs": endMs, "limit": limit}
			if cursor != "" {
				body["cursor"] = cursor
			}
			if status != "" {
				body["status"] = status
			}
			if len(services) > 0 {
				body["services"] = services
			}
			if len(vendors) > 0 {
				body["vendors"] = vendors
			}
			if len(models) > 0 {
				body["models"] = models
			}
			if cmd.Flags().Changed("max-duration-ms") {
				body["maxDurationMs"] = maxDurationMs
			}
			if cmd.Flags().Changed("min-duration-ms") {
				body["minDurationMs"] = minDurationMs
			}
			resp, err := client.PostJSON(cmd.Context(), "/v1/llm/traces/query", body)
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().IntVar(&limit, "limit", 20, "max results")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor")
	cmd.Flags().StringVar(&status, "status", "", "status filter")
	cmd.Flags().StringSliceVar(&services, "services", nil, "service filters")
	cmd.Flags().StringSliceVar(&vendors, "vendors", nil, "vendor filters")
	cmd.Flags().StringSliceVar(&models, "models", nil, "model filters")
	cmd.Flags().Float64Var(&maxDurationMs, "max-duration-ms", 0, "maximum trace duration in milliseconds")
	cmd.Flags().Float64Var(&minDurationMs, "min-duration-ms", 0, "minimum trace duration in milliseconds")
	return cmd
}

func newLLMTraceGetCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:   "trace <traceId>",
		Short: "Get full detail for one LLM trace",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			path := "/v1/llm/traces/" + url.PathEscape(args[0])
			resp, err := client.GetJSON(cmd.Context(), path, queryclient.RangeParams(startMs, endMs))
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newLLMRangeGetCmd(app *App, use, short, path string) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use: use, Short: short, Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			result, err := client.GetJSON(cmd.Context(), path, queryclient.RangeParams(startMs, endMs))
			if err != nil {
				return err
			}
			return out.WriteDocument(result)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newLLMSpanIOCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use: "span-io <trace-id> <span-id>", Short: "Get the prompt and completion for an LLM span", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			path := "/v1/llm/traces/" + url.PathEscape(args[0]) + "/spans/" + url.PathEscape(args[1]) + "/io"
			result, err := client.GetJSON(cmd.Context(), path, queryclient.RangeParams(startMs, endMs))
			if err != nil {
				return err
			}
			return out.WriteDocument(result)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newLLMScoresCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "scores", Short: "Inspect LLM evaluation scores"}
	cmd.AddCommand(newLLMRangeGetCmd(app, "summary", "Summarize LLM evaluation scores", "/v1/llm/scores/summary"))
	return cmd
}
