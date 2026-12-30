package cmd

import (
	"fmt"
	"time"

	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/clitime"
	"github.com/optikklabs/optikk/v2/internal/output"
	"github.com/optikklabs/optikk/v2/internal/queryclient"
	"github.com/spf13/cobra"
)

func newMetricsCmd(app *App) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "metrics",
		Short: "List, query, and inspect metrics",
		Long:  "List metric names, run timeseries queries, and list tags.",
	}
	cmd.AddCommand(
		newMetricsListCmd(app),
		newMetricsQueryCmd(app),
		newMetricsTagsCmd(app),
		newMetricsQueryFileCmd(app),
	)
	return cmd
}

func newMetricsListCmd(app *App) *cobra.Command {
	var from, to, search string
	var limit int

	cmd := &cobra.Command{
		Use:     "list",
		Short:   "List available metric names",
		Example: `  optikk metrics list --from 1h --search cpu --limit 100`,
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

			resp, err := client.ListMetricNames(cmd.Context(), startMs, endMs, search, limit)
			if err != nil {
				return err
			}

			headers := []string{"NAME", "TYPE", "UNIT", "DESCRIPTION"}
			return output.WriteItems(out, headers, resp.Items, func(m queryclient.MetricNameEntry) []string {
				if m.Incompatible {
					return []string{m.Name, "mixed", "", "Incompatible metric definitions"}
				}
				return []string{m.Name, m.Type, m.Unit, m.Description}
			})
		},
	}

	cmd.Flags().StringVar(&from, "from", "1h", "start time")
	cmd.Flags().StringVar(&to, "to", "now", "end time")
	cmd.Flags().StringVar(&search, "search", "", "filter metric names by substring")
	cmd.Flags().IntVar(&limit, "limit", 500, "max metric names to return (1-1000)")
	return cmd
}

func newMetricsQueryCmd(app *App) *cobra.Command {
	var from, to, metric, aggregation, step string
	var groupBy []string

	cmd := &cobra.Command{
		Use:     "query",
		Short:   "Execute a metrics timeseries query",
		Example: `  optikk metrics query --metric system.cpu.usage --aggregation avg --from 1h`,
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

			if aggregation == "" {
				names, err := client.ListMetricNames(cmd.Context(), startMs, endMs, metric, 1)
				if err != nil {
					return err
				}
				for _, entry := range names.Items {
					if entry.Name == metric {
						if entry.Incompatible {
							return clierr.New(clierr.Usage, "incompatible metric definitions", "select a metric with consistent type, unit and temporality")
						}
						aggregation = "avg"
						if entry.Temporality == "Cumulative" && entry.IsMonotonic {
							aggregation = "rate"
						}
						break
					}
				}
				if aggregation == "" {
					return clierr.New(clierr.Usage, "metric kind unavailable", "specify --aggregation")
				}
			}
			req := queryclient.MetricsQueryRequest{
				StartMs: startMs,
				EndMs:   endMs,
				Step:    step,
				Queries: []queryclient.MetricQuery{
					{
						ID:          "a",
						Aggregation: aggregation,
						MetricName:  metric,
						GroupBy:     groupBy,
					},
				},
			}

			resp, err := client.QueryMetrics(cmd.Context(), req)
			if err != nil {
				return err
			}
			return out.WriteDocument(resp)
		},
	}

	cmd.Flags().StringVar(&metric, "metric", "", "metric name (required)")
	cmd.Flags().StringVar(&aggregation, "aggregation", "", "aggregation function (avg, sum, min, max, count, rate, histogram p50/p95/p99)")
	cmd.Flags().StringVar(&from, "from", "1h", "start time")
	cmd.Flags().StringVar(&to, "to", "now", "end time")
	cmd.Flags().StringVar(&step, "step", "", "time bucket step (auto if empty)")
	cmd.Flags().StringSliceVar(&groupBy, "group-by", nil, "tag keys to group by")
	_ = cmd.MarkFlagRequired("metric")
	return cmd
}

func newMetricsTagsCmd(app *App) *cobra.Command {
	var from, to, tagKey string

	cmd := &cobra.Command{
		Use:     "tags <metricName>",
		Short:   "List tags for a metric",
		Args:    cobra.ExactArgs(1),
		Example: `  optikk metrics tags system.cpu.usage --from 1h`,
		RunE: func(cmd *cobra.Command, args []string) error {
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

			resp, err := client.ListTags(cmd.Context(), args[0], startMs, endMs, tagKey)
			if err != nil {
				return err
			}

			headers := []string{"KEY", "VALUES"}
			return output.WriteItems(out, headers, resp.Items, func(t queryclient.TagEntry) []string {
				vals := fmt.Sprintf("%v", t.Values)
				if len(vals) > 80 {
					vals = vals[:77] + "..."
				}
				return []string{t.Key, vals}
			})
		},
	}

	cmd.Flags().StringVar(&from, "from", "1h", "start time")
	cmd.Flags().StringVar(&to, "to", "now", "end time")
	cmd.Flags().StringVar(&tagKey, "tag-key", "", "return values for one tag key")
	return cmd
}

func newMetricsQueryFileCmd(app *App) *cobra.Command {
	var file string
	cmd := &cobra.Command{Use: "query-file", Short: "Execute a multi-query metrics request from JSON", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		var rawReq struct {
			StartMs int64  `json:"startMs"`
			EndMs   int64  `json:"endMs"`
			Step    string `json:"step,omitempty"`
			Queries []struct {
				ID          string `json:"id"`
				Aggregation string `json:"aggregation"`
				MetricName  string `json:"metricName"`
				Where       []struct {
					Key      string `json:"key"`
					Operator string `json:"operator"`
					Value    any    `json:"value"`
				} `json:"where,omitempty"`
				GroupBy []string `json:"groupBy,omitempty"`
			} `json:"queries"`
		}
		if err := readJSONInto(cmd, file, &rawReq); err != nil {
			return err
		}
		queries := make([]queryclient.MetricQuery, len(rawReq.Queries))
		for i, q := range rawReq.Queries {
			where := make([]queryclient.MetricFilter, len(q.Where))
			for j, w := range q.Where {
				var vals []string
				switch v := w.Value.(type) {
				case string:
					vals = []string{v}
				case []any:
					for _, item := range v {
						if s, ok := item.(string); ok {
							vals = append(vals, s)
						} else {
							return clierr.New(clierr.Usage, fmt.Sprintf("metric filter %q values must be strings", w.Key), "")
						}
					}
				default:
					return clierr.New(clierr.Usage, fmt.Sprintf("metric filter %q value must be a string or list of strings", w.Key), "")
				}
				where[j] = queryclient.MetricFilter{Key: w.Key, Operator: w.Operator, Values: vals}
			}
			queries[i] = queryclient.MetricQuery{
				ID: q.ID, Aggregation: q.Aggregation, MetricName: q.MetricName, Where: where, GroupBy: q.GroupBy,
			}
		}
		req := queryclient.MetricsQueryRequest{
			StartMs: rawReq.StartMs, EndMs: rawReq.EndMs, Step: rawReq.Step, Queries: queries,
		}
		return writeJSONRequest(cmd, app, func(client *queryclient.Client) (any, error) {
			return client.QueryMetrics(cmd.Context(), req)
		})
	}}
	cmd.Flags().StringVarP(&file, "file", "f", "", "JSON query file, or - for stdin (required)")
	_ = cmd.MarkFlagRequired("file")
	return cmd
}
