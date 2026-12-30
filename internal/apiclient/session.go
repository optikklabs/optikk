package apiclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/optikklabs/optikk/v2/internal/clierr"
)

const accessRefreshLeeway = 60 * time.Second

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

// EnsureAccessToken returns a usable JWT, refreshing via gRPC when near expiry.
// Concurrent losers receive an empty RefreshToken during the grace window and
// must not overwrite the winner's rotated refresh token on disk.
func EnsureAccessToken(ctx context.Context, target string) (string, error) {
	return ensureAccessTokenWithClient(ctx, target, New(target))
}

func ensureAccessTokenWithClient(ctx context.Context, target string, client *Client) (string, error) {
	entry, err := LoadSession()
	if err != nil {
		return "", clierr.New(clierr.Auth, "not authenticated", "run: optikk auth login (or set OPTIKK_TOKEN)")
	}
	if entry.GRPCAddr != "" && !strings.EqualFold(strings.TrimRight(entry.GRPCAddr, "/"), strings.TrimRight(target, "/")) {
		return "", clierr.New(
			clierr.Auth,
			fmt.Sprintf("cached session is for %s, not %s", entry.GRPCAddr, target),
			"run: optikk auth login (or switch context with optikk auth switch)",
		)
	}
	if tokenUsable(entry.Token) {
		return entry.Token, nil
	}
	if entry.RefreshToken == "" {
		return "", clierr.New(clierr.Auth, "session expired", "run: optikk auth login")
	}

	defer func() { _ = client.Close() }()
	refreshed, err := client.RefreshCLIToken(ctx, entry.RefreshToken)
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
	if err := SaveSession(target, refreshed.ToUpdate()); err != nil {
		return "", err
	}
	return refreshed.AccessToken, nil
}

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

func tokenUsable(jwt string) bool {
	claims := DecodeJWTClaims(jwt)
	exp, ok := claims["exp"].(float64)
	if !ok || exp <= 0 {
		return false
	}
	return time.Until(time.Unix(int64(exp), 0)) > accessRefreshLeeway
}
