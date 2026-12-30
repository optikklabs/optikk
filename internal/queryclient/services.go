package queryclient

import (
	"context"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	servicesv1 "github.com/optikklabs/proto/gen/go/optikk/query/services/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
)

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

type ServiceEdge struct {
	Source     string   `json:"source"`
	Target     string   `json:"target"`
	CallCount  int64    `json:"callCount"`
	ErrorCount int64    `json:"errorCount"`
	ErrorRate  *float64 `json:"errorRate"`
	P50Ms      float64  `json:"p50Ms"`
	P95Ms      float64  `json:"p95Ms"`
}

type TopologyResponse struct {
	Nodes []ServiceNode `json:"nodes"`
	Edges []ServiceEdge `json:"edges"`
}

type ServiceREDMetric struct {
	ServiceName  string   `json:"service"`
	RequestCount int64    `json:"requestCount"`
	ErrorCount   int64    `json:"errorCount"`
	P50Ms        *float64 `json:"p50Ms"`
	P95Ms        *float64 `json:"p95Ms"`
	P99Ms        *float64 `json:"p99Ms"`
	Version      string   `json:"version"`
	Environment  string   `json:"environment"`
	Instances    uint64   `json:"instances"`
}

func fromProtoTopology(t *commonv1.TopologyResponse) *TopologyResponse {
	if t == nil {
		return &TopologyResponse{Nodes: []ServiceNode{}, Edges: []ServiceEdge{}}
	}
	nodes := make([]ServiceNode, len(t.Nodes))
	for i, n := range t.Nodes {
		nodes[i] = ServiceNode{
			Name: n.Name, RequestCount: n.RequestCount, ErrorCount: n.ErrorCount,
			ErrorRate: n.ErrorRate, P50Ms: n.P50Ms, P95Ms: n.P95Ms, P99Ms: n.P99Ms, Health: n.Health,
		}
	}
	edges := make([]ServiceEdge, len(t.Edges))
	for i, e := range t.Edges {
		edges[i] = ServiceEdge{
			Source: e.Source, Target: e.Target, CallCount: e.CallCount, ErrorCount: e.ErrorCount,
			ErrorRate: e.ErrorRate, P50Ms: e.P50Ms, P95Ms: e.P95Ms,
		}
	}
	return &TopologyResponse{Nodes: nodes, Edges: edges}
}

func (c *Client) GetTopology(ctx context.Context, startMs, endMs int64, service string) (*TopologyResponse, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := servicesv1.NewServicesServiceClient(conn).GetTopology(rctx, &servicesv1.TopologyRequest{
		StartMs: startMs, EndMs: endMs, Service: service,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ServicesService.GetTopology", err)
	}
	return fromProtoTopology(resp), nil
}

func (c *Client) ListFleetServices(ctx context.Context, startMs, endMs int64) ([]ServiceREDMetric, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := servicesv1.NewServicesServiceClient(conn).GetFleetOverview(rctx, &servicesv1.ServiceRangeRequest{
		StartMs: startMs, EndMs: endMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ServicesService.GetFleetOverview", err)
	}
	out := make([]ServiceREDMetric, len(resp.Services))
	for i, m := range resp.Services {
		out[i] = ServiceREDMetric{
			ServiceName: m.Service, RequestCount: m.RequestCount, ErrorCount: m.ErrorCount,
			P50Ms: m.P50Ms, P95Ms: m.P95Ms, P99Ms: m.P99Ms, Version: m.Version, Environment: m.Environment, Instances: m.Instances,
		}
	}
	return out, nil
}

func (c *Client) ServiceSeries(ctx context.Context, kind string, startMs, endMs int64, services []string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	req := &servicesv1.ServiceRangeRequest{StartMs: startMs, EndMs: endMs, Services: services}
	cli := servicesv1.NewServicesServiceClient(conn)
	switch kind {
	case "request-rate":
		resp, err := cli.GetRequestRate(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetRequestRate", err)
		}
		return resp, nil
	case "request-and-error-rate":
		resp, err := cli.GetRequestAndErrorRate(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetRequestAndErrorRate", err)
		}
		return resp, nil
	case "latency-percentiles-timeseries":
		resp, err := cli.GetLatencyPercentilesTimeseries(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetLatencyPercentilesTimeseries", err)
		}
		return resp, nil
	case "saturation-timeseries":
		resp, err := cli.GetSaturationTimeseries(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetSaturationTimeseries", err)
		}
		return resp, nil
	case "status-timeseries":
		resp, err := cli.GetStatusTimeseries(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetStatusTimeseries", err)
		}
		return resp, nil
	default:
		resp, err := cli.GetServiceSummary(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetServiceSummary", err)
		}
		return resp, nil
	}
}

func (c *Client) ServicePage(ctx context.Context, kind string, startMs, endMs int64, services []string, limit int, cursor string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	req := &servicesv1.ServicePageRequest{StartMs: startMs, EndMs: endMs, Services: services, Limit: int32(limit), Cursor: cursor}
	cli := servicesv1.NewServicesServiceClient(conn)
	switch kind {
	case "top-db-queries":
		resp, err := cli.GetTopDBQueries(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetTopDBQueries", err)
		}
		return resp, nil
	case "red-by-endpoint":
		resp, err := cli.GetRedByEndpoint(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetRedByEndpoint", err)
		}
		return resp, nil
	default:
		resp, err := cli.GetTopEndpoints(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "ServicesService.GetTopEndpoints", err)
		}
		return resp, nil
	}
}

func (c *Client) GetOperationBaseline(ctx context.Context, startMs, endMs int64, service, operation string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := servicesv1.NewServicesServiceClient(conn).GetOperationBaseline(rctx, &servicesv1.OperationBaselineRequest{
		StartMs: startMs, EndMs: endMs, Service: service, Operation: operation,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "ServicesService.GetOperationBaseline", err)
	}
	return resp, nil
}
