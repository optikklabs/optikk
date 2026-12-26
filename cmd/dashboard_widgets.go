package cmd

import (
	"fmt"
	"net/http"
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
		&cobra.Command{
			Use:   "list <page-id>",
			Short: "List widgets on a dashboard page",
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				id, err := parsePositiveID(args[0])
				if err != nil {
					return err
				}
				return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
					return client.ListWidgets(cmd.Context(), id)
				})
			},
		},
		newFileWriteCmd(app, "create <page-id>", "Create a dashboard widget", 1, http.MethodPost, func(args []string) string {
			return dashboardWidgetsPath(args[0], "")
		}),
		newFileWriteCmd(app, "update <page-id> <widget-id>", "Update a dashboard widget", 2, http.MethodPatch, func(args []string) string {
			return dashboardWidgetsPath(args[0], args[1])
		}),
		newConfirmedDeleteCmd(app, "delete <page-id> <widget-id>", "Delete a dashboard widget", 2,
			func(args []string) string { return fmt.Sprintf("widget %s from page %s", args[1], args[0]) },
			func(args []string) string { return dashboardWidgetsPath(args[0], args[1]) },
		),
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
