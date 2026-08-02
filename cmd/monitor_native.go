package cmd

import (
	"fmt"
	"net/url"
	"strconv"
	"time"

	"github.com/optikklabs/optikk/internal/clitime"
	"github.com/optikklabs/optikk/internal/queryclient"
	"github.com/spf13/cobra"
)

func newMonitorNativeCommands(app *App) []*cobra.Command {
	return []*cobra.Command{
		newMonitorEventsCmd(app),
		newMonitorWindowCmd(app, "series <id>", "Show a monitor evaluation series", "series"),
		newMonitorWindowCmd(app, "status-timeline <id>", "Show monitor status bands", "status-timeline"),
		newMonitorActivityCmd(app),
	}
}

func newMonitorEventsCmd(app *App) *cobra.Command {
	var limit int
	cmd := &cobra.Command{Use: "events <id>", Short: "List recent events for a monitor", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		params := url.Values{"limit": {strconv.Itoa(limit)}}
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
			return client.GetJSON(cmd.Context(), "/v1/monitors/"+url.PathEscape(args[0])+"/events", params)
		})
	}}
	cmd.Flags().IntVar(&limit, "limit", 20, "max events")
	return cmd
}

func newMonitorWindowCmd(app *App, use, short, suffix string) *cobra.Command {
	var window string
	cmd := &cobra.Command{Use: use, Short: short, Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		duration, err := time.ParseDuration(window)
		if err != nil || duration <= 0 {
			return fmt.Errorf("invalid --window %q: use a positive Go duration such as 30m or 24h", window)
		}
		params := url.Values{"windowMs": {strconv.FormatInt(duration.Milliseconds(), 10)}}
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
			return client.GetJSON(cmd.Context(), "/v1/monitors/"+url.PathEscape(args[0])+"/"+suffix, params)
		})
	}}
	cmd.Flags().StringVar(&window, "window", "24h", "lookback duration")
	return cmd
}

func newMonitorActivityCmd(app *App) *cobra.Command {
	var since string
	var limit int
	cmd := &cobra.Command{Use: "activity", Short: "List recent activity across all monitors", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		params := url.Values{"limit": {strconv.Itoa(limit)}}
		if since != "" {
			sinceMs, err := clitime.Parse(since, time.Now())
			if err != nil {
				return fmt.Errorf("invalid --since: %w", err)
			}
			params.Set("since", strconv.FormatInt(sinceMs, 10))
		}
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
			return client.GetJSON(cmd.Context(), "/v1/monitors/activity", params)
		})
	}}
	cmd.Flags().StringVar(&since, "since", "24h", "activity lookback (relative time, ISO8601, or epoch-ms)")
	cmd.Flags().IntVar(&limit, "limit", 20, "max events")
	return cmd
}
