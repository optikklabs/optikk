// Package httpx builds the HTTP clients every Optikk network call goes through.
// It exists so the CLI's transport security is stated once, in one place,
// rather than re-derived (or forgotten) at each call site.
package httpx

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/optikklabs/optikk/internal/clierr"
)

// Envelope is the query API's standard response wrapper.
type Envelope struct {
	Success    bool            `json:"success"`
	Data       json.RawMessage `json:"data"`
	Comparison json.RawMessage `json:"comparison,omitempty"`
	Error      *struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

// DoJSON sends a JSON request against base+path, checks the standard Envelope,
// and unmarshals data (or {data, comparison} when comparison is present) into out.
func DoJSON(ctx context.Context, client *http.Client, base, method, path, token string, tenantID int64, body, out any) error {
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, base+path, reader)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if tenantID > 0 {
		req.Header.Set("X-Tenant-Id", strconv.FormatInt(tenantID, 10))
	}

	resp, err := client.Do(req)
	if err != nil {
		return clierr.Unreachable(base, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var env Envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, strings.TrimSpace(string(raw)))
	}
	if resp.StatusCode/100 != 2 || !env.Success {
		code, msg := "", ""
		if env.Error != nil {
			code, msg = env.Error.Code, env.Error.Message
		}
		return clierr.FromAPI(method, path, resp.StatusCode, code, msg)
	}
	if out == nil {
		return nil
	}
	if len(env.Comparison) > 0 && string(env.Comparison) != "null" {
		combined, err := json.Marshal(struct {
			Data       json.RawMessage `json:"data"`
			Comparison json.RawMessage `json:"comparison"`
		}{Data: env.Data, Comparison: env.Comparison})
		if err != nil {
			return err
		}
		return decodeData(combined, out)
	}
	return decodeData(env.Data, out)
}

// Client returns an HTTP client that verifies TLS against the system root CAs
// and refuses to negotiate below TLS 1.2. Certificate verification is never
// disabled: there is deliberately no knob for it.
func Client(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:   timeout,
		Transport: Transport(),
	}
}

// Transport returns the shared hardened transport. It clones Go's default so
// proxy support, connection pooling, and HTTP/2 keep their tuned defaults, and
// only replaces the TLS policy.
func Transport() *http.Transport {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.TLSClientConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
		// RootCAs nil = system trust store.
	}
	return tr
}

func decodeData(raw []byte, out any) error {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	return dec.Decode(out)
}
