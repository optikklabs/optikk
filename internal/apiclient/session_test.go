package apiclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	authv1 "github.com/optikklabs/proto/gen/go/optikk/query/auth/v1"
)

func makeTestJWT(exp time.Time) string {
	hdr := base64.RawURLEncoding.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`))
	body, _ := json.Marshal(map[string]any{"exp": exp.Unix()})
	return hdr + "." + base64.RawURLEncoding.EncodeToString(body) + ".sig"
}

func TestEnsureAccessTokenRefreshesWhenExpired(t *testing.T) {
	isolateHome(t)

	fresh := makeTestJWT(time.Now().Add(15 * time.Minute))
	var called int
	conn := startFakeAuthConn(t, &fakeAuthServer{
		refreshCLIFn: func(_ context.Context, req *authv1.RefreshCLITokenRequest) (*authv1.CLISession, error) {
			called++
			if req.RefreshToken != "rt-old" {
				t.Errorf("refreshToken = %q, want rt-old", req.RefreshToken)
			}
			return &authv1.CLISession{
				AccessToken:      fresh,
				ExpiresIn:        900,
				RefreshToken:     "rt-new",
				RefreshExpiresIn: 3600,
				User:             &authv1.AuthUserSummary{Id: 5, Email: "u@optikk.in"},
				Tenant:           &authv1.AuthTenantSummary{Id: 2, Name: "acme"},
			}, nil
		},
	})

	target := "grpc.optikk.in:443"
	expired := makeTestJWT(time.Now().Add(-1 * time.Minute))
	if err := SaveSession(target, SessionUpdate{
		AccessToken:      expired,
		RefreshToken:     "rt-old",
		RefreshExpiresIn: 3600,
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	got, err := ensureAccessTokenWithClient(context.Background(), target, NewWithConn(target, conn))
	if err != nil {
		t.Fatalf("EnsureAccessToken: %v", err)
	}
	if got != fresh || called != 1 {
		t.Fatalf("got=%q called=%d", got, called)
	}

	ctx, _ := CurrentContext()
	if ctx.RefreshToken != "rt-new" || ctx.Email != "u@optikk.in" || ctx.TenantID != 2 {
		t.Errorf("unexpected saved context: %+v", ctx)
	}

	got2, err := ensureAccessTokenWithClient(context.Background(), target, NewWithConn(target, conn))
	if err != nil || got2 != fresh || called != 1 {
		t.Fatalf("second call got=%q err=%v called=%d", got2, err, called)
	}
}

func TestEnsureAccessTokenClearsSessionOnUnauthorized(t *testing.T) {
	isolateHome(t)

	conn := startFakeAuthConn(t, &fakeAuthServer{
		refreshCLIFn: func(context.Context, *authv1.RefreshCLITokenRequest) (*authv1.CLISession, error) {
			return nil, status.Error(codes.Unauthenticated, "revoked")
		},
	})

	target := "grpc.optikk.in:443"
	expired := makeTestJWT(time.Now().Add(-1 * time.Minute))
	if err := SaveSession(target, SessionUpdate{
		AccessToken:  expired,
		RefreshToken: "rt-dead",
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	if _, err := ensureAccessTokenWithClient(context.Background(), target, NewWithConn(target, conn)); err == nil {
		t.Fatal("expected error on unauthenticated refresh")
	}
	if _, err := LoadSession(); err == nil {
		t.Fatal("expected local session to be cleared after unauthenticated refresh")
	}
}

func TestEnsureAccessTokenSkipsDiskWriteOnGraceWindowResponse(t *testing.T) {
	isolateHome(t)

	fresh := makeTestJWT(time.Now().Add(15 * time.Minute))
	conn := startFakeAuthConn(t, &fakeAuthServer{
		refreshCLIFn: func(context.Context, *authv1.RefreshCLITokenRequest) (*authv1.CLISession, error) {
			return &authv1.CLISession{AccessToken: fresh, ExpiresIn: 900}, nil
		},
	})

	target := "grpc.optikk.in:443"
	expired := makeTestJWT(time.Now().Add(-1 * time.Minute))
	if err := SaveSession(target, SessionUpdate{
		AccessToken:  expired,
		RefreshToken: "rt-winner",
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	got, err := ensureAccessTokenWithClient(context.Background(), target, NewWithConn(target, conn))
	if err != nil {
		t.Fatalf("EnsureAccessToken: %v", err)
	}
	if got != fresh {
		t.Fatalf("got=%q want=%q", got, fresh)
	}
	ctx, err := CurrentContext()
	if err != nil {
		t.Fatalf("CurrentContext: %v", err)
	}
	if ctx.RefreshToken != "rt-winner" || ctx.Token != expired || ctx.GRPCAddr != target {
		t.Errorf("grace-window refresh unexpectedly modified disk: %+v", ctx)
	}

	if _, err := ensureAccessTokenWithClient(context.Background(), "attacker.example.com:443", NewWithConn("attacker.example.com:443", conn)); err == nil {
		t.Fatal("expected error when session origin differs from requested target")
	}
}
