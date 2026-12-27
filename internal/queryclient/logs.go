package queryclient

import (
	"context"
	"fmt"
	"net/url"

	"github.com/optikklabs/optikk/internal/dsl"
)

// LogsQueryRequest mirrors query/internal/modules/logs/models.QueryRequest.
type LogsQueryRequest struct {
	StartMs int64  `json:"startMs"`
	EndMs   int64  `json:"endMs"`
	Limit   int    `json:"limit"`
	Cursor  string `json:"cursor,omitempty"`

	dsl.LogFilters
}

// Log is a single log search result.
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

// LogsQueryResponse wraps log search results.
type LogsQueryResponse struct {
	Results  []Log    `json:"results"`
	PageInfo PageInfo `json:"pageInfo"`
}

// SearchLogs queries logs matching the given filters.
func (c *Client) SearchLogs(ctx context.Context, req LogsQueryRequest) (*LogsQueryResponse, error) {
	var resp LogsQueryResponse
	if err := c.do(ctx, "POST", "/v1/logs/query", req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// LogsRangeRequest is the shared body for facets, summary, and trend.
type LogsRangeRequest struct {
	StartMs int64 `json:"startMs"`
	EndMs   int64 `json:"endMs"`

	dsl.LogFilters
}

// LogFacets returns facet counts over matching logs (JSON).
func (c *Client) LogFacets(ctx context.Context, req LogsRangeRequest) (any, error) {
	var resp any
	if err := c.do(ctx, "POST", "/v1/logs/facets", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// LogSummary returns aggregate summary stats over matching logs (JSON).
func (c *Client) LogSummary(ctx context.Context, req LogsRangeRequest) (any, error) {
	var resp any
	if err := c.do(ctx, "POST", "/v1/logs/summary", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// LogTrend returns the log volume trend over matching logs (JSON).
func (c *Client) LogTrend(ctx context.Context, req LogsRangeRequest) (any, error) {
	var resp any
	if err := c.do(ctx, "POST", "/v1/logs/trend", req, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// LogsByTrace returns every log emitted within a trace in the given window, oldest first.
func (c *Client) LogsByTrace(ctx context.Context, traceID string, startMs, endMs int64, limit int) ([]Log, error) {
	var resp struct {
		Items []Log `json:"items"`
	}
	path := fmt.Sprintf("/v1/logs/trace/%s?startMs=%d&endMs=%d&limit=%d", url.PathEscape(traceID), startMs, endMs, limit)
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}
