package queryclient

import (
	"context"

	commonv1 "github.com/optikklabs/proto/gen/go/optikk/query/common/v1"
	ingestionv1 "github.com/optikklabs/proto/gen/go/optikk/query/ingestion/v1"
	"github.com/optikklabs/optikk/v2/internal/clierr"
)

type IngestionTotals struct {
	Logs             uint64 `json:"logs"`
	Spans            uint64 `json:"spans"`
	MetricDatapoints uint64 `json:"metricDatapoints"`
	Records          uint64 `json:"records"`
}

func (c *Client) Verify(ctx context.Context, startMs, endMs int64) (*IngestionTotals, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := ingestionv1.NewIngestionServiceClient(conn).VerifyIngestion(rctx, &commonv1.TimeRange{StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "IngestionService.VerifyIngestion", err)
	}
	return &IngestionTotals{
		Logs:             resp.Logs,
		Spans:            resp.Spans,
		MetricDatapoints: resp.MetricDatapoints,
		Records:          resp.Logs + resp.Spans + resp.MetricDatapoints,
	}, nil
}

func (c *Client) IngestionOverview(ctx context.Context, startMs, endMs int64) (any, error) {
	conn, err := c.ensureConn()
	if err != nil {
		return nil, err
	}
	rctx, cancel := c.callCtx(ctx)
	defer cancel()
	resp, err := ingestionv1.NewIngestionServiceClient(conn).GetIngestionOverview(rctx, &commonv1.TimeRange{StartMs: startMs, EndMs: endMs})
	if err != nil {
		return nil, clierr.FromGRPC(c.target, "IngestionService.GetIngestionOverview", err)
	}
	return resp, nil
}
