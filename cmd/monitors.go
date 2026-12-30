package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"time"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/clitime"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newMonitorsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "monitors",
		Aliases: []string{"mon"},
		Short:   "Manage monitors and alerts",
	}
	cmd.AddCommand(
		newMonitorsListCmd(app),
		newMonitorsGetCmd(app),
		newMonitorsCreateCmd(app),
		newMonitorsUpdateCmd(app),
		newMonitorsDeleteCmd(app),
		newMonitorsMuteCmd(app),
		newMonitorsUnmuteCmd(app),
		newMonitorsAckCmd(app),
		newMonitorsTestCmd(app),
		newMonitorEventsCmd(app),
		newMonitorWindowCmd(app, "series <id>", "Show a monitor evaluation series", "series"),
		newMonitorWindowCmd(app, "status-timeline <id>", "Show monitor status bands", "status-timeline"),
		newMonitorActivityCmd(app),
		newMonitorWatchCmd(app),
	)
	return cmd
}

func newMonitorWatchCmd(app *App) *cobra.Command {
	var monitorID int64
	var pollMs int
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Stream live monitor events",
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			var idPtr *int64
			if monitorID > 0 {
				idPtr = &monitorID
			}
			out := resolveOutput(cmd, app)
			sinceMs := time.Now().Add(-time.Minute).UnixMilli()
			for {
				sinceMs, err = client.WatchMonitorEvents(cmd.Context(), idPtr, sinceMs, pollMs, func(ev queryclient.MonitorEvent, _ int64) error {
					if out.Format == output.FormatJSON || out.Format == output.FormatYAML || app.AgentMode {
						writeNDJSON(out.Out, ev)
						return nil
					}
					_, werr := fmt.Fprintf(out.Out, "%s  [%d] %-20s %-10s %s\n",
						time.UnixMilli(ev.StartedAtMs).Format("15:04:05"), ev.MonitorID, ev.MonitorName, ev.Kind, ev.Note)
					return werr
				})
				if cmd.Context().Err() != nil {
					return nil
				}
				if err != nil {
					return err
				}
			}
		},
	}
	cmd.Flags().Int64Var(&monitorID, "id", 0, "optional monitor id to watch")
	cmd.Flags().IntVar(&pollMs, "poll-ms", 2000, "server poll interval in milliseconds (1000-10000)")
	return cmd
}

func newMonitorsListCmd(app *App) *cobra.Command {
	var status, monType, priority, search, cursor string
	var limit int
	var muted bool

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List monitors",
		Example: `  optikk monitors list --status triggered`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)

			var mutedFilter *bool
			if cmd.Flags().Changed("muted") {
				mutedFilter = &muted
			}
			monitors, err := client.ListMonitors(cmd.Context(), status, monType, priority, search, mutedFilter, limit, cursor)
			if err != nil {
				return err
			}

			headers := []string{"ID", "NAME", "TYPE", "STATUS", "PRIORITY", "MUTED"}
			return writePage(out, headers, monitors, func(m queryclient.Monitor) []string {
				muted := "no"
				if m.MutedUntilMs != nil && *m.MutedUntilMs > time.Now().UnixMilli() {
					muted = "yes"
				}
				return []string{
					fmt.Sprintf("%d", m.ID),
					m.Name,
					m.Type,
					m.Status,
					m.Priority,
					muted,
				}
			})
		},
	}

	cmd.Flags().StringVar(&status, "status", "", "filter by status (e.g. triggered, ok)")
	cmd.Flags().StringVar(&monType, "type", "", "filter by type")
	cmd.Flags().StringVar(&priority, "priority", "", "filter by priority")
	cmd.Flags().StringVarP(&search, "search", "q", "", "search monitors by name")
	cmd.Flags().IntVar(&limit, "limit", 50, "max results")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor from previous response")
	cmd.Flags().BoolVar(&muted, "muted", false, "filter by muted state")
	return cmd
}

