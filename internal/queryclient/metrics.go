package queryclient

import (
	"context"

	metricsv1 "github.com/optikklabs/proto/gen/go/optikk/query/metrics/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
)

type MetricNameEntry struct {
	Incompatible bool   `json:"incompatible,omitempty"`
	Name         string `json:"name"`
	Type         string `json:"type"`
	Unit         string `json:"unit,omitempty"`
	Description  string `json:"description,omitempty"`
	Temporality  string `json:"temporality"`
	IsMonotonic  bool   `json:"isMonotonic"`
}

type MetricNamesResponse struct {
	Items []MetricNameEntry `json:"items"`
}

type MetricFilter struct {
	Key      string   `json:"key"`
	Operator string   `json:"operator"`
	Values   []string `json:"values"`
}

type MetricQuery struct {
	ID          string         `json:"id"`
	Aggregation string         `json:"aggregation"`
	MetricName  string         `json:"metricName"`
	Where       []MetricFilter `json:"where,omitempty"`
	GroupBy     []string       `json:"groupBy,omitempty"`
}

type MetricsQueryRequest struct {
	StartMs int64         `json:"startMs"`
	EndMs   int64         `json:"endMs"`
	Step    string        `json:"step,omitempty"`
	Queries []MetricQuery `json:"queries"`
}

type MetricSeries struct {
	Tags   map[string]string `json:"tags"`
	Values []*float64        `json:"values"`
}

type MetricQueryResult struct {
	StartMs      int64          `json:"startMs"`
	EndMs        int64          `json:"endMs"`
	TimestampsMs []int64        `json:"timestampsMs"`
	Series       []MetricSeries `json:"series"`
}

type MetricsQueryResponse struct {
	Results map[string]MetricQueryResult `json:"results"`
}

type TagEntry struct {
	Key    string   `json:"key"`
	Values []string `json:"values"`
}

type TagsResponse struct {
	Items []TagEntry `json:"items"`
}

func (c *Client) ListMetricNames(ctx context.Context, startMs, endMs int64, search string, limit int) (*MetricNamesResponse, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := metricsv1.NewMetricsServiceClient(conn).ListMetricNames(rctx, &metricsv1.ListMetricNamesRequest{
		StartMs: startMs, EndMs: endMs, Search: search, Limit: int32(limit),
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MetricsService.ListMetricNames", err)
	}
	items := make([]MetricNameEntry, len(resp.Items))
	for i, e := range resp.Items {
		items[i] = MetricNameEntry{
			Incompatible: e.Incompatible,
			Name:         e.Name,
			Type:         e.Type,
			Unit:         e.Unit,
			Description:  e.Description,
			Temporality:  e.Temporality,
			IsMonotonic:  e.IsMonotonic,
		}
	}
	return &MetricNamesResponse{Items: items}, nil
}

func (c *Client) QueryMetrics(ctx context.Context, req MetricsQueryRequest) (*MetricsQueryResponse, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	queries := make([]*metricsv1.MetricQuery, len(req.Queries))
	for i, q := range req.Queries {
		where := make([]*metricsv1.MetricFilter, len(q.Where))
		for j, w := range q.Where {
			where[j] = &metricsv1.MetricFilter{Key: w.Key, Operator: w.Operator, Values: w.Values}
		}
		queries[i] = &metricsv1.MetricQuery{
			Id: q.ID, Aggregation: q.Aggregation, MetricName: q.MetricName, Where: where, GroupBy: q.GroupBy,
		}
	}
	resp, err := metricsv1.NewMetricsServiceClient(conn).QueryMetrics(rctx, &metricsv1.QueryMetricsRequest{
		StartMs: req.StartMs, EndMs: req.EndMs, Step: req.Step, Queries: queries,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MetricsService.QueryMetrics", err)
	}
	out := make(map[string]MetricQueryResult, len(resp.Results))
	for id, r := range resp.Results {
		series := make([]MetricSeries, len(r.Series))
		for i, s := range r.Series {
			series[i] = MetricSeries{Tags: s.Tags, Values: nullableDoublesFromProto(s.Values)}
		}
		out[id] = MetricQueryResult{
			StartMs: r.StartMs, EndMs: r.EndMs, TimestampsMs: r.TimestampsMs, Series: series,
		}
	}
	return &MetricsQueryResponse{Results: out}, nil
}

func (c *Client) ListTags(ctx context.Context, metricName string, startMs, endMs int64, tagKey string) (*TagsResponse, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := metricsv1.NewMetricsServiceClient(conn).ListMetricTags(rctx, &metricsv1.ListMetricTagsRequest{
		MetricName: metricName, StartMs: startMs, EndMs: endMs, TagKey: tagKey,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "MetricsService.ListMetricTags", err)
	}
	items := make([]TagEntry, len(resp.Items))
	for i, t := range resp.Items {
		items[i] = TagEntry{Key: t.Key, Values: t.Values}
	}
	return &TagsResponse{Items: items}, nil
}
