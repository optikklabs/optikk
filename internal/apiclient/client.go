// Package apiclient talks to the query admin API (login, tenants, users).
package apiclient

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/optikklabs/optikk/internal/httpx"
)

// Client is a thin HTTP client for the query API under /api.
type Client struct {
	base  string
	token string
	http  *http.Client
}

// New builds a client for the query API. apiBase is the API host
// (e.g. https://api.optikk.in); the API lives under /api.
func New(apiBase string) *Client {
	return &Client{
		base: strings.TrimRight(apiBase, "/") + "/api",
		http: httpx.Client(30 * time.Second),
	}
}

// SetToken sets the bearer token used for admin-gated calls.
func (c *Client) SetToken(token string) { c.token = token }

// do sends a JSON request and unmarshals data into out (may be nil).
func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	return httpx.DoJSON(ctx, c.http, c.base, method, path, c.token, 0, body, out)
}
