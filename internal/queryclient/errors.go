package queryclient

import (
	"context"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	errorsv1 "github.com/optikklabs/proto/gen/go/optikk/query/errors/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/dsl"
)

type ErrorGroup struct {
	GroupID           string  `json:"groupId"`
	ServiceName       string  `json:"service"`
	OperationName     string  `json:"operation"`
	StatusMessage     string  `json:"statusMessage"`
	HTTPStatus        *uint16 `json:"httpStatus"`
	ErrorCount        int64   `json:"errorCount"`
	LastOccurrenceMs  int64   `json:"lastOccurrenceMs"`
	FirstOccurrenceMs int64   `json:"firstOccurrenceMs"`
	SampleTraceID     string  `json:"sampleTraceId"`
}

type ErrorGroupDetail struct {
	GroupID           string  `json:"groupId"`
	ServiceName       string  `json:"service"`
	OperationName     string  `json:"operation"`
	HTTPStatus        *uint16 `json:"httpStatus"`
	ErrorCount        int64   `json:"errorCount"`
	LastOccurrenceMs  int64   `json:"lastOccurrenceMs"`
	FirstOccurrenceMs int64   `json:"firstOccurrenceMs"`
	ExceptionType     string  `json:"exceptionType,omitempty"`
}

type ErrorGroupTrace struct {
	TraceID     string  `json:"traceId"`
	SpanID      string  `json:"spanId"`
	TimestampMs int64   `json:"timestampMs"`
	DurationMs  float64 `json:"durationMs"`
	Status      string  `json:"status"`
}

type ErrorLatestOccurrence struct {
	TraceID        string  `json:"traceId"`
	SpanID         string  `json:"spanId"`
	TimestampMs    int64   `json:"timestampMs"`
	DurationMs     float64 `json:"durationMs"`
	StatusMessage  string  `json:"statusMessage"`
	Stacktrace     string  `json:"stacktrace,omitempty"`
	HTTPMethod     string  `json:"httpMethod"`
	HTTPRoute      string  `json:"httpRoute"`
	HTTPStatus     *uint16 `json:"httpStatus"`
	ServiceVersion string  `json:"serviceVersion"`
	Environment    string  `json:"environment"`
	Pod            string  `json:"pod"`
	Host           string  `json:"host"`
}

type ErrorTimeSeriesPoint struct {
	TimestampMs int64 `json:"timestampMs"`
	ErrorCount  int64 `json:"errorCount"`
}

func uint32PtrToUint16(p *uint32) *uint16 {
	if p == nil {
		return nil
	}
	v := uint16(*p)
	return &v
}

