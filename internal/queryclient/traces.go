package queryclient

import (
	"context"
	"errors"
	"io"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	tracesv1 "github.com/optikklabs/proto/gen/go/optikk/query/traces/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/dsl"
)

type TracesQueryRequest struct {
	StartMs int64  `json:"startMs"`
	EndMs   int64  `json:"endMs"`
	Limit   int    `json:"limit"`
	Cursor  string `json:"cursor,omitempty"`
	dsl.TraceFilters
}

type Trace struct {
	Incomplete     bool     `json:"incomplete,omitempty"`
	TraceID        string   `json:"traceId"`
	StartMs        int64    `json:"startMs"`
	EndMs          int64    `json:"endMs"`
	DurationMs     float64  `json:"durationMs"`
	RootService    string   `json:"rootService"`
	RootOperation  string   `json:"rootOperation"`
	RootStatus     string   `json:"rootStatus,omitempty"`
	RootHTTPMethod string   `json:"rootHttpMethod,omitempty"`
	RootHTTPStatus string   `json:"rootHttpStatus,omitempty"`
	RootEndpoint   string   `json:"rootEndpoint,omitempty"`
	Environment    string   `json:"environment,omitempty"`
	SpanCount      uint32   `json:"spanCount"`
	HasError       bool     `json:"hasError"`
	ErrorCount     uint32   `json:"errorCount"`
	ServiceSet     []string `json:"serviceSet"`
}

type TracesTrendRequest struct {
	StartMs int64 `json:"startMs"`
	EndMs   int64 `json:"endMs"`
	dsl.TraceFilters
}

func fromProtoTrace(t *tracesv1.Trace) Trace {
	if t == nil {
		return Trace{}
	}
	return Trace{
		Incomplete:     t.Incomplete,
		TraceID:        t.TraceId,
		StartMs:        t.StartMs,
		EndMs:          t.EndMs,
		DurationMs:     t.DurationMs,
		RootService:    t.RootService,
		RootOperation:  t.RootOperation,
		RootStatus:     t.RootStatus,
		RootHTTPMethod: t.RootHttpMethod,
		RootHTTPStatus: t.RootHttpStatus,
		RootEndpoint:   t.RootEndpoint,
		Environment:    t.Environment,
		SpanCount:      t.SpanCount,
		HasError:       t.HasError,
		ErrorCount:     t.ErrorCount,
		ServiceSet:     t.ServiceSet,
	}
}

func (c *Client) SearchTraces(ctx context.Context, req TracesQueryRequest) (*Page[Trace], error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := tracesv1.NewTracesServiceClient(conn).QueryTraces(rctx, &tracesv1.QueryTracesRequest{
		Filters: toProtoTraceFilters(req.StartMs, req.EndMs, req.TraceFilters),
		Limit:   int32(req.Limit),
		Cursor:  req.Cursor,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "TracesService.QueryTraces", err)
	}
	items := make([]Trace, len(resp.Results))
	for i, t := range resp.Results {
		items[i] = fromProtoTrace(t)
	}
	return &Page[Trace]{Results: items, PageInfo: fromProtoPageInfo(resp.PageInfo)}, nil
}

func (c *Client) GetTraceRange(ctx context.Context, traceID string, startMs, endMs int64) (map[string]any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	d, err := tracesv1.NewTracesServiceClient(conn).GetTrace(rctx, &tracesv1.GetTraceRequest{
		TraceId: traceID, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "TracesService.GetTrace", err)
	}
	return traceDetailMap(d), nil
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

func traceDetailMap(d *tracesv1.TraceDetail) map[string]any {
	return map[string]any{
		"summary":      d.Summary,
		"spans":        nonNil(d.Spans),
		"criticalPath": nonNil(d.CriticalPath),
		"errorPath":    nonNil(d.ErrorPath),
		"serviceMap":   fromProtoTopology(d.ServiceMap),
		"errors":       nonNil(d.Errors),
	}
}

func (c *Client) TraceFacets(ctx context.Context, req TracesTrendRequest) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := tracesv1.NewTracesServiceClient(conn).GetTraceFacets(rctx, toProtoTraceFilters(req.StartMs, req.EndMs, req.TraceFilters))
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "TracesService.GetTraceFacets", err)
	}
	return resp, nil
}

func (c *Client) TraceTrend(ctx context.Context, req TracesTrendRequest) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := tracesv1.NewTracesServiceClient(conn).GetTraceTrend(rctx, toProtoTraceFilters(req.StartMs, req.EndMs, req.TraceFilters))
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "TracesService.GetTraceTrend", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func (c *Client) SuggestTraces(ctx context.Context, startMs, endMs int64, field, prefix string, limit int) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := tracesv1.NewTracesServiceClient(conn).SuggestTraces(rctx, &commonv1.SuggestRequest{
		StartMs: startMs, EndMs: endMs, Field: field, Prefix: prefix, Limit: int32(limit),
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "TracesService.SuggestTraces", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func (c *Client) GetSpanEvents(ctx context.Context, traceID string, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := tracesv1.NewTracesServiceClient(conn).GetSpanEvents(rctx, &tracesv1.GetTraceRequest{
		TraceId: traceID, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "TracesService.GetSpanEvents", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func (c *Client) GetSpanAttributes(ctx context.Context, traceID, spanID string, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := tracesv1.NewTracesServiceClient(conn).GetSpanAttributes(rctx, &tracesv1.GetSpanAttributesRequest{
		TraceId: traceID, SpanId: spanID, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "TracesService.GetSpanAttributes", err)
	}
	return resp, nil
}

func (c *Client) GetRelatedTraces(ctx context.Context, traceID, service, operation string, startMs, endMs int64, limit int) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := tracesv1.NewTracesServiceClient(conn).GetRelatedTraces(rctx, &tracesv1.GetRelatedTracesRequest{
		TraceId: traceID, StartMs: startMs, EndMs: endMs, Service: service, Operation: operation, Limit: int32(limit),
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "TracesService.GetRelatedTraces", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func (c *Client) TailTraces(ctx context.Context, f dsl.TraceFilters, resumeCursor string, pollMs int, onTrace func(Trace, string) error) (string, error) {
	conn, own, err := c.streamConn()
	if err != nil {
		return resumeCursor, err
	}
	if own {
		defer func() { _ = conn.Close() }()
	}
	stream, err := tracesv1.NewTracesServiceClient(conn).TailTraces(ctx, &tracesv1.TailTracesRequest{
		Filters:        toProtoTraceFilters(0, 0, f),
		ResumeCursor:   resumeCursor,
		PollIntervalMs: int32(pollMs),
	})
	if err != nil {
		return resumeCursor, clierr.FromGRPC(c.target, "TracesService.TailTraces", err)
	}
	cursor := resumeCursor
	for {
		ev, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return cursor, nil
		}
		if err != nil {
			return cursor, clierr.FromGRPC(c.target, "TracesService.TailTraces", err)
		}
		if ev.Cursor != "" {
			cursor = ev.Cursor
		}
		if ev.Heartbeat || ev.Trace == nil {
			continue
		}
		if err := onTrace(fromProtoTrace(ev.Trace), cursor); err != nil {
			return cursor, err
		}
	}
}
