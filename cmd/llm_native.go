package cmd

import (
	"net/url"

	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newLLMNativeCommands(app *App) []*cobra.Command {
	return []*cobra.Command{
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
	}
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
		newFilePostCmd(app, "add-items <id>", "Add items to an LLM dataset", func(args []string) string { return "/v1/llm/datasets/" + url.PathEscape(args[0]) + "/items" }),
		newFilePostCmd(app, "run <id>", "Run an experiment against an LLM dataset", func(args []string) string { return "/v1/llm/datasets/" + url.PathEscape(args[0]) + "/runs" }),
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
	return newConfirmedDeleteCmd(app, "delete <id>", "Delete an LLM dataset", "dataset", func(args []string) string {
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
		newFilePostCmd(app, "create", "Create an LLM evaluator", func([]string) string { return "/v1/llm/evaluators" }),
		newFilePatchCmd(app, "update <id>", "Update an LLM evaluator", func(args []string) string { return "/v1/llm/evaluators/" + url.PathEscape(args[0]) }),
		newConfirmedDeleteCmd(app, "delete <id>", "Delete an LLM evaluator", "evaluator", func(args []string) string { return "/v1/llm/evaluators/" + url.PathEscape(args[0]) }),
	)
	return cmd
}

func newLLMPlaygroundCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "playground", Short: "Run LLM playground completions"}
	cmd.AddCommand(newFilePostCmd(app, "complete", "Run a playground completion", func([]string) string { return "/v1/llm/playground/complete" }))
	return cmd
}

func newLLMPromptsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "prompts", Short: "Manage versioned LLM prompts"}
	cmd.AddCommand(
		newSimpleGetCmd(app, "list", "List prompts", "/v1/llm/prompts"),
		newPathGetCmd(app, "get <name>", "Get a prompt and its versions", func(args []string) string { return "/v1/llm/prompts/" + url.PathEscape(args[0]) }),
		newFilePostCmd(app, "create", "Create a prompt", func([]string) string { return "/v1/llm/prompts" }),
		newFilePostCmd(app, "create-version <name>", "Create a prompt version", func(args []string) string { return "/v1/llm/prompts/" + url.PathEscape(args[0]) + "/versions" }),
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
		newFilePostCmd(app, "create", "Store an LLM provider key", func([]string) string { return "/v1/llm/provider-keys" }),
		newConfirmedDeleteCmd(app, "delete <id>", "Delete an LLM provider key", "provider key", func(args []string) string { return "/v1/llm/provider-keys/" + url.PathEscape(args[0]) }),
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

func newSimpleGetCmd(app *App, use, short, path string) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) { return client.GetJSON(cmd.Context(), path, nil) })
	}}
}

func newPathGetCmd(app *App, use, short string, path func([]string) string) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) { return client.GetJSON(cmd.Context(), path(args), nil) })
	}}
}

func newFilePostCmd(app *App, use, short string, path func([]string) string) *cobra.Command {
	return newFileWriteCmd(app, use, short, path, false)
}

func newFilePatchCmd(app *App, use, short string, path func([]string) string) *cobra.Command {
	return newFileWriteCmd(app, use, short, path, true)
}

func newFileWriteCmd(app *App, use, short string, path func([]string) string, patch bool) *cobra.Command {
	var file string
	wantsArg := len(use) > 0 && use[len(use)-1] == '>'
	cmd := &cobra.Command{
		Use: use, Short: short + " from JSON", Args: func(cmd *cobra.Command, args []string) error {
			if wantsArg {
				return cobra.ExactArgs(1)(cmd, args)
			}
			return cobra.NoArgs(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := readJSONInput(cmd, file)
			if err != nil {
				return err
			}
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				if patch {
					return client.PatchJSON(cmd.Context(), path(args), body)
				}
				return client.PostJSON(cmd.Context(), path(args), body)
			})
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON payload file, or - for stdin (required)")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newConfirmedDeleteCmd(app *App, use, short, noun string, path func([]string) string) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		if err := requireConfirmation(yes, noun+" "+args[0]); err != nil {
			return err
		}
		client, err := resolveClient(cmd, app)
		if err != nil {
			return err
		}
		if err := client.DeleteJSON(cmd.Context(), path(args)); err != nil {
			return err
		}
		resolveOutput(cmd, app).Msg("✓ Deleted %s %s", noun, args[0])
		return nil
	}}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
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
