package cmd

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/optikklabs/optikk/internal/output"
	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newLLMCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "llm",
		Short: "Inspect LLM/AI observability data",
		Long:  "Query the LLM API — apps, cost, timeseries, and traces for AI workloads.",
	}
	cmd.AddCommand(
		newLLMAppsCmd(app),
		newLLMCostCmd(app),
		newLLMTimeseriesCmd(app),
		newLLMTracesCmd(app),
		newLLMTraceGetCmd(app),
		newLLMRangeGetCmd(app, "overview", "Show the LLM observability overview", "/v1/llm/overview"),
		newLLMRangeGetCmd(app, "models", "Show usage grouped by model", "/v1/llm/models"),
		newLLMSpanIOCmd(app),
		newLLMDatasetsCmd(app),
		newLLMRunsCmd(app),
		newLLMEvaluatorsCmd(app),
		newLLMPlaygroundCmd(app),
		newLLMPromptsCmd(app),
		newLLMProviderKeysCmd(app),
		newLLMScoresCmd(app),
		newLLMSessionsCmd(app),
		newLLMUsersCmd(app),
	)
	return cmd
}

func newLLMAppsCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:     "apps",
		Short:   "List per-service LLM usage summaries",
		Example: `  optikk llm apps --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			resp, err := client.ListLLMApps(cmd.Context(), startMs, endMs)
			if err != nil {
				return err
			}
			headers := []string{"SERVICE", "VENDOR", "MODEL", "SPANS", "ERR%", "P95 ms", "IN TOK", "OUT TOK", "COST $"}
			return output.WriteItems(out, headers, resp.Apps, func(a queryclient.LLMApp) []string {
				return []string{
					a.Service,
					a.Vendor,
					a.PrimaryModel,
					fmt.Sprintf("%d", a.TotalSpans),
					fmt.Sprintf("%.2f", a.ErrorRate),
					fmt.Sprintf("%.1f", a.P95Ms),
					fmt.Sprintf("%d", a.InputTokens),
					fmt.Sprintf("%d", a.OutputTokens),
					fmt.Sprintf("%.4f", a.Cost),
				}
			})
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newLLMCostCmd(app *App) *cobra.Command {
	var from, to, groupBy string
	cmd := &cobra.Command{
		Use:     "cost",
		Short:   "Show LLM cost broken down by a dimension",
		Example: `  optikk llm cost --group-by model --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			resp, err := client.LLMCostBreakdown(cmd.Context(), startMs, endMs, groupBy)
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&groupBy, "group-by", "", "breakdown dimension (e.g. model, service, vendor)")
	return cmd
}

