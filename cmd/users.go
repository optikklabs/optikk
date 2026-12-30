package cmd

import (
	"fmt"
	"io"
	"strconv"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/spf13/cobra"
)

// adminClient builds an API client from the cached admin session.
func adminClient(cmd *cobra.Command, app *App) (*apiclient.Client, error) {
	apiBase, err := app.API()
	if err != nil {
		return nil, err
	}
	token, err := resolveToken(cmd, app)
	if err != nil {
		return nil, clierr.New(clierr.Auth, "not authenticated",
			"run: optikk login (or set OPTIKK_TOKEN)")
	}
	c := apiclient.New(apiBase)
	c.SetToken(token)
	return c, nil
}

func newUsersCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "users",
		Aliases: []string{"user", "member", "members"},
		Short:   "Manage your tenant's users",
	}
	cmd.AddCommand(newUsersAddCmd(app), newUsersListCmd(app), newUsersRoleCmd(app), newUsersRemoveCmd(app))
	return cmd
}

func newUsersRoleCmd(app *App) *cobra.Command {
	var role string
	var isDryRun bool
	cmd := &cobra.Command{Use: "set-role <id>", Short: "Change a tenant member's role", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parsePositiveID(args[0])
		if err != nil {
			return err
		}
		if role != "admin" && role != "member" {
			return clierr.New(clierr.Usage, "--role must be admin or member", "")
		}
		if isDryRun {
			return dryRun(cmd, app, "UsersService.UpdateUserRole", map[string]any{"id": id, "role": role})
		}
		client, err := adminClient(cmd, app)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		user, err := client.UpdateUserRole(cmd.Context(), id, role)
		if err != nil {
			return err
		}
		return resolveOutput(cmd, app).WriteDocument(user)
	}}
	cmd.Flags().StringVar(&role, "role", "", "new role: admin|member (required)")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	_ = cmd.MarkFlagRequired("role")
	return cmd
}

func newUsersRemoveCmd(app *App) *cobra.Command {
	var yes, isDryRun bool
	cmd := &cobra.Command{Use: "remove <id>", Aliases: []string{"delete"}, Short: "Remove a tenant member", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parsePositiveID(args[0])
		if err != nil {
			return err
		}
		if isDryRun {
			return dryRun(cmd, app, "UsersService.RemoveUser", map[string]any{"id": id})
		}
		if err := requireConfirmation(yes, "user "+args[0]); err != nil {
			return err
		}
		client, err := adminClient(cmd, app)
		if err != nil {
			return err
		}
		defer func() { _ = client.Close() }()
		if err := client.RemoveUser(cmd.Context(), id); err != nil {
			return err
		}
		return resolveOutput(cmd, app).Success(map[string]any{"id": id, "action": "removed"}, "✓ Removed user %d", id)
	}}
	cmd.Flags().BoolVar(&yes, "yes", false, "confirm removal")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned delete without sending it")
	return cmd
}

// userDoc is the machine-readable result of `users add`.
type userDoc struct {
	UserID   int64  `json:"user_id"`
	Email    string `json:"email"`
	Name     string `json:"name"`
	Role     string `json:"role,omitempty"`
	TenantID int64  `json:"tenant_id"`
	// Invited is true when no password was set: the server emails the user a
	// set-password link instead.
	Invited bool `json:"invited"`
}

func newUsersAddCmd(app *App) *cobra.Command {
	var password, name, role string
	var isDryRun bool
	cmd := &cobra.Command{
		Use:     "add <email>",
		Aliases: []string{"create", "invite"},
		Short:   "Add a user to your tenant",
		Long: "Creates a user in your tenant (admin only). Without --password the server\n" +
			"emails the user a set-password link, making this an invite.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			email := args[0]
			if name == "" {
				name = email
			}
			if isDryRun {
				body := map[string]any{"email": email, "name": name, "role": role, "passwordSet": password != ""}
				return dryRun(cmd, app, "UsersService.CreateUser", body)
			}
			client, err := adminClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			user, err := client.CreateUser(cmd.Context(), apiclient.CreateUserRequest{
				Email: email, Name: name, Password: password, Role: role,
			})
			if err != nil {
				return err
			}
			doc := userDoc{
				UserID: user.ID, Email: user.Email, Name: user.Name,
				Role: user.Role, TenantID: user.TenantID, Invited: password == "",
			}
			return writeResult(cmd, app, doc, func(w io.Writer) {
				_, _ = fmt.Fprintf(w, "✓ Added %s (user id %d) to tenant %d\n", doc.Email, doc.UserID, doc.TenantID)
				if doc.Invited {
					_, _ = fmt.Fprintln(w, "  They will receive an email with a set-password link.")
				}
			})
		},
	}
	cmd.Flags().StringVar(&password, "password", "", "user password (omit to email a set-password link)")
	cmd.Flags().StringVar(&name, "name", "", "user display name (default: email)")
	cmd.Flags().StringVar(&role, "role", "", "user role: admin|member (default: member)")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	return cmd
}

func newUsersListCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List your tenant's users",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := adminClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			users, err := client.ListUsers(cmd.Context())
			if err != nil {
				return err
			}
			return output.WriteItems(resolveOutput(cmd, app),
				[]string{"ID", "EMAIL", "NAME", "ROLE", "ACTIVE"}, users,
				func(u apiclient.User) []string {
					return []string{strconv.FormatInt(u.ID, 10), u.Email, u.Name, u.Role, strconv.FormatBool(u.Active)}
				})
		},
	}
}
