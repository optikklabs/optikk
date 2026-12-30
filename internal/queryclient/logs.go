package queryclient

import (
	"context"
	"errors"
	"io"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	logsv1 "github.com/optikklabs/proto/gen/go/optikk/query/logs/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/dsl"
)

type LogsQueryRequest struct {
	StartMs int64  `json:"startMs"`
	EndMs   int64  `json:"endMs"`
	Limit   int    `json:"limit"`
	Cursor  string `json:"cursor,omitempty"`
	dsl.LogFilters
}

type LogsRangeRequest struct {
	StartMs int64 `json:"startMs"`
	EndMs   int64 `json:"endMs"`
	dsl.LogFilters
}

type Log struct {
	ID                  string             `json:"id"`
	TimestampMs         int64              `json:"timestampMs"`
	ObservedTimestampMs int64              `json:"observedTimestampMs"`
	SeverityText        string             `json:"severityText"`
	SeverityNumber      uint8              `json:"severityNumber"`
	SeverityBucket      uint8              `json:"severityBucket"`
	Body                string             `json:"body"`
	TraceID             string             `json:"traceId"`
	SpanID              string             `json:"spanId"`
	TraceFlags          uint32             `json:"traceFlags"`
	Service             string             `json:"service"`
	Host                string             `json:"host"`
	Pod                 string             `json:"pod"`
	Container           string             `json:"container"`
	Environment         string             `json:"environment"`
	AttributesString    map[string]string  `json:"attributesString,omitempty"`
	AttributesNumber    map[string]float64 `json:"attributesNumber,omitempty"`
	AttributesBool      map[string]bool    `json:"attributesBool,omitempty"`
	ScopeName           string             `json:"scopeName"`
	ScopeVersion        string             `json:"scopeVersion"`
}

func fromProtoLog(l *logsv1.Log) Log {
	if l == nil {
		return Log{}
	}
	return Log{
		ID:                  l.Id,
		TimestampMs:         l.TimestampMs,
		ObservedTimestampMs: l.ObservedTimestampMs,
		SeverityText:        l.SeverityText,
		SeverityNumber:      uint8(l.SeverityNumber),
		SeverityBucket:      uint8(l.SeverityBucket),
		Body:                l.Body,
		TraceID:             l.TraceId,
		SpanID:              l.SpanId,
		TraceFlags:          l.TraceFlags,
		Service:             l.Service,
		Host:                l.Host,
		Pod:                 l.Pod,
		Container:           l.Container,
		Environment:         l.Environment,
		AttributesString:    l.AttributesString,
		AttributesNumber:    l.AttributesNumber,
		AttributesBool:      l.AttributesBool,
		ScopeName:           l.ScopeName,
		ScopeVersion:        l.ScopeVersion,
	}
}

func (c *Client) SearchLogs(ctx context.Context, req LogsQueryRequest) (*Page[Log], error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := logsv1.NewLogsServiceClient(conn).QueryLogs(rctx, &logsv1.QueryLogsRequest{
		Filters: toProtoLogFilters(req.StartMs, req.EndMs, req.LogFilters),
		Limit:   int32(req.Limit),
		Cursor:  req.Cursor,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LogsService.QueryLogs", err)
	}
	items := make([]Log, len(resp.Results))
	for i, l := range resp.Results {
		items[i] = fromProtoLog(l)
	}
	return &Page[Log]{Results: items, PageInfo: fromProtoPageInfo(resp.PageInfo)}, nil
}

func (c *Client) LogFacets(ctx context.Context, req LogsRangeRequest) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := logsv1.NewLogsServiceClient(conn).GetLogFacets(rctx, toProtoLogFilters(req.StartMs, req.EndMs, req.LogFilters))
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LogsService.GetLogFacets", err)
	}
	return resp, nil
}

func (c *Client) LogSummary(ctx context.Context, req LogsRangeRequest) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := logsv1.NewLogsServiceClient(conn).GetLogSummary(rctx, toProtoLogFilters(req.StartMs, req.EndMs, req.LogFilters))
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LogsService.GetLogSummary", err)
	}
	return resp, nil
}

func (c *Client) LogTrend(ctx context.Context, req LogsRangeRequest) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := logsv1.NewLogsServiceClient(conn).GetLogTrend(rctx, toProtoLogFilters(req.StartMs, req.EndMs, req.LogFilters))
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LogsService.GetLogTrend", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func (c *Client) SuggestLogs(ctx context.Context, startMs, endMs int64, field, prefix string, limit int) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := logsv1.NewLogsServiceClient(conn).SuggestLogs(rctx, &commonv1.SuggestRequest{
		StartMs: startMs, EndMs: endMs, Field: field, Prefix: prefix, Limit: int32(limit),
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LogsService.SuggestLogs", err)
	}
	return map[string]any{"items": resp.Items}, nil
}

func (c *Client) LogsByTrace(ctx context.Context, traceID string, startMs, endMs int64, limit int) ([]Log, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := logsv1.NewLogsServiceClient(conn).GetLogsByTrace(rctx, &logsv1.GetLogsByTraceRequest{
		TraceId: traceID, StartMs: startMs, EndMs: endMs, Limit: int32(limit),
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LogsService.GetLogsByTrace", err)
	}
	items := make([]Log, len(resp.Items))
	for i, l := range resp.Items {
		items[i] = fromProtoLog(l)
	}
	return items, nil
}

func (c *Client) GetLog(ctx context.Context, id string, startMs, endMs int64) (Log, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return Log{}, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := logsv1.NewLogsServiceClient(conn).GetLog(rctx, &logsv1.GetLogRequest{
		Id: id, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return Log{}, clierr.FromGRPC(c.target, "LogsService.GetLog", err)
	}
	return fromProtoLog(resp), nil
}

func (c *Client) TailLogs(ctx context.Context, f dsl.LogFilters, resumeCursor string, pollMs int, onLog func(Log, string) error) (string, error) {
	conn, own, err := c.streamConn()
	if err != nil {
		return resumeCursor, err
	}
	if own {
		defer func() { _ = conn.Close() }()
	}
	stream, err := logsv1.NewLogsServiceClient(conn).TailLogs(ctx, &logsv1.TailLogsRequest{
		Filters:        toProtoLogFilters(0, 0, f),
		ResumeCursor:   resumeCursor,
		PollIntervalMs: int32(pollMs),
	})
	if err != nil {
		return resumeCursor, clierr.FromGRPC(c.target, "LogsService.TailLogs", err)
	}
	cursor := resumeCursor
	for {
		ev, err := stream.Recv()
		if errors.Is(err, io.EOF) {
			return cursor, nil
		}
		if err != nil {
			return cursor, clierr.FromGRPC(c.target, "LogsService.TailLogs", err)
		}
		if ev.Cursor != "" {
			cursor = ev.Cursor
		}
		if ev.Heartbeat || ev.Log == nil {
			continue
		}
		if err := onLog(fromProtoLog(ev.Log), cursor); err != nil {
			return cursor, err
		}
	}
}
