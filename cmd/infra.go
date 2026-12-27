package cmd

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/optikklabs/optikk/internal/output"
	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newInfraCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "infra",
		Short: "Inspect host, node, and pod infrastructure",
		Long:  "Query the infrastructure API — hosts, Kubernetes nodes, pods, and CPU/memory averages.",
	}
	cmd.AddCommand(
		newInfraHostsCmd(app),
		newInfraNodesCmd(app),
		newInfraPodsCmd(app),
		newInfraAverageCmd(app, "cpu-average", "Show average CPU utilization", "cpu"),
		newInfraAverageCmd(app, "memory-average", "Show average memory utilization", "memory"),
		newInfraRangeDetailCmd(app, "host <host>", "Show host metadata and health", "hosts", false),
		newInfraRangeDetailCmd(app, "host-series <host>", "Show a host metric series", "hosts", true),
		newInfraRangeDetailCmd(app, "pod <pod>", "Show pod metadata and RED health", "pods", false),
		newInfraRangeDetailCmd(app, "pod-series <pod>", "Show a pod metric series", "pods", true),
		newInfraNodeSummaryCmd(app),
		newInfraNodeServicesCmd(app),
	)
	return cmd
}

func newInfraHostsCmd(app *App) *cobra.Command {
	var from, to, service string
	cmd := &cobra.Command{
		Use:     "hosts",
		Short:   "List host-level saturation and RED metrics",
		Example: `  optikk infra hosts --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			rows, err := client.ListHosts(cmd.Context(), startMs, endMs, service)
			if err != nil {
				return err
			}
			headers := []string{"HOST", "CPU%", "MEM%", "DISK%", "SATURATION", "STATUS"}
			return output.WriteItems(out, headers, rows, func(h queryclient.Host) []string {
				return []string{
					h.Host,
					formatOptional("%.1f", h.CPU),
					formatOptional("%.1f", h.Mem),
					formatOptional("%.1f", h.Disk),
					formatOptional("%.2f", h.Saturation),
					h.Status,
				}
			})
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&service, "service", "", "filter to hosts running one service")
	return cmd
}

func newInfraNodesCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{
		Use:     "nodes",
		Short:   "List Kubernetes node-level aggregates",
		Example: `  optikk infra nodes --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			rows, err := client.ListNodes(cmd.Context(), startMs, endMs)
			if err != nil {
				return err
			}
			headers := []string{"HOST", "PODS", "REQUESTS", "ERRORS", "ERR%", "P95 ms"}
			return output.WriteItems(out, headers, rows, func(n queryclient.InfraNode) []string {
				return []string{
					n.Host,
					fmt.Sprintf("%d", n.PodCount),
					fmt.Sprintf("%d", n.RequestCount),
					fmt.Sprintf("%d", n.ErrorCount),
					formatOptional("%.2f", n.ErrorRate),
					fmt.Sprintf("%.1f", n.P95Ms),
				}
			})
		},
	}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newInfraPodsCmd(app *App) *cobra.Command {
	var from, to, host string
	cmd := &cobra.Command{
		Use:     "pods",
		Short:   "List pod-level RED aggregates",
		Example: `  optikk infra pods --from 1h`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			rows, err := client.ListFleetPods(cmd.Context(), startMs, endMs, host)
			if err != nil {
				return err
			}
			headers := []string{"POD", "HOST", "SERVICES", "REQUESTS", "ERRORS", "P95 ms"}
			return output.WriteItems(out, headers, rows, func(p queryclient.FleetPod) []string {
				return []string{
					p.Pod,
					p.Host,
					strings.Join(p.Services, ","),
					fmt.Sprintf("%d", p.RequestCount),
					fmt.Sprintf("%d", p.ErrorCount),
					fmt.Sprintf("%.1f", p.P95Ms),
				}
			})
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().StringVar(&host, "host", "", "filter pods to one host")
	return cmd
}

func newInfraAverageCmd(app *App, use, short, kind string) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/infrastructure/"+kind+"/avg", queryclient.RangeParams(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newInfraRangeDetailCmd(app *App, use, short, kind string, series bool) *cobra.Command {
	var from, to, metric string
	cmd := &cobra.Command{
		Use: use, Short: short, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			path := "/v1/infrastructure/" + kind + "/" + url.PathEscape(args[0])
			if series {
				path += "/series"
			} else {
				path += "/overview"
			}
			params := queryclient.RangeParams(startMs, endMs)
			if series {
				params.Set("metric", metric)
			}
			result, err := client.GetJSON(cmd.Context(), path, params)
			if err != nil {
				return err
			}
			return out.WriteDocument(result)
		},
	}
	addRangeFlags(cmd, &from, &to)
	if series {
		cmd.Flags().StringVar(&metric, "metric", "", "metric group (required)")
		_ = cmd.MarkFlagRequired("metric")
	}
	return cmd
}

func newInfraNodeSummaryCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "node-summary", Short: "Summarize infrastructure node health", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		result, err := client.GetJSON(cmd.Context(), "/v1/infrastructure/nodes/summary", queryclient.RangeParams(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newInfraNodeServicesCmd(app *App) *cobra.Command {
	var from, to string
	cmd := &cobra.Command{Use: "node-services <host>", Short: "List services running on a node", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
		if err != nil {
			return err
		}
		path := "/v1/infrastructure/nodes/" + url.PathEscape(args[0]) + "/services"
		result, err := client.GetJSON(cmd.Context(), path, queryclient.RangeParams(startMs, endMs))
		if err != nil {
			return err
		}
		return out.WriteDocument(result)
	}}
	addRangeFlags(cmd, &from, &to)
	return cmd
}
