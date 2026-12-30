package queryclient

import (
	"context"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	infrav1 "github.com/optikklabs/proto/gen/go/optikk/query/infra/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
)

type Host struct {
	Host         string   `json:"host"`
	Subsystem    string   `json:"subsystem"`
	CPU          *float64 `json:"cpu"`
	Mem          *float64 `json:"mem"`
	Disk         *float64 `json:"disk"`
	Saturation   *float64 `json:"saturation"`
	Tone         string   `json:"tone"`
	Zone         string   `json:"zone,omitempty"`
	RPS          *float64 `json:"rps,omitempty"`
	ErrorRate    *float64 `json:"errorRate,omitempty"`
	P99Ms        *float64 `json:"p99Ms,omitempty"`
	Status       string   `json:"status,omitempty"`
	LastSeenMs   *int64   `json:"lastSeenMs,omitempty"`
	RequestCount int64    `json:"requestCount,omitempty"`
	ErrorCount   int64    `json:"errorCount,omitempty"`
}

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

func (c *Client) ListHosts(ctx context.Context, startMs, endMs int64, service string) ([]Host, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := infrav1.NewInfrastructureServiceClient(conn).ListHosts(rctx, &infrav1.ListHostsRequest{
		StartMs: startMs, EndMs: endMs, Service: service,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "InfrastructureService.ListHosts", err)
	}
	out := make([]Host, len(resp.Items))
	for i, h := range resp.Items {
		out[i] = Host{
			Host: h.Host, Subsystem: h.Subsystem, CPU: h.Cpu, Mem: h.Mem, Disk: h.Disk,
			Saturation: h.Saturation, Tone: h.Tone, Zone: h.Zone, RPS: h.Rps,
			ErrorRate: h.ErrorRate, P99Ms: h.P99Ms, Status: h.Status,
			LastSeenMs: h.LastSeenMs, RequestCount: h.RequestCount, ErrorCount: h.ErrorCount,
		}
	}
	return out, nil
}

func (c *Client) ListNodes(ctx context.Context, startMs, endMs int64) ([]InfraNode, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := infrav1.NewInfrastructureServiceClient(conn).ListNodes(rctx, &commonv1.TimeRange{StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "InfrastructureService.ListNodes", err)
	}
	out := make([]InfraNode, len(resp.Items))
	for i, n := range resp.Items {
		out[i] = InfraNode{
			Host: n.Host, PodCount: n.PodCount, Services: n.Services,
			RequestCount: n.RequestCount, ErrorCount: n.ErrorCount,
			ErrorRate: n.ErrorRate, AvgMs: n.AvgMs, P95Ms: n.P95Ms, LastSeenMs: n.LastSeenMs,
		}
	}
	return out, nil
}

func (c *Client) ListFleetPods(ctx context.Context, startMs, endMs int64, host string) ([]FleetPod, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := infrav1.NewInfrastructureServiceClient(conn).ListFleetPods(rctx, &infrav1.ListFleetPodsRequest{
		StartMs: startMs, EndMs: endMs, Host: host,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "InfrastructureService.ListFleetPods", err)
	}
	out := make([]FleetPod, len(resp.Items))
	for i, p := range resp.Items {
		out[i] = FleetPod{
			Pod: p.Pod, Host: p.Host, Services: p.Services,
			RequestCount: p.RequestCount, ErrorCount: p.ErrorCount,
			ErrorRate: p.ErrorRate, AvgMs: p.AvgMs, P95Ms: p.P95Ms, LastSeenMs: p.LastSeenMs,
		}
	}
	return out, nil
}

func (c *Client) InfraAvg(ctx context.Context, kind string, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	cli := infrav1.NewInfrastructureServiceClient(conn)
	tr := &commonv1.TimeRange{StartMs: startMs, EndMs: endMs}
	if kind == "memory" {
		resp, err := cli.GetMemoryAvg(rctx, tr)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "InfrastructureService.GetMemoryAvg", err)
		}
		return resp, nil
	}
	resp, err := cli.GetCPUAvg(rctx, tr)
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "InfrastructureService.GetCPUAvg", err)
	}
	return resp, nil
}

func (c *Client) InfraNodesSummary(ctx context.Context, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := infrav1.NewInfrastructureServiceClient(conn).GetNodesSummary(rctx, &commonv1.TimeRange{StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "InfrastructureService.GetNodesSummary", err)
	}
	return resp, nil
}

func (c *Client) InfraNodeServices(ctx context.Context, host string, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := infrav1.NewInfrastructureServiceClient(conn).GetNodeServices(rctx, &infrav1.HostRequest{
		Host: host, StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "InfrastructureService.GetNodeServices", err)
	}
	return resp, nil
}

func (c *Client) InfraDetail(ctx context.Context, kind, name string, startMs, endMs int64, metric string, series bool) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	cli := infrav1.NewInfrastructureServiceClient(conn)
	if kind == "pods" {
		if series {
			resp, err := cli.GetPodSeries(rctx, &infrav1.PodSeriesRequest{Pod: name, StartMs: startMs, EndMs: endMs, Metric: metric})
			if err != nil {
				return nil, clierr.FromGRPC(c.target, "InfrastructureService.GetPodSeries", err)
			}
			return resp, nil
		}
		resp, err := cli.GetPodOverview(rctx, &infrav1.PodRequest{Pod: name, StartMs: startMs, EndMs: endMs})
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "InfrastructureService.GetPodOverview", err)
		}
		return resp, nil
	}
	if series {
		resp, err := cli.GetHostSeries(rctx, &infrav1.HostSeriesRequest{Host: name, StartMs: startMs, EndMs: endMs, Metric: metric})
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "InfrastructureService.GetHostSeries", err)
		}
		return resp, nil
	}
	resp, err := cli.GetHostOverview(rctx, &infrav1.HostRequest{Host: name, StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "InfrastructureService.GetHostOverview", err)
	}
	return resp, nil
}
