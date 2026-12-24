package oauthloopback

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestGeneratePKCE(t *testing.T) {
	pkce := GeneratePKCE()
	if len(pkce.Verifier) != 43 || len(pkce.Challenge) != 43 {
		t.Fatalf("unexpected lengths: verifier=%d challenge=%d", len(pkce.Verifier), len(pkce.Challenge))
	}
	sum := sha256.Sum256([]byte(pkce.Verifier))
	want := base64.RawURLEncoding.EncodeToString(sum[:])
	if pkce.Challenge != want {
		t.Fatalf("challenge mismatch: got %q want %q", pkce.Challenge, want)
	}
}

func TestLoopbackAcceptsValidCallbackAndIgnoresBadState(t *testing.T) {
	state := GenerateState()
	srv, err := Start(state)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	if !strings.HasPrefix(srv.RedirectURI, "http://127.0.0.1:") {
		t.Fatalf("unexpected redirect URI: %q", srv.RedirectURI)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		bad, _ := http.Get(srv.RedirectURI + "?code=evil&state=wrong")
		if bad != nil {
			_ = bad.Body.Close()
		}
		good, _ := http.Get(srv.RedirectURI + "?code=good-code&state=" + state)
		if good != nil {
			_ = good.Body.Close()
		}
	}()

	code, err := srv.Wait(ctx)
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if code != "good-code" {
		t.Fatalf("code = %q, want good-code", code)
	}
}

func TestLoopbackAccessDenied(t *testing.T) {
	state := GenerateState()
	srv, err := Start(state)
	if err != nil {
		t.Fatalf("Start: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	go func() {
		resp, _ := http.Get(srv.RedirectURI + "?error=access_denied&state=" + state)
		if resp != nil {
			_ = resp.Body.Close()
		}
	}()

	_, err = srv.Wait(ctx)
	if !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("got %v, want ErrAccessDenied", err)
	}
}
