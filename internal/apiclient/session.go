package apiclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/optikklabs/optikk/internal/clierr"
)

const accessRefreshLeeway = 60 * time.Second

// DeviceName returns a human-readable identifier sent during CLI login, or ""
// when the hostname cannot be determined.
func DeviceName() string {
	host, err := os.Hostname()
	if err != nil {
		return ""
	}
	trimmed := strings.TrimSpace(host)
	if trimmed == "" {
		return ""
	}
	return fmt.Sprintf("%s (%s)", trimmed, runtime.GOOS)
}

// EnsureAccessToken returns a valid access JWT for the current context,
// refreshing it via /v1/auth/cli/refresh when expired or within 60 seconds of
// expiry. Concurrent CLI processes rely on the server's reuse grace window;
// grace-window responses (empty RefreshToken) are returned without overwriting
// disk so a loser never clobbers the winner's rotated refresh token.
func EnsureAccessToken(ctx context.Context, apiBase string) (string, error) {
	entry, err := LoadSession()
	if err != nil {
		return "", clierr.New(clierr.Auth, "not authenticated", "run: optikk auth login (or set OPTIKK_TOKEN)")
	}
	if entry.APIURL != "" && !sameOrigin(entry.APIURL, apiBase) {
		return "", clierr.New(
			clierr.Auth,
			fmt.Sprintf("cached session is for %s, not %s", entry.APIURL, apiBase),
			"run: optikk auth login (or switch context with optikk auth switch)",
		)
	}
	if tokenUsable(entry.Token) {
		return entry.Token, nil
	}
	if entry.RefreshToken == "" {
		return "", clierr.New(clierr.Auth, "session expired", "run: optikk auth login")
	}

	refreshed, err := New(apiBase).RefreshCLIToken(ctx, entry.RefreshToken)
	if err != nil {
		var cliErr *clierr.Error
		if errors.As(err, &cliErr) && cliErr.Kind == clierr.Auth {
			_ = ClearSession()
			return "", clierr.New(clierr.Auth, "session expired or revoked", "run: optikk auth login")
		}
		return "", err
	}
	if refreshed.RefreshToken == "" {
		return refreshed.AccessToken, nil
	}
	if err := SaveSession(apiBase, refreshed.ToUpdate()); err != nil {
		return "", err
	}
	return refreshed.AccessToken, nil
}

// DecodeJWTClaims decodes the payload of a JWT without verifying its signature.
func DecodeJWTClaims(token string) map[string]any {
	parts := strings.Split(token, ".")
	if len(parts) < 2 {
		return nil
	}
	b, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil
	}
	var claims map[string]any
	if err := json.Unmarshal(b, &claims); err != nil {
		return nil
	}
	return claims
}

func sameOrigin(a, b string) bool {
	ua, errA := url.Parse(strings.TrimRight(a, "/"))
	ub, errB := url.Parse(strings.TrimRight(b, "/"))
	if errA != nil || errB != nil || ua.Host == "" || ub.Host == "" {
		return strings.EqualFold(strings.TrimRight(a, "/"), strings.TrimRight(b, "/"))
	}
	return strings.EqualFold(ua.Scheme, ub.Scheme) && strings.EqualFold(ua.Host, ub.Host)
}

func tokenUsable(jwt string) bool {
	claims := DecodeJWTClaims(jwt)
	exp, ok := claims["exp"].(float64)
	if !ok || exp <= 0 {
		return false
	}
	return time.Until(time.Unix(int64(exp), 0)) > accessRefreshLeeway
}
