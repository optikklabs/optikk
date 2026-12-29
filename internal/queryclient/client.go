// Package queryclient is a typed HTTP client for the Optikk query API.
// It generalises apiclient.Client by adding X-Tenant-Id header injection and
// typed methods for traces, logs, metrics, dashboards, and monitors.
package queryclient

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/optikklabs/optikk/internal/httpx"
)

// Client talks to the query API through /api.
type Client struct {
	base     string // e.g. https://api.optikk.in/api
	token    string
	tenantID int64
	http     *http.Client
}

// request sends an API request and returns the unwrapped JSON data. Keeping
// query encoding here avoids the hand-built query strings that are easy to
// get wrong when values contain spaces, slashes, or ampersands.
func (c *Client) request(ctx context.Context, method, path string, params url.Values, body any) (any, error) {
	if len(params) > 0 {
		path += "?" + params.Encode()
	}
	var result any
	if err := c.do(ctx, method, path, body, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetJSON performs a GET and returns the API envelope's data document.
func (c *Client) GetJSON(ctx context.Context, path string, params url.Values) (any, error) {
	return c.request(ctx, http.MethodGet, path, params, nil)
}

// PostJSON performs a POST and returns the API envelope's data document.
func (c *Client) PostJSON(ctx context.Context, path string, body any) (any, error) {
	return c.request(ctx, http.MethodPost, path, nil, body)
}

// PatchJSON performs a PATCH and returns the API envelope's data document.
func (c *Client) PatchJSON(ctx context.Context, path string, body any) (any, error) {
	return c.request(ctx, http.MethodPatch, path, nil, body)
}

// DeleteJSON performs a DELETE. The response data is intentionally ignored.
func (c *Client) DeleteJSON(ctx context.Context, path string) error {
	return c.do(ctx, http.MethodDelete, path, nil, nil)
}

// New builds a query client. apiBase is the API host
// (e.g. https://api.optikk.in); the API lives under /api.
func New(apiBase, token string, tenantID int64) *Client {
	return &Client{
		base:     strings.TrimRight(apiBase, "/") + "/api",
		token:    token,
		tenantID: tenantID,
		http:     httpx.Client(30 * time.Second),
	}
}

// do sends a JSON request and unmarshals the envelope data into out (may be nil).
func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	return httpx.DoJSON(ctx, c.http, c.base, method, path, c.token, c.tenantID, body, out)
}

// PageInfo carries cursor-based pagination state.
type PageInfo struct {
	HasMore    bool   `json:"hasMore"`
	NextCursor string `json:"nextCursor,omitempty"`
	Limit      int    `json:"limit"`
}

// Page keeps pagination metadata attached to the result rows.
type Page[T any] struct {
	Total    *int           `json:"total,omitempty"`
	Counts   map[string]int `json:"counts,omitempty"`
	Results  []T            `json:"results"`
	PageInfo PageInfo       `json:"pageInfo"`
}
