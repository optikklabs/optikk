package apiclient

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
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
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called++
		if r.URL.Path != "/api/v1/auth/cli/refresh" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		var req map[string]string
		_ = json.NewDecoder(r.Body).Decode(&req)
		if req["refreshToken"] != "rt-old" {
			t.Errorf("refreshToken = %q, want rt-old", req["refreshToken"])
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"accessToken":      fresh,
				"expiresIn":        900,
				"refreshToken":     "rt-new",
				"refreshExpiresIn": 3600,
				"user":             map[string]any{"id": 5, "email": "u@optikk.in"},
				"tenant":           map[string]any{"id": 2, "name": "acme"},
			},
		})
	}))
	defer srv.Close()

	expired := makeTestJWT(time.Now().Add(-1 * time.Minute))
	if err := SaveSession(srv.URL, SessionUpdate{
		AccessToken:      expired,
		RefreshToken:     "rt-old",
		RefreshExpiresIn: 3600,
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	got, err := EnsureAccessToken(context.Background(), srv.URL)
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

	// Second call must reuse fresh token without calling refresh again.
	got2, err := EnsureAccessToken(context.Background(), srv.URL)
	if err != nil || got2 != fresh || called != 1 {
		t.Fatalf("second call got=%q err=%v called=%d", got2, err, called)
	}
}

func TestEnsureAccessTokenClearsSessionOnUnauthorized(t *testing.T) {
	isolateHome(t)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": false,
			"error":   map[string]string{"code": "UNAUTHORIZED", "message": "revoked"},
		})
	}))
	defer srv.Close()

	expired := makeTestJWT(time.Now().Add(-1 * time.Minute))
	if err := SaveSession(srv.URL, SessionUpdate{
		AccessToken:  expired,
		RefreshToken: "rt-dead",
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	if _, err := EnsureAccessToken(context.Background(), srv.URL); err == nil {
		t.Fatal("expected error on 401 refresh")
	}
	if _, err := LoadSession(); err == nil {
		t.Fatal("expected local session to be cleared after 401 refresh")
	}
}

func TestEnsureAccessTokenSkipsDiskWriteOnGraceWindowResponse(t *testing.T) {
	isolateHome(t)

	fresh := makeTestJWT(time.Now().Add(15 * time.Minute))
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]any{
				"accessToken": fresh,
				"expiresIn":   900,
			},
		})
	}))
	defer srv.Close()

	expired := makeTestJWT(time.Now().Add(-1 * time.Minute))
	if err := SaveSession(srv.URL, SessionUpdate{
		AccessToken:  expired,
		RefreshToken: "rt-winner",
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	// Grace-window refresh with empty RefreshToken leaves disk untouched.
	got, err := EnsureAccessToken(context.Background(), srv.URL)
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
	if ctx.RefreshToken != "rt-winner" || ctx.Token != expired || ctx.APIURL != srv.URL {
		t.Errorf("grace-window refresh unexpectedly modified disk: %+v", ctx)
	}

	// Different origin must be rejected without sending the refresh token.
	if _, err := EnsureAccessToken(context.Background(), "https://attacker.example.com"); err == nil {
		t.Fatal("expected error when session origin differs from requested apiBase")
	}
}
