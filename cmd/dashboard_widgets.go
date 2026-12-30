package cmd

import (
	"fmt"

	"github.com/optikklabs/optikk/v2/internal/queryclient"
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
		newTypedFileWriteCmd(app, "create <page-id>", "Create a dashboard widget", 1, "DashboardsService.CreateWidget",
			func(c *queryclient.Client, cmd *cobra.Command, args []string, body queryclient.CreateWidgetRequest) (any, error) {
				pageID, err := parsePositiveID(args[0])
				if err != nil {
					return nil, err
				}
				return c.CreateWidget(cmd.Context(), pageID, body)
			}),
		newTypedFileWriteCmd(app, "update <page-id> <widget-id>", "Update a dashboard widget", 2, "DashboardsService.UpdateWidget",
			func(c *queryclient.Client, cmd *cobra.Command, args []string, body queryclient.CreateWidgetRequest) (any, error) {
				pageID, err := parsePositiveID(args[0])
				if err != nil {
					return nil, err
				}
				widgetID, err := parsePositiveID(args[1])
				if err != nil {
					return nil, err
				}
				return c.UpdateWidget(cmd.Context(), pageID, widgetID, body)
			}),
		newConfirmedDeleteCmd(app, "delete <page-id> <widget-id>", "Delete a dashboard widget", 2, "DashboardsService.DeleteWidget",
			func(args []string) string { return fmt.Sprintf("widget %s from page %s", args[1], args[0]) },
			func(c *queryclient.Client, cmd *cobra.Command, args []string) error {
				pageID, err := parsePositiveID(args[0])
				if err != nil {
					return err
				}
				widgetID, err := parsePositiveID(args[1])
				if err != nil {
					return err
				}
				return c.DeleteWidget(cmd.Context(), pageID, widgetID)
			}),
	)
	return cmd
}