func newMonitorsGetCmd(app *App) *cobra.Command {
	return &cobra.Command{
		Use:   "get <id>",
		Short: "Get monitor details",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			mon, err := client.GetMonitor(cmd.Context(), id)
			if err != nil {
				return err
			}
			return out.WriteDocument(mon)
		},
	}
}

func newMonitorsCreateCmd(app *App) *cobra.Command {
	var file string
	var isDryRun bool

	cmd := &cobra.Command{
		Use:     "create",
		Short:   "Create a monitor from a JSON file",
		Example: `  optikk monitors create --file monitor.json`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			data, err := os.ReadFile(file)
			if err != nil {
				return fmt.Errorf("reading file: %w", err)
			}
			var spec queryclient.MonitorSpec
			if err := json.Unmarshal(data, &spec); err != nil {
				return fmt.Errorf("parsing monitor file: %w", err)
			}
			if isDryRun {
				return dryRun(cmd, app, "MonitorsService.CreateMonitor", spec)
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			mon, err := client.CreateMonitor(cmd.Context(), spec)
			if err != nil {
				return err
			}
			return out.Success(mon, "✓ Created monitor %d: %s", mon.ID, mon.Name)
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON file with monitor definition (required)")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "validate input and print the planned request without sending it")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newMonitorsUpdateCmd(app *App) *cobra.Command {
	var file string
	var isDryRun bool

	cmd := &cobra.Command{
		Use:   "update <id>",
		Short: "Update a monitor from a JSON file",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(file)
			if err != nil {
				return fmt.Errorf("reading file: %w", err)
			}
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			var spec queryclient.MonitorSpec
			if err := json.Unmarshal(data, &spec); err != nil {
				return fmt.Errorf("parsing monitor file: %w", err)
			}
			if isDryRun {
				return dryRun(cmd, app, "MonitorsService.UpdateMonitor", map[string]any{"id": id, "spec": spec})
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			mon, err := client.UpdateMonitor(cmd.Context(), id, spec)
			if err != nil {
				return err
			}
			return out.Success(mon, "✓ Updated monitor %d: %s", mon.ID, mon.Name)
		},
	}

	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON file with monitor definition (required)")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "validate input and print the planned request without sending it")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}

func newMonitorsDeleteCmd(app *App) *cobra.Command {
	var yes, isDryRun bool

	cmd := &cobra.Command{
		Use:   "delete <id>",
		Short: "Delete a monitor",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, "MonitorsService.DeleteMonitor", map[string]any{"id": id})
			}
			if err := requireConfirmation(yes, fmt.Sprintf("monitor %d", id)); err != nil {
				return err
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			if err := client.DeleteMonitor(cmd.Context(), id); err != nil {
				return err
			}
			return out.Success(map[string]any{"id": id, "action": "deleted"}, "✓ Deleted monitor %d", id)
		},
	}

	cmd.Flags().BoolVar(&yes, "yes", false, "confirm deletion")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned delete without sending it")
	return cmd
}

func newMonitorsMuteCmd(app *App) *cobra.Command {
	var duration string
	var isDryRun bool

	cmd := &cobra.Command{
		Use:     "mute <id>",
		Short:   "Mute a monitor for a duration",
		Args:    cobra.ExactArgs(1),
		Example: `  optikk monitors mute 5 --duration 1h`,
		RunE: func(cmd *cobra.Command, args []string) error {
			d, err := time.ParseDuration(duration)
			if err != nil || d <= 0 {
				return clierr.New(clierr.Usage, "invalid --duration: "+duration, "use a positive duration like 30m, 1h, or 2h30m")
			}
			durationSec := int(d.Seconds())
			if durationSec <= 0 {
				return clierr.New(clierr.Usage, "--duration must be at least 1s", "")
			}
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, "MonitorsService.MuteMonitor", map[string]any{"id": id, "durationSec": durationSec})
			}

			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			if err := client.MuteMonitor(cmd.Context(), id, durationSec); err != nil {
				return err
			}
			return out.Success(map[string]any{"id": id, "action": "muted"}, "✓ Muted monitor %d for %s", id, duration)
		},
	}

	cmd.Flags().StringVar(&duration, "duration", "1h", "mute duration (1h, 30m, etc.)")
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	return cmd
}

