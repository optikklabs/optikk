package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/optikklabs/optikk/v2/internal/clitime"
	"github.com/optikklabs/optikk/v2/internal/dsl"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newLogsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "logs",
		Short: "Search, tail, and inspect logs",
	}
	cmd.AddCommand(
		newLogsSearchCmd(app),
		newLogsTailCmd(app),
		newLogsGetCmd(app),
		newSuggestCmd(app, "logs"),
		newLogsTraceCmd(app),
		newLogsAggCmd(app, "facets", "Show facet counts over matching logs", (*queryclient.Client).LogFacets),
		newLogsAggCmd(app, "summary", "Show aggregate summary stats over matching logs", (*queryclient.Client).LogSummary),
		newLogsAggCmd(app, "trend", "Show the log volume trend over matching logs", (*queryclient.Client).LogTrend),
	)
	return cmd
}

func newLogsTailCmd(app *App) *cobra.Command {
	var query string
	var pollMs int
	cmd := &cobra.Command{
		Use:     "tail",
		Short:   "Stream live logs matching a DSL query",
		Example: `  optikk logs tail --query "severity_text:ERROR service:api"`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			var filters dsl.LogFilters
			if query != "" {
				filters, err = parseFilters(query, dsl.LogKnownFields, dsl.MapToLogFilters)
				if err != nil {
					return err
				}
			}
			out := resolveOutput(cmd, app)
			cursor := ""
			for {
				cursor, err = client.TailLogs(cmd.Context(), filters, cursor, pollMs, func(l queryclient.Log, _ string) error {
					if out.Format == output.FormatJSON || out.Format == output.FormatYAML || app.AgentMode {
						writeNDJSON(out.Out, l)
						return nil
					}
					_, werr := fmt.Fprintf(out.Out, "%s  %-16s %-5s  %s\n",
						time.UnixMilli(l.TimestampMs).Format("15:04:05.000"), l.Service, l.SeverityText, l.Body)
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
	cmd.Flags().StringVarP(&query, "query", "q", "", "DSL filter expression")
	cmd.Flags().IntVar(&pollMs, "poll-ms", 2000, "server poll interval in milliseconds (1000-10000)")
	return cmd
}

func newLogsTraceCmd(app *App) *cobra.Command {
	var limit int
	var from, to string
	cmd := &cobra.Command{
		Use:     "trace <trace-id>",
		Short:   "Show all logs for a trace",
		Example: "  optikk logs trace 4bf92f3577b34da6a3ce929d0e0e4736 --from 1h",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			startMs, endMs, err := clitime.ParseRange(from, to, time.Now())
			if err != nil {
				return err
			}
			logs, err := client.LogsByTrace(cmd.Context(), args[0], startMs, endMs, limit)
			if err != nil {
				return err
			}
			return output.WriteItems(resolveOutput(cmd, app),
				[]string{"TIMESTAMP", "SERVICE", "SEVERITY", "BODY"}, logs, logRow)
		},
	}
	addRangeFlags(cmd, &from, &to)
	cmd.Flags().IntVar(&limit, "limit", 1000, "max results (server caps at 5000)")
	return cmd
}

func logRow(l queryclient.Log) []string {
	body := l.Body
	if len(body) > 120 {
		body = body[:117] + "..."
	}
	return []string{
		time.UnixMilli(l.TimestampMs).Format("15:04:05.000"),
		l.Service,
		l.SeverityText,
		body,
	}
}

func newLogsAggCmd(app *App, use, short string, fn func(*queryclient.Client, context.Context, queryclient.LogsRangeRequest) (any, error)) *cobra.Command {
	var query, from, to string
	cmd := &cobra.Command{
		Use:     use,
		Short:   short,
		Example: fmt.Sprintf(`  optikk logs %s --query "severity_text:ERROR" --from 1h`, use),
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, out, startMs, endMs, err := setupRange(cmd, app, from, to)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			req := queryclient.LogsRangeRequest{StartMs: startMs, EndMs: endMs}
			if query != "" {
				req.LogFilters, err = parseFilters(query, dsl.LogKnownFields, dsl.MapToLogFilters)
				if err != nil {
					return err
				}
			}
			resp, err := fn(client, cmd.Context(), req)
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}
	cmd.Flags().StringVarP(&query, "query", "q", "", "DSL filter expression")
	addRangeFlags(cmd, &from, &to)
	return cmd
}

func newLogsSearchCmd(app *App) *cobra.Command {
	var query, from, to, cursor string
	var limit int

	cmd := &cobra.Command{
		Use:     "search",
		Short:   "Search logs by query",
		Example: `  optikk logs search --query "severity_text:ERROR service:api" --from 15m --limit 50`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := resolveClient(cmd, app)
			if err != nil {
				return err
			}
			defer func() { _ = client.Close() }()
			out := resolveOutput(cmd, app)

			startMs, endMs, err := clitime.ParseRange(from, to, time.Now())
			if err != nil {
				return err
			}

			req := queryclient.LogsQueryRequest{
				StartMs: startMs,
				EndMs:   endMs,
				Limit:   limit,
				Cursor:  cursor,
			}

			if query != "" {
				req.LogFilters, err = parseFilters(query, dsl.LogKnownFields, dsl.MapToLogFilters)
				if err != nil {
					return err
				}
			}

			resp, err := client.SearchLogs(cmd.Context(), req)
			if err != nil {
				return err
			}

			headers := []string{"TIMESTAMP", "SERVICE", "SEVERITY", "BODY"}
			return writePage(out, headers, resp, logRow)
		},
	}

	cmd.Flags().StringVarP(&query, "query", "q", "", `DSL filter (e.g. "severity_text:ERROR")`)
	cmd.Flags().StringVar(&from, "from", "1h", "start time (1h, 15m, 7d, ISO8601, epoch-ms)")
	cmd.Flags().StringVar(&to, "to", "now", "end time")
	cmd.Flags().IntVar(&limit, "limit", 20, "max results")
	cmd.Flags().StringVar(&cursor, "cursor", "", "pagination cursor from previous response")
	return cmd
}
