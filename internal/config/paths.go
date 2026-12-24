package config

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	appDirName         = "optikk"
	legacyDirName      = ".optikk"
	sessionFileName    = "config.json"
	defaultConfigLabel = "~/.config/optikk/config.json"
)

// ConfigDir returns the XDG config directory for optikk:
// $XDG_CONFIG_HOME/optikk (when set to an absolute path), else ~/.config/optikk.
func ConfigDir() (string, error) {
	if xdg := strings.TrimSpace(os.Getenv("XDG_CONFIG_HOME")); xdg != "" && filepath.IsAbs(xdg) {
		return filepath.Join(xdg, appDirName), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", appDirName), nil
}

// LegacyDir returns the pre-XDG ~/.optikk directory.
func LegacyDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, legacyDirName), nil
}

// SessionPath returns the active session/context JSON path.
// If a legacy ~/.optikk/config.json exists and the XDG file does not, both
// reads and writes stay on the legacy file to avoid split-brain state.
func SessionPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	xdgPath := filepath.Join(dir, sessionFileName)
	if fileExists(xdgPath) {
		return xdgPath, nil
	}
	if legacyDir, err := LegacyDir(); err == nil {
		legacyPath := filepath.Join(legacyDir, sessionFileName)
		if fileExists(legacyPath) {
			return legacyPath, nil
		}
	}
	return xdgPath, nil
}

// DisplaySessionPath returns a short human-readable path for help and status output.
func DisplaySessionPath() string {
	path, err := SessionPath()
	if err != nil {
		return defaultConfigLabel
	}
	if home, err := os.UserHomeDir(); err == nil {
		if rel, err := filepath.Rel(home, path); err == nil && !strings.HasPrefix(rel, "..") {
			return filepath.Join("~", rel)
		}
	}
	return path
}

// ConfigCandidates returns default config file search paths (XDG first, then
// legacy ~/.optikk). CWD files are intentionally excluded so untrusted
// repositories cannot redirect API traffic; pass --config explicitly instead.
func ConfigCandidates() []string {
	var out []string
	if dir, err := ConfigDir(); err == nil {
		out = append(out, filepath.Join(dir, "config"), filepath.Join(dir, "optikk.yaml"))
	}
	if legacyDir, err := LegacyDir(); err == nil {
		out = append(out, filepath.Join(legacyDir, "config"), filepath.Join(legacyDir, "optikk.yaml"))
	}
	return out
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
