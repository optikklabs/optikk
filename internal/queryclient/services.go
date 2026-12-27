package queryclient

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// ServiceNode mirrors query/internal/modules/services/topology.ServiceNode.
type ServiceNode struct {
	Name         string   `json:"name"`
	RequestCount int64    `json:"requestCount"`
	ErrorCount   int64    `json:"errorCount"`
	ErrorRate    *float64 `json:"errorRate"`
	P50Ms        float64  `json:"p50Ms"`
	P95Ms        float64  `json:"p95Ms"`
	P99Ms        *float64 `json:"p99Ms"`
	Health       string   `json:"health"`
}

// ServiceEdge is a directed call between two services.
type ServiceEdge struct {
	Source       string   `json:"source"`
	Target       string   `json:"target"`
	CallCount    int64    `json:"callCount"`
	ErrorCount   int64    `json:"errorCount"`
	ErrorRate    *float64 `json:"errorRate"`
	P50Ms        float64  `json:"p50Ms"`
	P95Ms        float64  `json:"p95Ms"`
}

// TopologyResponse wraps the service dependency graph.
type TopologyResponse struct {
	Nodes []ServiceNode `json:"nodes"`
	Edges []ServiceEdge `json:"edges"`
}

// ServiceREDMetric mirrors query/internal/modules/services/redfleet.ServiceREDMetric.
type ServiceREDMetric struct {
	ServiceName  string   `json:"service"`
	RequestCount int64    `json:"requestCount"`
	ErrorCount   int64    `json:"errorCount"`
	P50Ms        *float64 `json:"p50Ms"`
	P95Ms        *float64 `json:"p95Ms"`
	P99Ms        *float64 `json:"p99Ms"`
	// Latest service.version and deployment.environment seen in the window;
	// empty when the service does not report them.
	Version     string `json:"version"`
	Environment string `json:"environment"`
	// Distinct host/pod pairs that reported spans.
	Instances uint64 `json:"instances"`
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
	path := fmt.Sprintf("/v1/services/red/fleet-overview?startMs=%d&endMs=%d", startMs, endMs)
	var resp struct {
		Services []ServiceREDMetric `json:"services"`
	}
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Services, nil
}

func rangeParams(startMs, endMs int64) url.Values {
	return url.Values{
		"startMs": {strconv.FormatInt(startMs, 10)},
		"endMs":   {strconv.FormatInt(endMs, 10)},
	}
}
