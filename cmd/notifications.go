package cmd

import (
	"fmt"

	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newNotificationsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "notifications",
		Short: "Manage notification integrations and routing",
	}
	cmd.AddCommand(
		newSimpleGetCmd(app, "integrations", "List available notification integrations", func(c *queryclient.Client, cmd *cobra.Command) (any, error) {
			return c.ListNotificationIntegrations(cmd.Context())
		}),
		newNotificationChannelsCmd(app),
		newNotificationPoliciesCmd(app),
		newNotificationTemplatesCmd(app),
	)
	return cmd
}

func newNotificationChannelsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "channels", Short: "Manage notification channels"}
	var isDryRun bool
	testCmd := &cobra.Command{
		Use:   "test <id>",
		Short: "Send a test through a notification channel",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, "NotificationsService.TestChannel", map[string]any{"id": id})
			}
			return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
				return client.TestChannel(cmd.Context(), id)
			})
		},
	}
	testCmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	cmd.AddCommand(
		newSimpleGetCmd(app, "list", "List notification channels", func(c *queryclient.Client, cmd *cobra.Command) (any, error) {
			return c.ListChannels(cmd.Context())
		}),
		newTypedFileWriteCmd(app, "create", "Create a notification channel", 0, "NotificationsService.CreateChannel",
			func(c *queryclient.Client, cmd *cobra.Command, _ []string, body queryclient.ChannelInput) (any, error) {
				return c.CreateChannel(cmd.Context(), body)
			}),
		newTypedFileWriteCmd(app, "update <id>", "Update a notification channel", 1, "NotificationsService.UpdateChannel",
			func(c *queryclient.Client, cmd *cobra.Command, args []string, body queryclient.ChannelInput) (any, error) {
				id, err := parsePositiveID(args[0])
				if err != nil {
					return nil, err
				}
				return c.UpdateChannel(cmd.Context(), id, body)
			}),
		newConfirmedDeleteCmd(app, "delete <id>", "Delete a notification channel", 1, "NotificationsService.DeleteChannel",
			func(args []string) string { return "channel " + args[0] },
			func(c *queryclient.Client, cmd *cobra.Command, args []string) error {
				id, err := parsePositiveID(args[0])
				if err != nil {
					return err
				}
				return c.DeleteChannel(cmd.Context(), id)
			}),
		testCmd,
	)
	return cmd
}

func newNotificationPoliciesCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "policies", Short: "Manage notification policies"}
	cmd.AddCommand(
		newSimpleGetCmd(app, "list", "List notification policies", func(c *queryclient.Client, cmd *cobra.Command) (any, error) {
			return c.ListPolicies(cmd.Context())
		}),
		newTypedFileWriteCmd(app, "create", "Create a notification policy", 0, "NotificationsService.CreatePolicy",
			func(c *queryclient.Client, cmd *cobra.Command, _ []string, body queryclient.PolicyInput) (any, error) {
				return c.CreatePolicy(cmd.Context(), body)
			}),
		newTypedFileWriteCmd(app, "update <id>", "Update a notification policy", 1, "NotificationsService.UpdatePolicy",
			func(c *queryclient.Client, cmd *cobra.Command, args []string, body queryclient.PolicyInput) (any, error) {
				id, err := parsePositiveID(args[0])
				if err != nil {
					return nil, err
				}
				return c.UpdatePolicy(cmd.Context(), id, body)
			}),
		newConfirmedDeleteCmd(app, "delete <id>", "Delete a notification policy", 1, "NotificationsService.DeletePolicy",
			func(args []string) string { return "policy " + args[0] },
			func(c *queryclient.Client, cmd *cobra.Command, args []string) error {
				id, err := parsePositiveID(args[0])
				if err != nil {
					return err
				}
				return c.DeletePolicy(cmd.Context(), id)
			}),
	)
	return cmd
}

func newNotificationTemplatesCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{Use: "templates", Short: "Manage notification templates"}
	cmd.AddCommand(
		newSimpleGetCmd(app, "list", "List notification templates", func(c *queryclient.Client, cmd *cobra.Command) (any, error) {
			return c.ListTemplates(cmd.Context())
		}),
		newTypedFileWriteCmd(app, "create", "Create a notification template", 0, "NotificationsService.CreateTemplate",
			func(c *queryclient.Client, cmd *cobra.Command, _ []string, body queryclient.TemplateInput) (any, error) {
				return c.CreateTemplate(cmd.Context(), body)
			}),
		newTypedFileWriteCmd(app, "update <id>", "Update a notification template", 1, "NotificationsService.UpdateTemplate",
			func(c *queryclient.Client, cmd *cobra.Command, args []string, body queryclient.TemplateInput) (any, error) {
				id, err := parsePositiveID(args[0])
				if err != nil {
					return nil, err
				}
				return c.UpdateTemplate(cmd.Context(), id, body)
			}),
		newConfirmedDeleteCmd(app, "delete <id>", "Delete a notification template", 1, "NotificationsService.DeleteTemplate",
			func(args []string) string { return fmt.Sprintf("template %s", args[0]) },
			func(c *queryclient.Client, cmd *cobra.Command, args []string) error {
				id, err := parsePositiveID(args[0])
				if err != nil {
					return err
				}
				return c.DeleteTemplate(cmd.Context(), id)
			}),
	)
	return cmd
}
