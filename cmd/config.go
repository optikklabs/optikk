package cmd

import (
	"bufio"
	"fmt"
	"io"

	"github.com/optikklabs/optikk/v2/internal/apiclient"
	"github.com/optikklabs/optikk/v2/internal/endpoint"
	"github.com/spf13/cobra"
)

const configKeys = "grpc_addr, tenant_id"

func newConfigCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "config",
		Aliases: []string{"cfg"},
		Short:   "Inspect and switch CLI contexts",
	}
	cmd.AddCommand(
		newConfigInitCmd(),
		newConfigShowCmd(app),
		newConfigGetContextsCmd(),
		newConfigSetContextCmd(),
		newConfigUseContextCmd(),
		newConfigCurrentContextCmd(),
		newConfigSetCmd(),
		newConfigUnsetCmd(),
		newConfigDeleteContextCmd(),
	)
	return cmd
}

func newConfigCurrentContextCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "current-context",
		Short: "Print the active context's name",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			name, err := apiclient.CurrentContextName()
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), name)
			return err
		},
	}
}

func newConfigSetCmd() *cobra.Command {
	var context string
	cmd := &cobra.Command{
		Use:     "set <key> <value>",
		Short:   "Set one field on a context (" + configKeys + ")",
		Args:    cobra.ExactArgs(2),
		Example: "  optikk config set grpc_addr grpc.optikk.in:443\n  optikk config set tenant_id 42",
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := targetContext(context)
			if err != nil {
				return err
			}
			if err := apiclient.SetContextValue(name, args[0], args[1]); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "context %q: %s = %s\n", name, args[0], args[1])
			return err
		},
	}
	cmd.Flags().StringVar(&context, "context", "", "context to modify (default: the active one)")
	return cmd
}

func newConfigUnsetCmd() *cobra.Command {
	var context string
	cmd := &cobra.Command{
		Use:     "unset <key>",
		Short:   "Clear one field on a context (" + configKeys + ")",
		Args:    cobra.ExactArgs(1),
		Example: "  optikk config unset tenant_id",
		RunE: func(cmd *cobra.Command, args []string) error {
			name, err := targetContext(context)
			if err != nil {
				return err
			}
			if err := apiclient.UnsetContextValue(name, args[0]); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "context %q: %s cleared\n", name, args[0])
			return err
		},
	}
	cmd.Flags().StringVar(&context, "context", "", "context to modify (default: the active one)")
	return cmd
}

func newConfigDeleteContextCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "delete-context <name>",
		Short:   "Delete a context and its cached session",
		Args:    cobra.ExactArgs(1),
		Aliases: []string{"unset-context"},
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := apiclient.DeleteContext(args[0]); err != nil {
				return err
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "deleted context %q\n", args[0])
			return err
		},
	}
}

func targetContext(name string) (string, error) {
	if name != "" {
		return name, nil
	}
	return apiclient.CurrentContextName()
}

func newConfigInitCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "init",
		Short: "Initialize a new CLI context interactively",
		RunE: func(cmd *cobra.Command, _ []string) error {
			in := bufio.NewReader(cmd.InOrStdin())
			addr, err := promptIfEmpty(cmd, in, "gRPC address ["+endpoint.GRPCAddr+"]", "")
			if err != nil {
				return err
			}
			if addr == "" {
				addr = endpoint.GRPCAddr
			}
			if addr, err = endpoint.Resolve(addr, ""); err != nil {
				return err
			}
			name, err := promptIfEmpty(cmd, in, "Context name [default]", "")
			if err != nil {
				return err
			}
			if name == "" {
				name = "default"
			}
			if err := apiclient.SetContext(name, addr, 0); err != nil {
				return err
			}
			_, err = fmt.Fprintf(cmd.OutOrStdout(), "✓ Context %q saved. Run `optikk login` to authenticate.\n", name)
			return err
		},
	}
}

type configShowDoc struct {
	Context       string `json:"context,omitempty"`
	GRPCAddr      string `json:"grpc_addr"`
	GRPCAddrError string `json:"grpc_addr_error,omitempty"`
	TenantID      int64  `json:"tenant_id"`
	Authenticated bool   `json:"authenticated"`
}

func newConfigShowCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:     "show",
		Aliases: []string{"view"},
		Short:   "Print the active context",
		RunE: func(cmd *cobra.Command, _ []string) error {
			ctx, err := apiclient.CurrentContext()
			if err != nil {
				return err
			}
			name, _ := apiclient.CurrentContextName()
			doc := configShowDoc{Context: name, TenantID: ctx.TenantID, Authenticated: hasSession(ctx)}
			if target, err := app.API(); err != nil {
				doc.GRPCAddr = ctx.GRPCAddr
				doc.GRPCAddrError = firstLine(err)
			} else {
				doc.GRPCAddr = target
			}
			return writeResult(cmd, app, doc, func(w io.Writer) {
				addrLine := doc.GRPCAddr
				if doc.GRPCAddrError != "" {
					addrLine = fmt.Sprintf("%s (unusable — %s)", doc.GRPCAddr, doc.GRPCAddrError)
				}
				_, _ = fmt.Fprintf(w, "grpc_addr:     %s\n", addrLine)
				_, _ = fmt.Fprintf(w, "tenant_id:     %d\n", doc.TenantID)
				_, _ = fmt.Fprintf(w, "authenticated: %t\n", doc.Authenticated)
			})
		},
	}
}

func newConfigGetContextsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "get-contexts",
		Aliases: []string{"contexts"},
		Short:   "List all contexts (current marked with *)",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			names, contexts, current, err := apiclient.ListContexts()
			if err != nil {
				return err
			}
			w := cmd.OutOrStdout()
			if len(names) == 0 {
				_, err := fmt.Fprintln(w, "no contexts yet; create one with: optikk config set-context <name> --grpc-addr <host:port>")
				return err
			}
			if _, err := fmt.Fprintf(w, "%-2s %-12s %-28s %-8s %s\n", "", "NAME", "GRPC_ADDR", "TENANT_ID", "AUTH"); err != nil {
				return err
			}
			for _, name := range names {
				marker := ""
				if name == current {
					marker = "*"
				}
				c := contexts[name]
				if _, err := fmt.Fprintf(w, "%-2s %-12s %-28s %-8d %t\n", marker, name, c.GRPCAddr, c.TenantID, hasSession(c)); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

func newConfigSetContextCmd() *cobra.Command {
	var grpcAddr string
	var tenantID int64
	cmd := &cobra.Command{
		Use:   "set-context <name>",
		Short: "Create or update a context",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := apiclient.SetContext(args[0], grpcAddr, tenantID); err != nil {
				return err
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "context %q saved. Switch with: optikk config use-context %s\n", args[0], args[0])
			return err
		},
	}
	cmd.Flags().StringVar(&grpcAddr, "grpc-addr", "", "query gRPC TLS address for this context")
	cmd.Flags().Int64Var(&tenantID, "tenant-id", 0, "default tenant for x-tenant-id in this context")
	return cmd
}

func newConfigUseContextCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "use-context <name>",
		Short: "Switch the active context",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := apiclient.UseContext(args[0]); err != nil {
				return err
			}
			_, err := fmt.Fprintf(cmd.OutOrStdout(), "switched to context %q\n", args[0])
			return err
		},
	}
}
