package apiclient

import (
	"os"
	"path/filepath"
	"testing"
)

func isolateHome(t *testing.T) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
}

func TestContextAndSessionRoundTrip(t *testing.T) {
	isolateHome(t)

	if err := SetContext("prod", "https://api.optikk.in", 4); err != nil {
		t.Fatalf("SetContext: %v", err)
	}
	if err := UseContext("prod"); err != nil {
		t.Fatalf("UseContext: %v", err)
	}
	if err := SaveSession("https://api.optikk.in", SessionUpdate{
		AccessToken:      "jwt-123",
		RefreshToken:     "rt-456",
		RefreshExpiresIn: 3600,
		Email:            "dev@optikk.in",
		TenantID:         4,
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	ctx, err := CurrentContext()
	if err != nil {
		t.Fatalf("CurrentContext: %v", err)
	}
	if ctx.TenantID != 4 || ctx.Token != "jwt-123" || ctx.RefreshToken != "rt-456" || ctx.Email != "dev@optikk.in" || ctx.RefreshExpiresAt == "" {
		t.Errorf("unexpected current context: %+v", ctx)
	}

	// File permissions must stay 0600 after atomic write.
	info, err := os.Stat(filepath.Join(os.Getenv("HOME"), ".optikk", "config.json"))
	if err != nil {
		t.Fatalf("stat config.json: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("config.json perm = %o, want 0600", perm)
	}

	if err := UseContext("missing"); err == nil {
		t.Error("UseContext on unknown name should error")
	}
}

func TestSaveSessionReplacesPreviousSession(t *testing.T) {
	isolateHome(t)

	if err := SaveSession("https://api.optikk.in", SessionUpdate{
		AccessToken:      "jwt-1",
		RefreshToken:     "rt-old",
		RefreshExpiresIn: 3600,
		Email:            "old@optikk.in",
		TenantID:         9,
	}); err != nil {
		t.Fatalf("SaveSession initial: %v", err)
	}
	if err := SaveSession("https://api.optikk.in", SessionUpdate{AccessToken: "jwt-2"}); err != nil {
		t.Fatalf("SaveSession update: %v", err)
	}
	ctx, err := CurrentContext()
	if err != nil {
		t.Fatalf("CurrentContext: %v", err)
	}
	if ctx.Token != "jwt-2" || ctx.RefreshToken != "" || ctx.RefreshExpiresAt != "" || ctx.Email != "" || ctx.TenantID != 0 {
		t.Errorf("previous session fields leaked: %+v", ctx)
	}
}

func TestLoadSessionNoSession(t *testing.T) {
	isolateHome(t)
	if _, err := LoadSession(); err == nil {
		t.Error("LoadSession with no config should error")
	}
}

func TestClearSessionClearsTokensAndIdentity(t *testing.T) {
	isolateHome(t)

	if err := SaveSession("https://api.optikk.in", SessionUpdate{
		AccessToken:      "jwt-abc",
		RefreshToken:     "rt-abc",
		RefreshExpiresIn: 3600,
		Email:            "dev@optikk.in",
		TenantID:         3,
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}
	if err := ClearSession(); err != nil {
		t.Fatalf("ClearSession: %v", err)
	}
	if _, err := LoadSession(); err == nil {
		t.Error("LoadSession should error after ClearSession")
	}

	ctx, err := CurrentContext()
	if err != nil {
		t.Fatalf("CurrentContext: %v", err)
	}
	if ctx.APIURL != "https://api.optikk.in" || ctx.TenantID != 3 || ctx.Token != "" || ctx.RefreshToken != "" || ctx.Email != "" {
		t.Errorf("expected preserved api_url/team_id with cleared session, got %+v", ctx)
	}
}

func TestClearSessionNoSession(t *testing.T) {
	isolateHome(t)
	if err := ClearSession(); err != nil {
		t.Errorf("ClearSession with no session should be a no-op, got %v", err)
	}
}
