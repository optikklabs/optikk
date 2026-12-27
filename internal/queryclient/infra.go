package queryclient

import (
	"context"
	"fmt"
)

// Host mirrors query/internal/modules/infrastructure/models.Host.
type Host struct {
	Host string `json:"host"`

	// CPU, Mem and Disk are utilization percentages, null when the host did
	// not report them; Saturation is the highest of those reported.
	Subsystem  string   `json:"subsystem"`
	CPU        *float64 `json:"cpu"`
	Mem        *float64 `json:"mem"`
	Disk       *float64 `json:"disk"`
	Saturation *float64 `json:"saturation"`

	Tone string `json:"tone"`

	Zone         string   `json:"zone,omitempty"`
	RPS          *float64 `json:"rps,omitempty"`
	ErrorRate    *float64 `json:"errorRate,omitempty"`
	P99Ms        *float64 `json:"p99Ms,omitempty"`
	Status       string   `json:"status,omitempty"`
	LastSeenMs   *int64   `json:"lastSeenMs,omitempty"`
	RequestCount int64    `json:"requestCount,omitempty"`
	ErrorCount   int64    `json:"errorCount,omitempty"`
}

// InfraNode mirrors query/internal/modules/infrastructure/models.InfrastructureNode.
type InfraNode struct {
	Host         string   `json:"host"`
	PodCount     int64    `json:"podCount"`
	Services     []string `json:"services"`
	RequestCount int64    `json:"requestCount"`
	ErrorCount   int64    `json:"errorCount"`
	ErrorRate    *float64 `json:"errorRate"`
	AvgMs        *float64 `json:"avgMs"`
	P95Ms        float64  `json:"p95Ms"`
	LastSeenMs   int64    `json:"lastSeenMs"`
}

// FleetPod mirrors query/internal/modules/infrastructure/models.FleetPod.
type FleetPod struct {
	Pod          string   `json:"pod"`
	Host         string   `json:"host"`
	Services     []string `json:"services"`
	RequestCount int64    `json:"requestCount"`
	ErrorCount   int64    `json:"errorCount"`
	ErrorRate    *float64 `json:"errorRate"`
	AvgMs        *float64 `json:"avgMs"`
	P95Ms        float64  `json:"p95Ms"`
	LastSeenMs   int64    `json:"lastSeenMs"`
}

// ListHosts returns host-level saturation and RED metrics.
func (c *Client) ListHosts(ctx context.Context, startMs, endMs int64, service string) ([]Host, error) {
	params := RangeParams(startMs, endMs)
	if service != "" {
		params.Set("service", service)
	}
	path := "/v1/infrastructure/hosts?" + params.Encode()
	var resp struct {
		Items []Host `json:"items"`
	}
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// ListNodes returns Kubernetes node-level aggregates.
func (c *Client) ListNodes(ctx context.Context, startMs, endMs int64) ([]InfraNode, error) {
	path := fmt.Sprintf("/v1/infrastructure/nodes?startMs=%d&endMs=%d", startMs, endMs)
	var resp struct {
		Items []InfraNode `json:"items"`
	}
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// ListFleetPods returns pod-level RED aggregates.
func (c *Client) ListFleetPods(ctx context.Context, startMs, endMs int64, host string) ([]FleetPod, error) {
	params := RangeParams(startMs, endMs)
	if host != "" {
		params.Set("host", host)
	}
	path := "/v1/infrastructure/fleet/pods?" + params.Encode()
	var resp struct {
		Items []FleetPod `json:"items"`
	}
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}
