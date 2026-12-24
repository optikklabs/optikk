package cmd

import (
	"fmt"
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
		newNotificationIntegrationsCmd(app),
		newNotificationResourceCmd(app, notificationResource{name: "channels", singular: "channel", supportsTest: true}),
		newNotificationResourceCmd(app, notificationResource{name: "policies", singular: "policy"}),
		newNotificationResourceCmd(app, notificationResource{name: "templates", singular: "template"}),
	)
	return cmd
}

func newNotificationIntegrationsCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "integrations",
		Short: "List available notification integrations",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				return client.GetJSON(cmd.Context(), "/v1/notifications/integrations", nil)
			})
		},
	}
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
		newNotificationListCmd(app, resource),
		newNotificationWriteCmd(app, resource, false),
		newNotificationWriteCmd(app, resource, true),
		newNotificationDeleteCmd(app, resource),
	)
	if resource.supportsTest {
		cmd.AddCommand(newNotificationTestCmd(app, resource))
	}
	return cmd
}

func newNotificationListCmd(app *App, resource notificationResource) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List notification " + resource.name,
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				return client.GetJSON(cmd.Context(), resource.path(""), nil)
			})
		},
	}
}

func newNotificationWriteCmd(app *App, resource notificationResource, update bool) *cobra.Command {
	var file string
	use, short := "create", "Create a notification "+resource.singular
	if update {
		use, short = "update <id>", "Update a notification "+resource.singular
	}
	cmd := &cobra.Command{
		Use:   use,
		Short: short + " from JSON",
		Args: func(cmd *cobra.Command, args []string) error {
			if update {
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
				if update {
					return client.PutJSON(cmd.Context(), resource.path(args[0]), body)
				}
				return client.PostJSON(cmd.Context(), resource.path(""), body)
			})
		},
	}
	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON payload file, or - for stdin (required)")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newNotificationDeleteCmd(app *App, resource notificationResource) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a notification " + resource.singular,
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireConfirmation(yes, resource.singular+" "+args[0]); err != nil {
				return err
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			if err := client.DeleteJSON(cmd.Context(), resource.path(args[0])); err != nil {
				return err
			}
			resolveOutput(cmd, app).Msg("✓ Deleted %s %s", resource.singular, args[0])
			return nil
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	return cmd
}

func newNotificationTestCmd(app *App, resource notificationResource) *cobra.Command {
	return &cobra.Command{
		Use:   "test <id>",
		Short: fmt.Sprintf("Send a test through a notification %s", resource.singular),
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				return client.PostJSON(cmd.Context(), resource.path(args[0])+"/test", map[string]any{})
			})
		},
	}
}
