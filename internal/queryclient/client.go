package queryclient

import (
	"context"

	"google.golang.org/grpc"

	accountv1 "github.com/optikklabs/proto/gen/go/optikk/query/account/v1"
	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	deploymentsv1 "github.com/optikklabs/proto/gen/go/optikk/query/deployments/v1"
	llmv1 "github.com/optikklabs/proto/gen/go/optikk/query/llm/v1"
	notificationsv1 "github.com/optikklabs/proto/gen/go/optikk/query/notifications/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
	"github.com/optikklabs/optikk/v2/internal/grpcx"
)

type Client struct {
	target   string
	token    string
	tenantID int64
	conn     *grpc.ClientConn
	ownsConn bool
}

func New(target, token string, tenantID int64) *Client {
	return &Client{target: target, token: token, tenantID: tenantID}
}

func (c *Client) Close() error {
	if c.ownsConn && c.conn != nil {
		err := c.conn.Close()
		c.conn = nil
		c.ownsConn = false
		return err
	}
	return nil
}

func (c *Client) ensureConn() (*grpc.ClientConn, error) {
	if c.conn != nil {
		return c.conn, nil
	}
	conn, err := grpcx.Dial(c.target, c.token, c.tenantID, false)
	if err != nil {
		return nil, clierr.Unreachable(c.target, err)
	}
	c.conn = conn
	c.ownsConn = true
	return conn, nil
}

func (c *Client) streamConn() (*grpc.ClientConn, bool, error) {
	if c.conn != nil {
		return c.conn, false, nil
	}
	conn, err := grpcx.Dial(c.target, c.token, c.tenantID, true)
	if err != nil {
		return nil, false, clierr.Unreachable(c.target, err)
	}
	return conn, true, nil
}

func (c *Client) callCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, grpcx.DefaultTimeout)
}

func nullableDoublesFromProto(vals []*commonv1.NullableDouble) []*float64 {
	out := make([]*float64, len(vals))
	for i, v := range vals {
		if v != nil {
			out[i] = v.Value
		}
	}
	return out
}

type PageInfo struct {
	HasMore    bool   `json:"hasMore"`
	NextCursor string `json:"nextCursor,omitempty"`
	Limit      int    `json:"limit"`
}

type Page[T any] struct {
	Total    *int           `json:"total,omitempty"`
	Counts   map[string]int `json:"counts,omitempty"`
	Results  []T            `json:"results"`
	PageInfo PageInfo       `json:"pageInfo"`
}

func fromProtoPageInfo(p *commonv1.PageInfo) PageInfo {
	if p == nil {
		return PageInfo{}
	}
	return PageInfo{HasMore: p.HasMore, NextCursor: p.NextCursor, Limit: int(p.Limit)}
}

func (c *Client) GetIngestionEndpoints(ctx context.Context) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := accountv1.NewAccountServiceClient(conn).GetIngestionEndpoints(rctx, &commonv1.Empty{})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "AccountService.GetIngestionEndpoints", err)
	}
	return map[string]string{"grpc": resp.Grpc, "headerName": resp.HeaderName}, nil
}

func (c *Client) ListDeployments(ctx context.Context, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := deploymentsv1.NewDeploymentsServiceClient(conn).ListDeployments(rctx, &commonv1.TimeRange{StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "DeploymentsService.ListDeployments", err)
	}
	return resp, nil
}

func (c *Client) DeploymentDetail(ctx context.Context, kind, service, version string, startMs, endMs int64, env *string, limit int) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	req := &deploymentsv1.DeploymentDetailRequest{
		StartMs:     startMs,
		EndMs:       endMs,
		Service:     service,
		Version:     version,
		Environment: env,
		Limit:       int32(limit),
	}
	cli := deploymentsv1.NewDeploymentsServiceClient(conn)
	switch kind {
	case "traffic":
		resp, err := cli.GetDeploymentTraffic(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "DeploymentsService.GetDeploymentTraffic", err)
		}
		return resp, nil
	case "errors":
		resp, err := cli.GetDeploymentErrors(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "DeploymentsService.GetDeploymentErrors", err)
		}
		return resp, nil
	case "endpoints":
		resp, err := cli.GetDeploymentEndpoints(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "DeploymentsService.GetDeploymentEndpoints", err)
		}
		return resp, nil
	case "dependencies":
		resp, err := cli.GetDeploymentDependencies(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "DeploymentsService.GetDeploymentDependencies", err)
		}
		return resp, nil
	default:
		resp, err := cli.GetDeploymentComparison(rctx, req)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "DeploymentsService.GetDeploymentComparison", err)
		}
		return resp, nil
	}
}

func (c *Client) LLMRange(ctx context.Context, kind string, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	cli := llmv1.NewLLMServiceClient(conn)
	tr := &commonv1.TimeRange{StartMs: startMs, EndMs: endMs}
	switch kind {
	case "insights":
		resp, err := cli.GetLLMInsights(rctx, tr)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "LLMService.GetLLMInsights", err)
		}
		return resp, nil
	case "models":
		resp, err := cli.GetLLMModels(rctx, tr)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "LLMService.GetLLMModels", err)
		}
		return resp, nil
	case "scores-summary":
		resp, err := cli.GetLLMScoresSummary(rctx, tr)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "LLMService.GetLLMScoresSummary", err)
		}
		return resp, nil
	default:
		resp, err := cli.GetLLMOverview(rctx, tr)
		if err != nil {
			return nil, clierr.FromGRPC(c.target, "LLMService.GetLLMOverview", err)
		}
		return resp, nil
	}
}

type LLMTracesRequest struct {
	StartMs       int64
	EndMs         int64
	Limit         int
	Cursor        string
	Services      []string
	Vendors       []string
	Models        []string
	Status        string
	MinDurationMs *float64
	MaxDurationMs *float64
}

func (c *Client) QueryLLMTraces(ctx context.Context, req LLMTracesRequest) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := llmv1.NewLLMServiceClient(conn).QueryLLMTraces(rctx, &llmv1.QueryLLMTracesRequest{
		StartMs: req.StartMs, EndMs: req.EndMs, Limit: int32(req.Limit), Cursor: req.Cursor,
		Services: req.Services, Vendors: req.Vendors, Models: req.Models, Status: req.Status,
		MinDurationMs: req.MinDurationMs, MaxDurationMs: req.MaxDurationMs,
	})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LLMService.QueryLLMTraces", err)
	}
	return resp, nil
}

func (c *Client) GetLLMTrace(ctx context.Context, traceID string, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := llmv1.NewLLMServiceClient(conn).GetLLMTrace(rctx, &llmv1.LLMTraceRequest{TraceId: traceID, StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LLMService.GetLLMTrace", err)
	}
	return resp, nil
}

func (c *Client) GetLLMSpanIO(ctx context.Context, traceID, spanID string, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := llmv1.NewLLMServiceClient(conn).GetLLMSpanIO(rctx, &llmv1.LLMSpanIORequest{TraceId: traceID, SpanId: spanID, StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "LLMService.GetLLMSpanIO", err)
	}
	return resp, nil
}

func (c *Client) ListNotificationIntegrations(ctx context.Context) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := notificationsv1.NewNotificationsServiceClient(conn).ListIntegrations(rctx, &commonv1.Empty{})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "NotificationsService.ListIntegrations", err)
	}
	return resp.Items, nil
}
