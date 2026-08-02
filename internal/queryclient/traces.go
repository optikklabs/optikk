package queryclient

import (
	"context"
	"fmt"
	"net/url"

	"github.com/optikklabs/optikk/internal/dsl"
)

// TracesQueryRequest mirrors query/internal/modules/traces/explorer.QueryRequest.
type TracesQueryRequest struct {
	StartTime int64  `json:"startTime"`
	EndTime   int64  `json:"endTime"`
	Limit     int    `json:"limit"`
	Cursor    string `json:"cursor,omitempty"`

	dsl.TraceFilters
}

// Trace is a single trace search result.
type Trace struct {
	TraceID       string   `json:"traceId"`
	RootService   string   `json:"rootService"`
	RootOperation string   `json:"rootOperation"`
	RootStatus    string   `json:"rootStatus"`
	StartMs       uint64   `json:"startMs"`
	DurationMs    float64  `json:"durationMs"`
	SpanCount     uint32   `json:"spanCount"`
	HasError      bool     `json:"hasError"`
	ServiceSet    []string `json:"serviceSet,omitempty"`
}

// PageInfo carries cursor-based pagination state.
type PageInfo struct {
	HasMore    bool   `json:"hasMore"`
	NextCursor string `json:"nextCursor,omitempty"`
	Limit      int    `json:"limit"`
}

// TracesQueryResponse wraps trace search results.
type TracesQueryResponse struct {
	Results  []Trace  `json:"results"`
	PageInfo PageInfo `json:"pageInfo"`
}

// TracesTrendRequest mirrors query/internal/modules/traces/explorer.TrendRequest.
type TracesTrendRequest struct {
	StartTime int64 `json:"startTime"`
	EndTime   int64 `json:"endTime"`

	dsl.TraceFilters
}

// SearchTraces queries traces matching the given filters.
func (c *Client) SearchTraces(ctx context.Context, req TracesQueryRequest) (*TracesQueryResponse, error) {
	var resp TracesQueryResponse
	if err := c.do(ctx, "POST", "/v1/traces/query", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetTrace returns the full span tree for a trace.
func (c *Client) GetTrace(ctx context.Context, traceID string) (any, error) {
	var resp any
	if err := c.do(ctx, "GET", "/v1/traces/"+url.PathEscape(traceID), nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetTraceRange returns the consolidated trace detail for an explicit range.
func (c *Client) GetTraceRange(ctx context.Context, traceID string, startMs, endMs int64) (any, error) {
	return c.GetJSON(ctx, "/v1/traces/"+url.PathEscape(traceID), rangeParams(startMs, endMs))
}

// TraceFacets returns facet counts for matching traces.
func (c *Client) TraceFacets(ctx context.Context, req TracesTrendRequest) (any, error) {
	var resp any
	if err := c.do(ctx, "POST", "/v1/traces/facets", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// TraceTrend returns volume/error/duration trend data for matching traces.
func (c *Client) TraceTrend(ctx context.Context, req TracesTrendRequest) (any, error) {
	var resp any
	if err := c.do(ctx, "POST", "/v1/traces/trend", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// traceSubresource GETs an analytical sub-resource of a trace as raw JSON.
func (c *Client) traceSubresource(ctx context.Context, traceID, sub string) (any, error) {
	var resp any
	if err := c.do(ctx, "GET", "/v1/traces/"+url.PathEscape(traceID)+"/"+sub, nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// CriticalPath returns the critical path through a trace.
func (c *Client) CriticalPath(ctx context.Context, traceID string) (any, error) {
	return c.traceSubresource(ctx, traceID, "critical-path")
}

// ErrorPath returns the error propagation path through a trace.
func (c *Client) ErrorPath(ctx context.Context, traceID string) (any, error) {
	return c.traceSubresource(ctx, traceID, "error-path")
}

// ServiceMap returns the per-trace service dependency map.
func (c *Client) ServiceMap(ctx context.Context, traceID string) (any, error) {
	return c.traceSubresource(ctx, traceID, "service-map")
}

// RelatedTraces returns traces sharing the given service+operation over a range.
func (c *Client) RelatedTraces(ctx context.Context, traceID, service, operation string, startMs, endMs int64) (any, error) {
	path := fmt.Sprintf("/v1/traces/%s/related?startTime=%d&endTime=%d&service=%s&operation=%s",
		traceID, startMs, endMs, url.QueryEscape(service), url.QueryEscape(operation))
	var resp any
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// TraceErrors returns the errors within a trace.
func (c *Client) TraceErrors(ctx context.Context, traceID string) (any, error) {
	return c.traceSubresource(ctx, traceID, "errors")
}
