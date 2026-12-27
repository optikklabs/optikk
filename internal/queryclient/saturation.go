package queryclient

import (
	"context"
	"fmt"
)

// DatastoreSystem mirrors query/internal/modules/saturation/database/explorer.DatastoreSystemRow.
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

// ListDatastoreSystems returns per-system database saturation summaries.
func (c *Client) ListDatastoreSystems(ctx context.Context, startMs, endMs int64) ([]DatastoreSystem, error) {
	path := fmt.Sprintf("/v1/saturation/datastores/systems?startMs=%d&endMs=%d", startMs, endMs)
	var resp struct {
		Items []DatastoreSystem `json:"items"`
	}
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Items, nil
}

// DBSlowQueries returns slow-query patterns (JSON).
func (c *Client) DBSlowQueries(ctx context.Context, startMs, endMs int64) (any, error) {
	body := map[string]any{"startMs": startMs, "endMs": endMs, "limit": 100}
	var resp any
	if err := c.do(ctx, "POST", "/v1/saturation/database/queries/query", body, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}
