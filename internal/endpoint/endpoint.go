package endpoint

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

const (
	GRPCAddr = "grpc.optikk.in:443"
	AppURL   = "https://app.optikk.in"
	SiteURL  = "https://optikk.in"
	DocsURL  = "https://docs.optikk.dev"
)

var ErrInsecure = errors.New("grpc address must use TLS (grpcs://host:port or host:port)")

func Resolve(explicit, contextAddr string) (string, error) {
	for _, candidate := range []string{explicit, contextAddr} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		return validate(candidate)
	}
	return GRPCAddr, nil
}

func validate(raw string) (string, error) {
	if strings.Contains(raw, "://") {
		u, err := url.Parse(raw)
		if err != nil {
			return "", fmt.Errorf("%q is not a valid gRPC address: %w", raw, err)
		}
		if u.Scheme != "grpcs" || u.Host == "" {
			return "", fmt.Errorf("%w, got %q\n  optikk v2 uses gRPC over TLS 1.3 — use %s (or grpcs://host:port)",
				ErrInsecure, raw, GRPCAddr)
		}
		return ensurePort(u.Host)
	}
	return ensurePort(raw)
}

func ensurePort(hostport string) (string, error) {
	hostport = strings.TrimRight(strings.TrimSpace(hostport), "/")
	if hostport == "" || strings.Contains(hostport, "/") {
		return "", fmt.Errorf("%w, got %q", ErrInsecure, hostport)
	}
	if _, _, err := net.SplitHostPort(hostport); err == nil {
		return hostport, nil
	}
	if strings.Contains(hostport, ":") && !strings.HasPrefix(hostport, "[") {
		return "", fmt.Errorf("%w, got %q", ErrInsecure, hostport)
	}
	return net.JoinHostPort(strings.Trim(hostport, "[]"), "443"), nil
}
