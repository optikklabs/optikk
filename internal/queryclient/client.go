// Package queryclient is a typed HTTP client for the Optikk query API.
// It generalises apiclient.Client by adding X-Tenant-Id header injection and
// typed methods for traces, logs, metrics, dashboards, and monitors.
package queryclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/optikklabs/optikk/internal/clierr"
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

// PutJSON performs a PUT and returns the API envelope's data document.
func (c *Client) PutJSON(ctx context.Context, path string, body any) (any, error) {
	return c.request(ctx, http.MethodPut, path, nil, body)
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

// envelope is the query API's standard response wrapper.
type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// classify turns an API response failure into a typed clierr.Error so exit
// codes and hints distinguish auth failures from other server errors.
func classify(method, path string, status int, env *envelope) error {
	code, msg := "", ""
	if env.Error != nil {
		code, msg = env.Error.Code, env.Error.Message
	}
	return clierr.FromAPI(method, path, status, code, msg)
}

// unreachable wraps a transport failure as a network error with a next step.
func unreachable(base string, err error) error {
	return clierr.Unreachable(base, err)
}

// do sends a JSON request and unmarshals the envelope data into out (may be nil).
func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	if c.tenantID > 0 {
		req.Header.Set("X-Tenant-Id", fmt.Sprintf("%d", c.tenantID))
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return unreachable(c.base, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)

	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, strings.TrimSpace(string(raw)))
	}
	if resp.StatusCode/100 != 2 || !env.Success {
		return classify(method, path, resp.StatusCode, &env)
	}
	if out != nil {
		return json.Unmarshal(env.Data, out)
	}
	return nil
}