func newMonitorsUnmuteCmd(app *App) *cobra.Command {
	var isDryRun bool
	cmd := &cobra.Command{
		Use:   "unmute <id>",
		Short: "Unmute a monitor",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, "MonitorsService.UnmuteMonitor", map[string]any{"id": id})
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			if err := client.UnmuteMonitor(cmd.Context(), id); err != nil {
				return err
			}
			return out.Success(map[string]any{"id": id, "action": "unmuted"}, "✓ Unmuted monitor %d", id)
		},
	}
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	return cmd
}

func newMonitorsAckCmd(app *App) *cobra.Command {
	var isDryRun bool
	cmd := &cobra.Command{
		Use:   "ack <id>",
		Short: "Acknowledge a triggered monitor",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, "MonitorsService.AckMonitor", map[string]any{"id": id})
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			if err := client.AckMonitor(cmd.Context(), id); err != nil {
				return err
			}
			return out.Success(map[string]any{"id": id, "action": "acknowledged"}, "✓ Acknowledged monitor %d", id)
		},
	}
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	return cmd
}

func newMonitorsTestCmd(app *App) *cobra.Command {
	var isDryRun bool
	cmd := &cobra.Command{
		Use:   "test <id>",
		Short: "Run a test evaluation of a monitor",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id, err := parsePositiveID(args[0])
			if err != nil {
				return err
			}
			if isDryRun {
				return dryRun(cmd, app, "MonitorsService.TestMonitor", map[string]any{"id": id})
			}
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)
			result, err := client.TestMonitor(cmd.Context(), id)
			if err != nil {
				return err
			}
			return out.WriteDocument(result)
		},
	}
	cmd.Flags().BoolVar(&isDryRun, "dry-run", false, "print the planned request without sending it")
	return cmd
}

func newMonitorEventsCmd(app *App) *cobra.Command {
	var limit int
	cmd := &cobra.Command{Use: "events <id>", Short: "List recent events for a monitor", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parsePositiveID(args[0])
		if err != nil {
			return err
		}
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
			return client.ListMonitorEvents(cmd.Context(), id, limit)
		})
	}}
	cmd.Flags().IntVar(&limit, "limit", 20, "max events")
	return cmd
}

func newMonitorWindowCmd(app *App, use, short, suffix string) *cobra.Command {
	var window string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		id, err := parsePositiveID(args[0])
		if err != nil {
			return err
		}
		duration, err := time.ParseDuration(window)
		if err != nil || duration <= 0 {
			return fmt.Errorf("invalid --window %q: use a positive Go duration such as 30m or 24h", window)
		}
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
			return client.MonitorWindow(cmd.Context(), suffix, id, duration.Milliseconds())
		})
	}}
	cmd.Flags().StringVar(&window, "window", "24h", "lookback duration")
	return cmd
}

func newMonitorActivityCmd(app *App) *cobra.Command {
	var since string
	var limit int
	cmd := &cobra.Command{Use: "activity", Short: "List recent activity across all monitors", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		var sinceMs int64
		if since != "" {
			var err error
			sinceMs, err = clitime.Parse(since, time.Now())
			if err != nil {
				return fmt.Errorf("invalid --since: %w", err)
			}
		}
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
			return client.MonitorActivity(cmd.Context(), sinceMs, limit)
		})
	}}
	cmd.Flags().StringVar(&since, "since", "24h", "activity lookback (relative time, ISO8601, or epoch-ms)")
	cmd.Flags().IntVar(&limit, "limit", 20, "max events")
	return cmd
}
