package queryclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
)

// Monitor mirrors query/internal/modules/alerting/monitors models.
type Monitor struct {
	ID           int64           `json:"id"`
	Name         string          `json:"name"`
	Type         string          `json:"type"`
	Status       string          `json:"status"`
	Priority     string          `json:"priority"`
	MutedUntilMs *int64          `json:"mutedUntilMs"`
	Tags         []string        `json:"tags"`
	Query        json.RawMessage `json:"query"`
	CreatedAtMs  int64           `json:"createdAtMs"`
	UpdatedAtMs  *int64          `json:"updatedAtMs"`
}

// ListMonitors lists monitors with optional filters.
func (c *Client) ListMonitors(ctx context.Context, status, monType, priority, search string, muted *bool, limit int, cursor string) ([]Monitor, error) {
	params := url.Values{"limit": {strconv.Itoa(limit)}}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if status != "" {
		params.Set("status", status)
	}
	if monType != "" {
		params.Set("type", monType)
	}
	if priority != "" {
		params.Set("priority", priority)
	}
	if search != "" {
		params.Set("q", search)
	}
	if muted != nil {
		params.Set("muted", strconv.FormatBool(*muted))
	}
	path := "/v1/monitors?" + params.Encode()
	var resp struct {
		Results []Monitor `json:"results"`
	}
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Results, nil
}

// GetMonitor returns a single monitor.
func (c *Client) GetMonitor(ctx context.Context, id int64) (*Monitor, error) {
	var mon Monitor
	if err := c.do(ctx, "GET", fmt.Sprintf("/v1/monitors/%d", id), nil, &mon); err != nil {
		return nil, err
	}
	return &mon, nil
}

// CreateMonitor creates a monitor from a JSON body.
func (c *Client) CreateMonitor(ctx context.Context, body json.RawMessage) (*Monitor, error) {
	var mon Monitor
	if err := c.do(ctx, "POST", "/v1/monitors", body, &mon); err != nil {
		return nil, err
	}
	return &mon, nil
}

// UpdateMonitor updates a monitor from a JSON body.
func (c *Client) UpdateMonitor(ctx context.Context, id int64, body json.RawMessage) (*Monitor, error) {
	var mon Monitor
	if err := c.do(ctx, "PATCH", fmt.Sprintf("/v1/monitors/%d", id), body, &mon); err != nil {
		return nil, err
	}
	return &mon, nil
}

// DeleteMonitor deletes a monitor.
func (c *Client) DeleteMonitor(ctx context.Context, id int64) error {
	return c.do(ctx, "DELETE", fmt.Sprintf("/v1/monitors/%d", id), nil, nil)
}

// MuteMonitor mutes a monitor for the given duration in seconds.
func (c *Client) MuteMonitor(ctx context.Context, id int64, durationSec int) error {
	body := map[string]int{"durationSec": durationSec}
	return c.do(ctx, "POST", fmt.Sprintf("/v1/monitors/%d/mute", id), body, nil)
}

// UnmuteMonitor unmutes a monitor.
func (c *Client) UnmuteMonitor(ctx context.Context, id int64) error {
	return c.do(ctx, "POST", fmt.Sprintf("/v1/monitors/%d/unmute", id), nil, nil)
}

// AckMonitor acknowledges a triggered monitor.
func (c *Client) AckMonitor(ctx context.Context, id int64) error {
	return c.do(ctx, "POST", fmt.Sprintf("/v1/monitors/%d/ack", id), nil, nil)
}

// TestMonitor runs a test evaluation of a monitor.
func (c *Client) TestMonitor(ctx context.Context, id int64) (any, error) {
	var result any
	if err := c.do(ctx, "POST", fmt.Sprintf("/v1/monitors/%d/test", id), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
