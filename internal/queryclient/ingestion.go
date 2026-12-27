package queryclient

import (
	"context"
	"fmt"
)

type IngestionTotals struct {
	Logs             uint64 `json:"logs"`
	Spans            uint64 `json:"spans"`
	MetricDatapoints uint64 `json:"metricDatapoints"`
	Records          uint64 `json:"records"`
}

// Verify counts persisted signals by event timestamp.
func (c *Client) Verify(ctx context.Context, startMs, endMs int64) (*IngestionTotals, error) {
	var resp IngestionTotals
	path := fmt.Sprintf("/v1/ingestion/verify?startMs=%d&endMs=%d", startMs, endMs)
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	resp.Records = resp.Logs + resp.Spans + resp.MetricDatapoints
	return &resp, nil
}
