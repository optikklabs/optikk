package queryclient

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ServiceNode mirrors query/internal/modules/services/topology.ServiceNode.
type ServiceNode struct {
	Name         string  `json:"name"`
	RequestCount int64   `json:"requestCount"`
	ErrorCount   int64   `json:"errorCount"`
	ErrorRate    float64 `json:"errorRate"`
	P50LatencyMs float64 `json:"p50LatencyMs"`
	P95LatencyMs float64 `json:"p95LatencyMs"`
	P99LatencyMs float64 `json:"p99LatencyMs"`
	Health       string  `json:"health"`
}

// ServiceEdge is a directed call between two services.
type ServiceEdge struct {
	Source       string  `json:"source"`
	Target       string  `json:"target"`
	CallCount    int64   `json:"callCount"`
	ErrorCount   int64   `json:"errorCount"`
	ErrorRate    float64 `json:"errorRate"`
	P50LatencyMs float64 `json:"p50LatencyMs"`
	P95LatencyMs float64 `json:"p95LatencyMs"`
}

// TopologyResponse wraps the service dependency graph.
type TopologyResponse struct {
	Nodes []ServiceNode `json:"nodes"`
	Edges []ServiceEdge `json:"edges"`
}

// ServiceREDMetric mirrors query/internal/modules/services/redfleet.ServiceREDMetric.
type ServiceREDMetric struct {
	ServiceName  string  `json:"serviceName"`
	RequestCount int64   `json:"requestCount"`
	ErrorCount   int64   `json:"errorCount"`
	AvgLatency   float64 `json:"avgLatency"`
	P95Latency   float64 `json:"p95Latency"`
	P99Latency   float64 `json:"p99Latency"`
}

// GetTopology returns the service dependency graph for the range.
func (c *Client) GetTopology(ctx context.Context, startMs, endMs int64, service string) (*TopologyResponse, error) {
	params := rangeParams(startMs, endMs)
	if service != "" {
		params.Set("service", service)
	}
	path := "/v1/services/topology?" + params.Encode()
	var resp TopologyResponse
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// ListFleetServices returns one RED row per service across the fleet.
func (c *Client) ListFleetServices(ctx context.Context, startMs, endMs int64) ([]ServiceREDMetric, error) {
	path := fmt.Sprintf("/v1/spans/red/fleet-overview?startTime=%d&endTime=%d", startMs, endMs)
	var resp struct {
		Services []ServiceREDMetric `json:"services"`
	}
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Services, nil
}

// ServiceSummary returns the RED summary for one service (analytical JSON).
func (c *Client) ServiceSummary(ctx context.Context, startMs, endMs int64, service string) (any, error) {
	params := rangeParams(startMs, endMs)
	params.Set("serviceName", service)
	return c.GetJSON(ctx, "/v1/spans/red/summary", params)
}

// TopEndpoints returns the top endpoints for a service (analytical JSON).
func (c *Client) TopEndpoints(ctx context.Context, startMs, endMs int64, service string) (any, error) {
	params := rangeParams(startMs, endMs)
	if service != "" {
		params.Set("serviceName", service)
	}
	return c.GetJSON(ctx, "/v1/spans/red/top-endpoints", params)
}

func rangeParams(startMs, endMs int64) url.Values {
	return url.Values{
		"startTime": {strconv.FormatInt(startMs, 10)},
		"endTime":   {strconv.FormatInt(endMs, 10)},
	}
}
