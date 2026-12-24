package cmd

import (
	"net/http"

	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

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

func newFileWriteCmd(app *App, use, short string, argCount int, method string, path func([]string) string) *cobra.Command {
	var file string
	var isDryRun bool
	cmd := &cobra.Command{
		Use: use, Short: short + " from JSON", Args: cobra.ExactArgs(argCount),
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := readJSONInput(cmd, file)
			if err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, method, path(args), body)
			}
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				switch method {
				case http.MethodPut:
					return client.PutJSON(cmd.Context(), path(args), body)
				case http.MethodPatch:
					return client.PatchJSON(cmd.Context(), path(args), body)
				default:
					return client.PostJSON(cmd.Context(), path(args), body)
				}
			})
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON payload file, or - for stdin (required)")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "validate input and print the planned request without sending it")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newConfirmedDeleteCmd(app *App, use, short string, argCount int, noun, path func([]string) string) *cobra.Command {
	var yes, isDryRun bool
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(argCount), RunE: func(cmd *cobra.Command, args []string) error {
		if isDryRun {
			return dryRun(cmd, app, http.MethodDelete, path(args), nil)
		}
		label := noun(args)
		if err := requireConfirmation(yes, label); err != nil {
			return err
		}
		client, err := resolveClient(cmd, app)
		if err != nil {
			return err
		}
		if err := client.DeleteJSON(cmd.Context(), path(args)); err != nil {
			return err
		}
		resolveOutput(cmd, app).Msg("✓ Deleted %s", label)
		return nil
	}}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned delete without sending it")
	return cmd
}
