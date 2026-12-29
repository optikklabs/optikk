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
	ID                int64           `json:"id"`
	Name              string          `json:"name"`
	Type              string          `json:"type"`
	Priority          string          `json:"priority"`
	Status            string          `json:"status"`
	CurrentValue      *float64        `json:"currentValue"`
	Scope             json.RawMessage `json:"scope"`
	Query             json.RawMessage `json:"query"`
	Conditions        json.RawMessage `json:"conditions"`
	Notify            json.RawMessage `json:"notify"`
	MessageBody       string          `json:"messageBody"`
	RunbookURL        string          `json:"runbookUrl"`
	Tags              []string        `json:"tags"`
	EvalEverySec      int             `json:"evalEverySec"`
	RenotifyEverySec  *int            `json:"renotifyEverySec"`
	MutedUntilMs      *int64          `json:"mutedUntilMs"`
	Active            bool            `json:"active"`
	AckedByUserID     *int64          `json:"ackedByUserId"`
	AckedAtMs         *int64          `json:"ackedAtMs"`
	LastEvaluatedAtMs *int64          `json:"lastEvaluatedAtMs"`
	TriggeredAtMs     *int64          `json:"triggeredAtMs"`
	CreatedAtMs       int64           `json:"createdAtMs"`
	UpdatedAtMs       *int64          `json:"updatedAtMs"`
}

// ListMonitors lists monitors with optional filters.
func (c *Client) ListMonitors(ctx context.Context, status, monType, priority, search string, muted *bool, limit int, cursor string) (*Page[Monitor], error) {
	params := url.Values{"limit": {strconv.Itoa(limit)}}
	if cursor != "" {
		params.Set("cursor", cursor)
	}
	if status == "triggered" {
		params["status"] = []string{"alert", "warn"}
	} else if status != "" {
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
	var resp Page[Monitor]
	if err := c.do(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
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