func newLLMTimeseriesCmd(app *App) *cobra.Command {
	var from, to, metric string
	cmd := &cobra.Command{
		Use:     "timeseries",
		Short:   "Show an LLM metric timeseries",
		Example: `  optikk llm timeseries --metric spend --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			resp, err := client.LLMTimeseries(cmd.Context(), startMs, endMs, metric)
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&metric, "metric", "spend", "metric: spend|latency|tokens_by_vendor")
	return cmd
}

func newLLMTracesCmd(app *App) *cobra.Command {
	var from, to, cursor, status string
	var services, vendors, models []string
	var limit int
	var minDurationMs float64
	cmd := &cobra.Command{
		Use:     "traces",
		Short:   "Search LLM traces",
		Example: `  optikk llm traces --from 1h --limit 20`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			body := map[string]any{"startTime": startMs, "endTime": endMs, "limit": limit}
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
			if cmd.Flags().Changed("min-duration-ms") {
				body["minDurationMs"] = minDurationMs
			}
			resp, err := client.PostJSON(cmd.Context(), "/v1/llm/traces/query", body)
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().IntVar(&limit, "limit", 20, "max results")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor")
	cmd.Flags().StringVar(&status, "status", "", "status filter")
	cmd.Flags().StringSliceVar(&services, "services", nil, "service filters")
	cmd.Flags().StringSliceVar(&vendors, "vendors", nil, "vendor filters")
	cmd.Flags().StringSliceVar(&models, "models", nil, "model filters")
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
			resp, err := client.GetJSON(cmd.Context(), path, rangeValues(startMs, endMs))
			if err != nil {
				return err
			}
			return out.WriteJSON(resp)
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
			result, err := client.GetJSON(cmd.Context(), path, rangeValues(startMs, endMs))
			if err != nil {
				return err
			}
			return out.WriteJSON(result)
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
			result, err := client.GetJSON(cmd.Context(), path, rangeValues(startMs, endMs))
			if err != nil {
				return err
			}
			return out.WriteJSON(result)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newLLMDatasetsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "datasets", Short: "Manage LLM evaluation datasets"}
	cmd.AddCommand(
		newSimpleGetCmd(app, "list", "List LLM datasets", "/v1/llm/datasets"),
		newPathGetCmd(app, "get <id>", "Get an LLM dataset", func(args []string) string { return "/v1/llm/datasets/" + url.PathEscape(args[0]) }),
		newLLMDatasetCreateCmd(app),
		newLLMDatasetDeleteCmd(app),
		newFileWriteCmd(app, "add-items <id>", "Add items to an LLM dataset", 1, http.MethodPost, func(args []string) string { return "/v1/llm/datasets/" + url.PathEscape(args[0]) + "/items" }),
		newFileWriteCmd(app, "run <id>", "Run an experiment against an LLM dataset", 1, http.MethodPost, func(args []string) string { return "/v1/llm/datasets/" + url.PathEscape(args[0]) + "/runs" }),
	)
	return cmd
}

func newLLMDatasetCreateCmd(app *App) *cobra.Command {
	var name, description string
	cmd := &cobra.Command{
		Use: "create", Short: "Create an LLM dataset", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				return client.PostJSON(cmd.Context(), "/v1/llm/datasets", map[string]any{"name": name, "description": description})
			})
		},
	}
	cmd.Flags().StringVar(&name, "name", "", "dataset name (required)")
	cmd.Flags().StringVar(&description, "description", "", "dataset description")
	_ = cmd.MarkFlagRequired("name")
	return cmd
}

func newLLMDatasetDeleteCmd(app *App) *cobra.Command {
	return newConfirmedDeleteCmd(app, "delete <id>", "Delete an LLM dataset", 1, func(args []string) string { return "dataset " + args[0] }, func(args []string) string {
		return "/v1/llm/datasets/" + url.PathEscape(args[0])
	})
}

func newLLMRunsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "runs", Short: "Inspect LLM dataset experiment runs"}
	cmd.AddCommand(newPathGetCmd(app, "get <run-id>", "Get an experiment run", func(args []string) string {
		return "/v1/llm/runs/" + url.PathEscape(args[0])
	}))
	return cmd
}

func newLLMEvaluatorsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "evaluators", Short: "Manage online LLM evaluators"}
	cmd.AddCommand(
		newLLMRangeGetCmd(app, "list", "List LLM evaluators", "/v1/llm/evaluators"),
		newFileWriteCmd(app, "create", "Create an LLM evaluator", 0, http.MethodPost, func([]string) string { return "/v1/llm/evaluators" }),
		newFileWriteCmd(app, "update <id>", "Update an LLM evaluator", 1, http.MethodPatch, func(args []string) string { return "/v1/llm/evaluators/" + url.PathEscape(args[0]) }),
		newConfirmedDeleteCmd(app, "delete <id>", "Delete an LLM evaluator", 1, func(args []string) string { return "evaluator " + args[0] }, func(args []string) string { return "/v1/llm/evaluators/" + url.PathEscape(args[0]) }),
	)
	return cmd
}

func newLLMPlaygroundCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "playground", Short: "Run LLM playground completions"}
	cmd.AddCommand(newFileWriteCmd(app, "complete", "Run a playground completion", 0, http.MethodPost, func([]string) string { return "/v1/llm/playground/complete" }))
	return cmd
}

func newLLMPromptsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "prompts", Short: "Manage versioned LLM prompts"}
	cmd.AddCommand(
		newSimpleGetCmd(app, "list", "List prompts", "/v1/llm/prompts"),
		newPathGetCmd(app, "get <name>", "Get a prompt and its versions", func(args []string) string { return "/v1/llm/prompts/" + url.PathEscape(args[0]) }),
		newFileWriteCmd(app, "create", "Create a prompt", 0, http.MethodPost, func([]string) string { return "/v1/llm/prompts" }),
		newFileWriteCmd(app, "create-version <name>", "Create a prompt version", 1, http.MethodPost, func(args []string) string { return "/v1/llm/prompts/" + url.PathEscape(args[0]) + "/versions" }),
		newLLMPromptStatusCmd(app),
	)
	return cmd
}

func newLLMPromptStatusCmd(app *App) *cobra.Command {
	var status string
	cmd := &cobra.Command{
		Use: "set-status <name> <version>", Short: "Set a prompt version to draft, production, or archived", Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			path := "/v1/llm/prompts/" + url.PathEscape(args[0]) + "/versions/" + url.PathEscape(args[1])
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				return client.PatchJSON(cmd.Context(), path, map[string]string{"status": status})
			})
		},
	}
	cmd.Flags().StringVar(&status, "status", "", "version status: draft|production|archived (required)")
	_ = cmd.MarkFlagRequired("status")
	return cmd
}

func newLLMProviderKeysCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "provider-keys", Short: "Manage encrypted LLM provider keys"}
	cmd.AddCommand(
		newSimpleGetCmd(app, "list", "List configured provider keys", "/v1/llm/provider-keys"),
		newFileWriteCmd(app, "create", "Store an LLM provider key", 0, http.MethodPost, func([]string) string { return "/v1/llm/provider-keys" }),
		newConfirmedDeleteCmd(app, "delete <id>", "Delete an LLM provider key", 1, func(args []string) string { return "provider key " + args[0] }, func(args []string) string { return "/v1/llm/provider-keys/" + url.PathEscape(args[0]) }),
	)
	return cmd
}

func newLLMScoresCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "scores", Short: "Inspect LLM evaluation scores"}
	cmd.AddCommand(newLLMRangeGetCmd(app, "summary", "Summarize LLM evaluation scores", "/v1/llm/scores/summary"))
	return cmd
}

func newLLMSessionsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "sessions", Short: "Inspect LLM sessions"}
	cmd.AddCommand(
		newLLMRangeGetCmd(app, "overview", "Show LLM session KPIs", "/v1/llm/sessions/overview"),
		newLLMRangePostListCmd(app, "list", "List LLM sessions", "/v1/llm/sessions/query"),
		newLLMRangeDetailCmd(app, "get <session-id>", "Get an LLM session", func(args []string) string { return "/v1/llm/sessions/" + url.PathEscape(args[0]) }),
	)
	return cmd
}

func newLLMUsersCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "users", Short: "Inspect LLM end-user analytics"}
	cmd.AddCommand(
		newLLMRangeGetCmd(app, "overview", "Show LLM user KPIs", "/v1/llm/users/overview"),
		newLLMRangePostListCmd(app, "list", "List LLM users", "/v1/llm/users/query"),
	)
	return cmd
}

func newLLMRangePostListCmd(app *App, use, short, path string) *cobra.Command {
	var from, to string
	var limit int
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		result, err := client.PostJSON(cmd.Context(), path, map[string]any{"startTime": startMs, "endTime": endMs, "limit": limit})
		if err != nil {
			return err
		}
		return out.WriteJSON(result)
	}}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().IntVar(&limit, "limit", 100, "max results")
	return cmd
}

func newLLMRangeDetailCmd(app *App, use, short string, path func([]string) string) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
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
