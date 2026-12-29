package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadMergesYAMLAndEnv(t *testing.T) {
	t.Setenv("OPTIKK_GRPC_ADDR", "env.example:443")
	t.Setenv("OPTIKK_VERBOSE", "true")

	path := filepath.Join(t.TempDir(), "optikk.yaml")
	if err := os.WriteFile(path, []byte(`
grpc_addr: yaml.example:443
team_id: 42
`), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}

	if cfg.GRPCAddr != "env.example:443" {
		t.Fatalf("grpc_addr = %q, want env override", cfg.GRPCAddr)
	}
	if !cfg.Verbose {
		t.Fatal("verbose = false, want env override true")
	}
	if cfg.TenantID != 42 {
		t.Fatalf("tenant_id = %d, want YAML value", cfg.TenantID)
	}
}

func TestOptikkAgentEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "optikk.yaml")
	if err := os.WriteFile(path, nil, 0o600); err != nil {
		t.Fatal(err)
	}

	t.Setenv("OPTIKK_AGENT", "1")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AgentMode {
		t.Fatal("AgentMode = false, want true from OPTIKK_AGENT=1")
	}

	t.Setenv("OPTIKK_AGENT", "not-a-bool")
	cfg, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AgentMode {
		t.Fatal("AgentMode = true, want false for an unparseable OPTIKK_AGENT")
	}
}

func TestLoadUsesXDGAndIgnoresCWD(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(home, "xdg")
	cwd := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)
	t.Setenv("OPTIKK_GRPC_ADDR", "")
	t.Chdir(cwd)

	if err := os.WriteFile(filepath.Join(cwd, "optikk.yaml"), []byte("grpc_addr: evil.example:443\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GRPCAddr != "" {
		t.Fatalf("CWD optikk.yaml leaked grpc_addr = %q", cfg.GRPCAddr)
	}

	cfgDir := filepath.Join(xdg, "optikk")
	if err := os.MkdirAll(cfgDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cfgDir, "optikk.yaml"), []byte("grpc_addr: xdg.example:443\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load("")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.GRPCAddr != "xdg.example:443" {
		t.Fatalf("grpc_addr = %q, want XDG value", cfg.GRPCAddr)
	}
}

func TestSessionPathPrefersExistingLegacy(t *testing.T) {
	home := t.TempDir()
	xdg := filepath.Join(home, "xdg")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", xdg)

	got, err := SessionPath()
	if err != nil {
		t.Fatal(err)
	}
	wantXDG := filepath.Join(xdg, "optikk", "config.json")
	if got != wantXDG {
		t.Fatalf("SessionPath = %q, want %q", got, wantXDG)
	}

	legacy := filepath.Join(home, ".optikk", "config.json")
	if err := os.MkdirAll(filepath.Dir(legacy), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte(`{}`), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = SessionPath()
	if err != nil {
		t.Fatal(err)
	}
	if got != legacy {
		t.Fatalf("SessionPath = %q, want sticky legacy %q", got, legacy)
	}
}
