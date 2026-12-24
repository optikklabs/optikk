package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDryRunSkipsNetworkAndConfirmation(t *testing.T) {
	isolateHome(t)

	payload := filepath.Join(t.TempDir(), "p.json")
	if err := os.WriteFile(payload, []byte(`{"name":"test"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := [][]string{
		{"--agent", "--api-url", "https://127.0.0.1:1", "dashboards", "delete", "42", "--dry-run"},
		{"--agent", "--api-url", "https://127.0.0.1:1", "dashboards", "create", "--name", "ops", "--dry-run"},
		{"--agent", "--api-url", "https://127.0.0.1:1", "monitors", "delete", "7", "--dry-run"},
		{"--agent", "--api-url", "https://127.0.0.1:1", "monitors", "mute", "7", "--duration", "30m", "--dry-run"},
		{"--agent", "--api-url", "https://127.0.0.1:1", "llm", "datasets", "delete", "3", "--dry-run"},
		{"--agent", "--api-url", "https://127.0.0.1:1", "notifications", "channels", "create", "-f", payload, "--dry-run"},
		{"--agent", "--api-url", "https://127.0.0.1:1", "users", "remove", "9", "--dry-run"},
		{"--agent", "--api-url", "https://127.0.0.1:1", "users", "add", "a@b.com", "--password", "supersecret", "--dry-run"},
		{"--agent", "--api-url", "https://127.0.0.1:1", "auth", "change-password", "--current-password", "old", "--new-password", "new", "--dry-run"},
	}

	for _, args := range cases {
		code, out := runCLI(t, args...)
		if code != 0 {
			t.Errorf("%v: exit = %d, want 0 (out: %s)", args, code, out)
		}
		if !strings.Contains(out, `"dry_run": true`) {
			t.Errorf("%v: missing dry_run envelope: %s", args, out)
		}
		if strings.Contains(out, "supersecret") || strings.Contains(out, `"old"`) {
			t.Errorf("%v: secret leaked in dry-run output: %s", args, out)
		}
	}
}

func TestInvalidColorFlagIsUsageError(t *testing.T) {
	isolateHome(t)
	if code, out := runCLI(t, "--color", "rainbow", "version"); code != 2 {
		t.Fatalf("exit = %d, want 2 (out: %s)", code, out)
	}
}

func TestCompletionValidArgs(t *testing.T) {
	isolateHome(t)
	if code, out := runCLI(t, "completion", "invalid"); code != 2 {
		t.Fatalf("exit = %d, want 2 (out: %s)", code, out)
	}
	if code, out := runCLI(t, "completion", "zsh"); code != 0 || !strings.Contains(out, "compdef") {
		t.Fatalf("zsh completion failed: code=%d len=%d", code, len(out))
	}
}
