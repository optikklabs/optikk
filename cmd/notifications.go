package cmd

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newNotificationsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "notifications",
		Short: "Manage notification integrations and routing",
	}
	cmd.AddCommand(
		newSimpleGetCmd(app, "integrations", "List available notification integrations", "/v1/notifications/integrations"),
		newNotificationResourceCmd(app, notificationResource{name: "channels", singular: "channel", supportsTest: true}),
		newNotificationResourceCmd(app, notificationResource{name: "policies", singular: "policy"}),
		newNotificationResourceCmd(app, notificationResource{name: "templates", singular: "template"}),
	)
	return cmd
}

type notificationResource struct {
	name         string
	singular     string
	supportsTest bool
}

func (r notificationResource) path(id string) string {
	path := "/v1/notifications/" + r.name
	if id != "" {
		path += "/" + url.PathEscape(id)
	}
	return path
}

func newNotificationResourceCmd(app *App, resource notificationResource) *cobra.Command {
	cmd := &cobra.Command{Use: resource.name, Short: "Manage notification " + resource.name}
	cmd.AddCommand(
		newSimpleGetCmd(app, "list", "List notification "+resource.name, resource.path("")),
		newFileWriteCmd(app, "create", "Create a notification "+resource.singular, 0, http.MethodPost, func([]string) string { return resource.path("") }),
		newFileWriteCmd(app, "update <id>", "Update a notification "+resource.singular, 1, http.MethodPatch, func(args []string) string { return resource.path(args[0]) }),
		newConfirmedDeleteCmd(app, "delete <id>", "Delete a notification "+resource.singular, 1,
			func(args []string) string { return resource.singular + " " + args[0] },
			func(args []string) string { return resource.path(args[0]) },
		),
	)
	if resource.supportsTest {
		var isDryRun bool
		testCmd := &cobra.Command{
			Use:   "test <id>",
			Short: fmt.Sprintf("Send a test through a notification %s", resource.singular),
			Args:  cobra.ExactArgs(1),
			RunE: func(cmd *cobra.Command, args []string) error {
				if isDryRun {
					return dryRun(cmd, app, http.MethodPost, resource.path(args[0])+"/test", map[string]any{})
				}
				return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
					return client.PostJSON(cmd.Context(), resource.path(args[0])+"/test", map[string]any{})
				})
			},
		}
		testCmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
		cmd.AddCommand(testCmd)
	}
	return cmd
}
