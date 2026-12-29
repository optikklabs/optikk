package cmd

import "github.com/spf13/cobra"

func newDeploymentsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "deployments",
		Short: "Inspect deployments and compare release health",
		Long:  "List detected deployments and compare traffic, errors, endpoints, and dependencies against the previous version.",
	}
	cmd.AddCommand(
		newDeploymentsListCmd(app),
		newDeploymentDetailCmd(app, "compare <service> <version>", "Compare a deployment with its baseline", ""),
		newDeploymentDetailCmd(app, "traffic <service> <version>", "Compare version traffic over time", "traffic"),
		newDeploymentDetailCmd(app, "errors <service> <version>", "Show new and resolved errors", "errors"),
		newDeploymentDetailCmd(app, "endpoints <service> <version>", "Compare endpoint RED metrics", "endpoints"),
		newDeploymentDetailCmd(app, "dependencies <service> <version>", "Compare dependency RED metrics", "dependencies"),
	)
	return cmd
}

func newDeploymentsListCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List detected deployments",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			result, err := client.ListDeployments(cmd.Context(), startMs, endMs)
			if err != nil {
				return err
			}
			return out.WriteDocument(result)
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newDeploymentDetailCmd(app *App, use, short, kind string) *cobra.Command {
	var from, to, environment string
	var limit int
	cmd := &cobra.Command{
		Use:   use,
		Short: short,
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			var envPtr *string
			if cmd.Flags().Changed("environment") {
				envPtr = &environment
			}
			result, err := client.DeploymentDetail(cmd.Context(), kind, args[0], args[1], startMs, endMs, envPtr, limit)
			if err != nil {
				return err
			}
			return out.WriteDocument(result)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&environment, "environment", "", "deployment environment (required)")
	_ = cmd.MarkFlagRequired("environment")
	if kind == "errors" || kind == "endpoints" || kind == "dependencies" {
		cmd.Flags().IntVar(&limit, "limit", 50, "max comparison rows")
	}
	return cmd
}
