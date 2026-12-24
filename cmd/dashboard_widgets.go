package cmd

import (
	"fmt"
	"net/url"

	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newDashboardWidgetsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "widgets",
		Short: "Manage widgets on dashboard pages",
	}
	cmd.AddCommand(
		newDashboardWidgetsListCmd(app),
		newDashboardWidgetWriteCmd(app, false),
		newDashboardWidgetWriteCmd(app, true),
		newDashboardWidgetDeleteCmd(app),
	)
	return cmd
}

func dashboardWidgetsPath(pageID, widgetID string) string {
	path := "/v1/dashboard-pages/" + url.PathEscape(pageID) + "/dashboards"
	if widgetID != "" {
		path += "/" + url.PathEscape(widgetID)
	}
	return path
}

func newDashboardWidgetsListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list <page-id>",
		Short: "List widgets on a dashboard page",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				return client.GetJSON(cmd.Context(), dashboardWidgetsPath(args[0], ""), nil)
			})
		},
	}
}

func newDashboardWidgetWriteCmd(app *App, update bool) *cobra.Command {
	var file string
	use, short := "create <page-id>", "Create a dashboard widget"
	if update {
		use, short = "update <page-id> <widget-id>", "Update a dashboard widget"
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: short + " from JSON",
		Args: func(cmd *cobra.Command, args []string) error {
			if update {
				return cobra.ExactArgs(2)(cmd, args)
			}
			return cobra.ExactArgs(1)(cmd, args)
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := readJSONInput(cmd, file)
			if err != nil {
				return err
			}
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				if update {
					return client.PutJSON(cmd.Context(), dashboardWidgetsPath(args[0], args[1]), body)
				}
				return client.PostJSON(cmd.Context(), dashboardWidgetsPath(args[0], ""), body)
			})
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON payload file, or - for stdin (required)")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newDashboardWidgetDeleteCmd(app *App) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <page-id> <widget-id>",
		Short: "Delete a dashboard widget",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireConfirmation(yes, fmt.Sprintf("widget %s from page %s", args[1], args[0])); err != nil {
				return err
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			if err := client.DeleteJSON(cmd.Context(), dashboardWidgetsPath(args[0], args[1])); err != nil {
				return err
			}
			resolveOutput(cmd, app).Msg("✓ Deleted widget %s", args[1])
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	return cmd
}
