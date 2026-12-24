package apiclient

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/optikklabs/optikk/internal/clierr"
	"github.com/zalando/go-keyring"
)

type fakeKeyring struct {
	items map[string]string
	err   error
}

func newFakeKeyring() *fakeKeyring {
	return &fakeKeyring{items: map[string]string{}}
}

func (f *fakeKeyring) key(service, account string) string { return service + "|" + account }

func (f *fakeKeyring) Get(service, account string) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	v, ok := f.items[f.key(service, account)]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return v, nil
}

func (f *fakeKeyring) Set(service, account, value string) error {
	if f.err != nil {
		return f.err
	}
	f.items[f.key(service, account)] = value
	return nil
}

func (f *fakeKeyring) Delete(service, account string) error {
	if f.err != nil {
		return f.err
	}
	delete(f.items, f.key(service, account))
	return nil
}

func isolateHome(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "xdg"))
	t.Setenv("OPTIKK_NO_KEYRING", "1")
}

func withFakeKeyring(t *testing.T) *fakeKeyring {
	t.Helper()
	fk := newFakeKeyring()
	prev := secrets
	secrets = fk
	t.Setenv("OPTIKK_NO_KEYRING", "")
	t.Cleanup(func() { secrets = prev })
	return fk
}

func TestContextAndSessionRoundTripPlaintextFallback(t *testing.T) {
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

	ctx, err := LoadSession()
	if err != nil {
		t.Fatalf("LoadSession: %v", err)
	}
	if ctx.TenantID != 4 || ctx.Token != "jwt-123" || ctx.RefreshToken != "rt-456" || ctx.Email != "dev@optikk.in" || ctx.RefreshExpiresAt == "" {
		t.Errorf("unexpected current context: %+v", ctx)
	}

	// File lands under XDG_CONFIG_HOME with 0600 permissions.
	info, err := os.Stat(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "optikk", "config.json"))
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

func TestKeyringStoresSecretsOutOfConfigAndCleansUp(t *testing.T) {
	isolateHome(t)
	fk := withFakeKeyring(t)

	if err := SaveSession("https://api.optikk.in", SessionUpdate{
		AccessToken:      "jwt-secret",
		RefreshToken:     "rt-secret",
		RefreshExpiresIn: 3600,
		Email:            "dev@optikk.in",
		TenantID:         7,
	}); err != nil {
		t.Fatalf("SaveSession: %v", err)
	}

	raw, err := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "optikk", "config.json"))
	if err != nil {
		t.Fatalf("read config.json: %v", err)
	}
	if strings.Contains(string(raw), "jwt-secret") || strings.Contains(string(raw), "rt-secret") {
		t.Fatalf("plaintext secret leaked to config.json: %s", raw)
	}

	loaded, err := LoadSession()
	if err != nil {
		t.Fatalf("LoadSession: %v", err)
	}
	if loaded.Token != "jwt-secret" || loaded.RefreshToken != "rt-secret" {
		t.Fatalf("unexpected loaded session: %+v", loaded)
	}

	// Locked keyring must fail with clierr.Auth, never silently downgrade.
	fk.err = errors.New("keychain locked")
	if _, err := LoadSession(); clierr.ExitCode(err) != 3 {
		t.Fatalf("locked LoadSession exit = %d, want 3 (%v)", clierr.ExitCode(err), err)
	}
	if err := SaveSession("https://api.optikk.in", SessionUpdate{AccessToken: "jwt-2"}); clierr.ExitCode(err) != 3 {
		t.Fatalf("locked SaveSession exit = %d, want 3 (%v)", clierr.ExitCode(err), err)
	}

	fk.err = nil
	if err := DeleteContext(defaultContextName); err != nil {
		t.Fatalf("DeleteContext: %v", err)
	}
	if len(fk.items) != 0 {
		t.Fatalf("DeleteContext left orphaned keyring items: %+v", fk.items)
	}
}

func TestLegacyPlaintextMigratesToKeyring(t *testing.T) {
	isolateHome(t)
	if err := SaveSession("https://api.optikk.in", SessionUpdate{
		AccessToken:  "jwt-legacy",
		RefreshToken: "rt-legacy",
	}); err != nil {
		t.Fatalf("SaveSession legacy: %v", err)
	}

	fk := withFakeKeyring(t)
	loaded, err := LoadSession()
	if err != nil {
		t.Fatalf("LoadSession migrate: %v", err)
	}
	if loaded.Token != "jwt-legacy" || loaded.RefreshToken != "rt-legacy" {
		t.Fatalf("unexpected migrated session: %+v", loaded)
	}
	if len(fk.items) != 1 {
		t.Fatalf("expected keyring entry after migration, got %+v", fk.items)
	}
	raw, _ := os.ReadFile(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "optikk", "config.json"))
	if strings.Contains(string(raw), "jwt-legacy") || strings.Contains(string(raw), "rt-legacy") {
		t.Fatalf("legacy plaintext secret was not stripped after migration: %s", raw)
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