func (c *Client) ListErrorGroups(ctx context.Context, startMs, endMs int64, service string, limit int, cursor string) (*Page[ErrorGroup], error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	var services []string
	if service != "" {
		services = []string{service}
	}
	resp, err := errorsv1.NewErrorsServiceClient(conn).QueryErrorGroups(rctx, &errorsv1.QueryErrorGroupsRequest{
		Filters: toProtoTraceFilters(startMs, endMs, dsl.TraceFilters{Services: services}),
		Limit:   int32(limit),
		Cursor:  cursor,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.QueryErrorGroups", err)
	}
	items := make([]ErrorGroup, len(resp.Results))
	for i, eg := range resp.Results {
		items[i] = ErrorGroup{
			GroupID:           eg.GroupId,
			ServiceName:       eg.Service,
			OperationName:     eg.Operation,
			StatusMessage:     eg.StatusMessage,
			HTTPStatus:        uint32PtrToUint16(eg.HttpStatus),
			ErrorCount:        eg.ErrorCount,
			LastOccurrenceMs:  eg.LastOccurrenceMs,
			FirstOccurrenceMs: eg.FirstOccurrenceMs,
			SampleTraceID:     eg.SampleTraceId,
		}
	}
	return &Page[ErrorGroup]{Results: items, PageInfo: fromProtoPageInfo(resp.PageInfo)}, nil
}

func (c *Client) GetErrorGroupDetail(ctx context.Context, startMs, endMs int64, groupID string) (*ErrorGroupDetail, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := errorsv1.NewErrorsServiceClient(conn).GetErrorGroup(rctx, &errorsv1.ErrorGroupRequest{
		GroupId: groupID, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.GetErrorGroup", err)
	}
	return &ErrorGroupDetail{
		GroupID:           resp.GroupId,
		ServiceName:       resp.Service,
		OperationName:     resp.Operation,
		HTTPStatus:        uint32PtrToUint16(resp.HttpStatus),
		ErrorCount:        resp.ErrorCount,
		LastOccurrenceMs:  resp.LastOccurrenceMs,
		FirstOccurrenceMs: resp.FirstOccurrenceMs,
		ExceptionType:     resp.ExceptionType,
	}, nil
}

func (c *Client) GetErrorGroupTraces(ctx context.Context, startMs, endMs int64, groupID string, limit int, cursor string) (*Page[ErrorGroupTrace], error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := errorsv1.NewErrorsServiceClient(conn).GetErrorGroupTraces(rctx, &errorsv1.ErrorGroupTracesRequest{
		GroupId: groupID, StartMs: startMs, EndMs: endMs, Limit: int32(limit), Cursor: cursor,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.GetErrorGroupTraces", err)
	}
	items := make([]ErrorGroupTrace, len(resp.Results))
	for i, tr := range resp.Results {
		items[i] = ErrorGroupTrace{
			TraceID: tr.TraceId, SpanID: tr.SpanId, TimestampMs: tr.TimestampMs, DurationMs: tr.DurationMs, Status: tr.Status,
		}
	}
	return &Page[ErrorGroupTrace]{Results: items, PageInfo: fromProtoPageInfo(resp.PageInfo)}, nil
}

func (c *Client) GetErrorGroupTimeseries(ctx context.Context, startMs, endMs int64, groupID string) ([]ErrorTimeSeriesPoint, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := errorsv1.NewErrorsServiceClient(conn).GetErrorGroupTimeseries(rctx, &errorsv1.ErrorGroupRequest{
		GroupId: groupID, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.GetErrorGroupTimeseries", err)
	}
	items := make([]ErrorTimeSeriesPoint, len(resp.Items))
	for i, p := range resp.Items {
		items[i] = ErrorTimeSeriesPoint{TimestampMs: p.TimestampMs, ErrorCount: p.ErrorCount}
	}
	return items, nil
}

func (c *Client) GetErrorGroupLatest(ctx context.Context, startMs, endMs int64, groupID string) (*ErrorLatestOccurrence, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := errorsv1.NewErrorsServiceClient(conn).GetErrorGroupLatestOccurrence(rctx, &errorsv1.ErrorGroupRequest{
		GroupId: groupID, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.GetErrorGroupLatestOccurrence", err)
	}
	return &ErrorLatestOccurrence{
		TraceID:        resp.TraceId,
		SpanID:         resp.SpanId,
		TimestampMs:    resp.TimestampMs,
		DurationMs:     resp.DurationMs,
		StatusMessage:  resp.StatusMessage,
		Stacktrace:     resp.Stacktrace,
		HTTPMethod:     resp.HttpMethod,
		HTTPRoute:      resp.HttpRoute,
		HTTPStatus:     uint32PtrToUint16(resp.HttpStatus),
		ServiceVersion: resp.ServiceVersion,
		Environment:    resp.Environment,
		Pod:            resp.Pod,
		Host:           resp.Host,
	}, nil
}

func (c *Client) GetErrorAggregate(ctx context.Context, kind string, startMs, endMs int64, f dsl.TraceFilters) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	cli := errorsv1.NewErrorsServiceClient(conn)
	if kind == "overview" {
		resp, err := cli.GetErrorOverview(rctx, toProtoTraceFilters(startMs, endMs, f))
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ErrorsService.GetErrorOverview", err)
		}
		return resp, nil
	}
	resp, err := cli.GetErrorFacets(rctx, toProtoTraceFilters(startMs, endMs, f))
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.GetErrorFacets", err)
	}
	return resp, nil
}

func (c *Client) GetErrorHotspot(ctx context.Context, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := errorsv1.NewErrorsServiceClient(conn).GetErrorHotspot(rctx, &commonv1.TimeRange{StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.GetErrorHotspot", err)
	}
	return resp, nil
}

func (c *Client) GetServiceErrorRate(ctx context.Context, startMs, endMs int64, service string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := errorsv1.NewErrorsServiceClient(conn).GetServiceErrorRate(rctx, &errorsv1.ServiceErrorRateRequest{
		StartMs: startMs, EndMs: endMs, Service: service,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.GetServiceErrorRate", err)
	}
	return resp, nil
}

func (c *Client) GetErrorGroupFacets(ctx context.Context, startMs, endMs int64, groupID string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := errorsv1.NewErrorsServiceClient(conn).GetErrorGroupFacets(rctx, &errorsv1.ErrorGroupRequest{
		GroupId: groupID, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ErrorsService.GetErrorGroupFacets", err)
	}
	return resp, nil
}
