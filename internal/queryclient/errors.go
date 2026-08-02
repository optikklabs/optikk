package queryclient

import (
	"context"
	"fmt"
	"net/url"
	"time"
)

// ErrorGroup mirrors query/internal/modules/services/errors.ErrorGroup.
type ErrorGroup struct {
	GroupID         string    `json:"groupId"`
	ServiceName     string    `json:"serviceName"`
	OperationName   string    `json:"operationName"`
	StatusMessage   string    `json:"statusMessage"`
	HTTPStatusCode  int       `json:"httpStatusCode"`
	ErrorCount      int64     `json:"errorCount"`
	LastOccurrence  time.Time `json:"lastOccurrence"`
	FirstOccurrence time.Time `json:"firstOccurrence"`
	SampleTraceID   string    `json:"sampleTraceId"`
}

// ErrorPageInfo is the errors module's cursor pagination (distinct from the
// traces module's PageInfo).
type ErrorPageInfo struct {
	HasMore    bool   `json:"hasMore"`
	NextCursor string `json:"nextCursor,omitempty"`
	Limit      int    `json:"limit"`
}

// PaginatedErrorGroups wraps an error-group listing page.
type PaginatedErrorGroups struct {
	Results  []ErrorGroup  `json:"results"`
	PageInfo ErrorPageInfo `json:"pageInfo"`
}

// ErrorGroupDetail mirrors the group-detail response.
type ErrorGroupDetail struct {
	GroupID         string    `json:"groupId"`
	ServiceName     string    `json:"serviceName"`
	OperationName   string    `json:"operationName"`
	HTTPStatusCode  int       `json:"httpStatusCode"`
	ErrorCount      int64     `json:"errorCount"`
	LastOccurrence  time.Time `json:"lastOccurrence"`
	FirstOccurrence time.Time `json:"firstOccurrence"`
	ExceptionType   string    `json:"exceptionType,omitempty"`
}

// ErrorGroupTrace is one trace occurrence within a group.
type ErrorGroupTrace struct {
	TraceID    string    `json:"traceId"`
	SpanID     string    `json:"spanId"`
	Timestamp  time.Time `json:"timestamp"`
	DurationMs float64   `json:"durationMs"`
	StatusCode string    `json:"statusCode"`
}

// PaginatedErrorTraces wraps a group's trace listing page.
type PaginatedErrorTraces struct {
	Results  []ErrorGroupTrace `json:"results"`
	PageInfo ErrorPageInfo     `json:"pageInfo"`
}

// ErrorLatestOccurrence is the context of a group's most recent error span —
// message and stacktrace included, which is the payload an investigation
// pivots on.
type ErrorLatestOccurrence struct {
	TraceID        string    `json:"traceId"`
	SpanID         string    `json:"spanId"`
	Timestamp      time.Time `json:"timestamp"`
	DurationMs     float64   `json:"durationMs"`
	Message        string    `json:"message"`
	Stacktrace     string    `json:"stacktrace,omitempty"`
	HTTPMethod     string    `json:"httpMethod"`
	HTTPRoute      string    `json:"httpRoute"`
	HTTPStatusCode string    `json:"httpStatusCode"`
	ServiceVersion string    `json:"serviceVersion"`
	Environment    string    `json:"environment"`
	Pod            string    `json:"pod"`
	Host           string    `json:"host"`
}

// ErrorTimeSeriesPoint is one bucket of a group's error-rate series.
type ErrorTimeSeriesPoint struct {
	ServiceName  string  `json:"serviceName"`
	TimestampMs  int64   `json:"timestampMs"`
	RequestCount int64   `json:"requestCount"`
	ErrorCount   int64   `json:"errorCount"`
	ErrorRate    float64 `json:"errorRate"`
	AvgLatency   float64 `json:"avgLatency"`
}

// ListErrorGroups returns the tenant's error groups for the range.
func (c *Client) ListErrorGroups(ctx context.Context, startMs, endMs int64, service string, limit int, cursor string) (*PaginatedErrorGroups, error) {
	body := map[string]any{"startTime": startMs, "endTime": endMs, "limit": limit}
	if service != "" {
		body["services"] = []string{service}
	}
	if cursor != "" {
		body["cursor"] = cursor
	}
	var resp PaginatedErrorGroups
	if err := c.do(ctx, "POST", "/v1/errors/groups/query", body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetErrorGroupDetail returns one group's aggregate detail.
func (c *Client) GetErrorGroupDetail(ctx context.Context, startMs, endMs int64, groupID string) (*ErrorGroupDetail, error) {
	var resp ErrorGroupDetail
	path := fmt.Sprintf("/v1/errors/groups/%s?startTime=%d&endTime=%d", url.PathEscape(groupID), startMs, endMs)
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetErrorGroupTraces returns trace occurrences for a group.
func (c *Client) GetErrorGroupTraces(ctx context.Context, startMs, endMs int64, groupID string, limit int, cursor string) (*PaginatedErrorTraces, error) {
	path := fmt.Sprintf("/v1/errors/groups/%s/traces?startTime=%d&endTime=%d&limit=%d",
		url.PathEscape(groupID), startMs, endMs, limit)
	if cursor != "" {
		path += "&cursor=" + url.QueryEscape(cursor)
	}
	var resp PaginatedErrorTraces
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetErrorGroupTimeseries returns a group's error-rate series.
func (c *Client) GetErrorGroupTimeseries(ctx context.Context, startMs, endMs int64, groupID string) ([]ErrorTimeSeriesPoint, error) {
	var resp []ErrorTimeSeriesPoint
	path := fmt.Sprintf("/v1/errors/groups/%s/timeseries?startTime=%d&endTime=%d", url.PathEscape(groupID), startMs, endMs)
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetErrorGroupLatest returns the group's most recent occurrence, with
// message and stacktrace.
func (c *Client) GetErrorGroupLatest(ctx context.Context, startMs, endMs int64, groupID string) (*ErrorLatestOccurrence, error) {
	var resp ErrorLatestOccurrence
	path := fmt.Sprintf("/v1/errors/groups/%s/latest-occurrence?startTime=%d&endTime=%d", url.PathEscape(groupID), startMs, endMs)
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
