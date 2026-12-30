package queryclient

import (
	"context"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	saturationv1 "github.com/optikklabs/proto/gen/go/optikk/query/saturation/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
)

type DatastoreSystem struct {
	System            string   `json:"system"`
	Category          string   `json:"category"`
	QueryCount        int64    `json:"queryCount"`
	AvgMs             float64  `json:"avgMs"`
	P95Ms             float64  `json:"p95Ms"`
	ErrorRate         *float64 `json:"errorRate"`
	ActiveConnections int64    `json:"activeConnections"`
	LastSeenMs        int64    `json:"lastSeenMs"`
}

type DBQueriesRequest struct {
	StartMs       int64
	EndMs         int64
	Limit         int
	Cursor        string
	DBSystems     []string
	Collections   []string
	Services      []string
	QueryText     string
	MinCallCount  *uint64
	MaxCallCount  *uint64
	MinErrorCount *uint64
	MaxErrorCount *uint64
	MinP50Ms      *float64
	MaxP50Ms      *float64
	MinP95Ms      *float64
	MaxP95Ms      *float64
	MinP99Ms      *float64
	MaxP99Ms      *float64
}

func (c *Client) ListDatastoreSystems(ctx context.Context, startMs, endMs int64) ([]DatastoreSystem, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).ListDatastoreSystems(rctx, &commonv1.TimeRange{StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.ListDatastoreSystems", err)
	}
	items := make([]DatastoreSystem, len(resp.Items))
	for i, s := range resp.Items {
		items[i] = DatastoreSystem{
			System: s.System, Category: s.Category, QueryCount: s.QueryCount, AvgMs: s.AvgMs,
			P95Ms: s.P95Ms, ErrorRate: s.ErrorRate, ActiveConnections: s.ActiveConnections, LastSeenMs: s.LastSeenMs,
		}
	}
	return items, nil
}

func (c *Client) QueryDBQueries(ctx context.Context, req DBQueriesRequest) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).QueryDBQueries(rctx, &saturationv1.QueryDBQueriesRequest{
		StartMs: req.StartMs, EndMs: req.EndMs, Limit: int32(req.Limit), Cursor: req.Cursor,
		DbSystems: req.DBSystems, Collections: req.Collections, Services: req.Services, QueryText: req.QueryText,
		MinCallCount: req.MinCallCount, MaxCallCount: req.MaxCallCount,
		MinErrorCount: req.MinErrorCount, MaxErrorCount: req.MaxErrorCount,
		MinP50Ms: req.MinP50Ms, MaxP50Ms: req.MaxP50Ms,
		MinP95Ms: req.MinP95Ms, MaxP95Ms: req.MaxP95Ms,
		MinP99Ms: req.MinP99Ms, MaxP99Ms: req.MaxP99Ms,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.QueryDBQueries", err)
	}
	return resp, nil
}

func (c *Client) DBLatencyBySystem(ctx context.Context, startMs, endMs int64, service, dbSystem string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).GetDBLatencyBySystem(rctx, &saturationv1.DBFilteredRangeRequest{
		StartMs: startMs, EndMs: endMs, Service: service, DbSystem: dbSystem,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.GetDBLatencyBySystem", err)
	}
	return resp, nil
}

func (c *Client) DBQueryCatalogue(ctx context.Context, startMs, endMs int64, dbSystem string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).GetDBQueryCatalogue(rctx, &saturationv1.DBCatalogueRequest{
		StartMs: startMs, EndMs: endMs, DbSystem: dbSystem,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.GetDBQueryCatalogue", err)
	}
	return resp, nil
}

func (c *Client) DBQuerySeries(ctx context.Context, startMs, endMs int64, dbSystem, collection, queryHash string, limit int) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).GetDBQuerySeries(rctx, &saturationv1.DBSeriesRequest{
		StartMs: startMs, EndMs: endMs, DbSystem: dbSystem, Collection: collection, QueryHash: queryHash, Limit: int32(limit),
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.GetDBQuerySeries", err)
	}
	return resp, nil
}

func (c *Client) DBQueryDetail(ctx context.Context, kind string, startMs, endMs int64, queryHash, service, dbSystem string, limit int) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	req := &saturationv1.DBQueryDetailRequest{
		StartMs: startMs, EndMs: endMs, QueryHash: queryHash, Service: service, DbSystem: dbSystem, Limit: int32(limit),
	}
	cli := saturationv1.NewSaturationServiceClient(conn)
	switch kind {
	case "timeseries":
		resp, err := cli.GetDBQueryTimeseries(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "SaturationService.GetDBQueryTimeseries", err)
		}
		return resp, nil
	case "executions":
		resp, err := cli.GetDBQueryExecutions(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "SaturationService.GetDBQueryExecutions", err)
		}
		return resp, nil
	default:
		resp, err := cli.GetDBQuerySummary(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "SaturationService.GetDBQuerySummary", err)
		}
		return resp, nil
	}
}

func (c *Client) KafkaTopology(ctx context.Context, startMs, endMs int64, services []string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).GetKafkaTopology(rctx, &saturationv1.KafkaTopologyRequest{
		StartMs: startMs, EndMs: endMs, Services: services,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.GetKafkaTopology", err)
	}
	return resp, nil
}

func (c *Client) KafkaTopicThroughput(ctx context.Context, startMs, endMs int64, topic string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).GetKafkaTopicThroughput(rctx, &saturationv1.KafkaTopicRequest{
		StartMs: startMs, EndMs: endMs, Topic: topic,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.GetKafkaTopicThroughput", err)
	}
	return resp, nil
}

func (c *Client) KafkaGroupPartitions(ctx context.Context, startMs, endMs int64, group string) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).GetKafkaGroupPartitions(rctx, &saturationv1.KafkaGroupRequest{
		StartMs: startMs, EndMs: endMs, Group: group,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.GetKafkaGroupPartitions", err)
	}
	return resp, nil
}

func (c *Client) KafkaClients(ctx context.Context, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := saturationv1.NewSaturationServiceClient(conn).GetKafkaClients(rctx, &commonv1.TimeRange{StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "SaturationService.GetKafkaClients", err)
	}
	return resp, nil
}
