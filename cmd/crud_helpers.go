package cmd

import (
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newSimpleGetCmd(app *App, use, short string, fn func(*queryclient.Client, *cobra.Command) (any, error)) *cobra.Command {
	return &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) { return fn(client, cmd) })
	}}
}

func newTypedFileWriteCmd[T any](app *App, use, short string, argCount int, rpc string, fn func(*queryclient.Client, *cobra.Command, []string, T) (any, error)) *cobra.Command {
	var file string
	var isDryRun bool
	cmd := &cobra.Command{
		Use: use, Short: short + " from JSON", Args: cobra.ExactArgs(argCount),
		RunE: func(cmd *cobra.Command, args []string) error {
			var payload T
			if err := readJSONInto(cmd, file, &payload); err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, rpc, payload)
			}
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				return fn(client, cmd, args, payload)
			})
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON payload file, or - for stdin (required)")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "validate input and print the planned RPC without sending it")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newConfirmedDeleteCmd(app *App, use, short string, argCount int, rpc string, noun func([]string) string, fn func(*queryclient.Client, *cobra.Command, []string) error) *cobra.Command {
	var yes, isDryRun bool
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(argCount), RunE: func(cmd *cobra.Command, args []string) error {
		if isDryRun {
			return dryRun(cmd, app, rpc, map[string]any{"args": args})
		}
		label := noun(args)
		if err := requireConfirmation(yes, label); err != nil {
			return err
		}
		client, err := resolveClient(cmd, app)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		if err := fn(client, cmd, args); err != nil {
			return err
		}
		return resolveOutput(cmd, app).Success(map[string]any{"rpc": rpc, "action": "deleted"}, "✓ Deleted %s", label)
	}}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned delete without sending it")
	return cmd
}
