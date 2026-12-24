package apiclient

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"time"
)

// Context is one named CLI profile: API target, identity metadata, and session tokens.
type Context struct {
	APIURL           string `json:"api_url"`
	TenantID         int64  `json:"team_id,omitempty"`
	Email            string `json:"email,omitempty"`
	Token            string `json:"token,omitempty"`
	RefreshToken     string `json:"refresh_token,omitempty"`
	RefreshExpiresAt string `json:"refresh_expires_at,omitempty"`
}

// SessionUpdate carries session data returned by login, refresh, signup, or email verify.
type SessionUpdate struct {
	AccessToken      string
	RefreshToken     string
	RefreshExpiresIn int
	Email            string
	TenantID         int64
}

// cliConfig is the single on-disk CLI config and session store at ~/.optikk/config.json.
type cliConfig struct {
	CurrentContext string             `json:"current_context"`
	Contexts       map[string]Context `json:"contexts"`
}

const defaultContextName = "default"

func optikkDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".optikk"), nil
}

func configPath() (string, error) {
	dir, err := optikkDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "config.json"), nil
}

func loadConfig() (cliConfig, error) {
	path, err := configPath()
	if err != nil {
		return cliConfig{}, err
	}
	b, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cliConfig{CurrentContext: defaultContextName, Contexts: map[string]Context{}}, nil
		}
		return cliConfig{}, err
	}
	var cfg cliConfig
	if err := json.Unmarshal(b, &cfg); err != nil {
		return cliConfig{}, err
	}
	if cfg.Contexts == nil {
		cfg.Contexts = map[string]Context{}
	}
	return cfg, nil
}

func saveConfig(cfg cliConfig) error {
	path, err := configPath()
	if err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Chmod(0o600); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

func currentName(cfg cliConfig) string {
	if cfg.CurrentContext != "" {
		return cfg.CurrentContext
	}
	return defaultContextName
}

// SaveSession replaces tokens and identity metadata under the current context.
func SaveSession(apiBase string, s SessionUpdate) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	name := currentName(cfg)
	entry := cfg.Contexts[name]
	entry.APIURL = apiBase
	entry.Token = s.AccessToken
	entry.RefreshToken = s.RefreshToken
	entry.RefreshExpiresAt = ""
	if s.RefreshToken != "" && s.RefreshExpiresIn > 0 {
		entry.RefreshExpiresAt = time.Now().UTC().Add(time.Duration(s.RefreshExpiresIn) * time.Second).Format(time.RFC3339)
	}
	entry.Email = s.Email
	entry.TenantID = s.TenantID
	cfg.Contexts[name] = entry
	cfg.CurrentContext = name
	return saveConfig(cfg)
}

// LoadSession returns the current context when it holds an access or refresh token.
func LoadSession() (Context, error) {
	cfg, err := loadConfig()
	if err != nil {
		return Context{}, err
	}
	entry := cfg.Contexts[currentName(cfg)]
	if entry.Token == "" && entry.RefreshToken == "" {
		return Context{}, fmt.Errorf("no cached session; run: optikk auth login")
	}
	return entry, nil
}

// ClearSession removes tokens and identity from the current context, preserving api_url and team_id.
func ClearSession() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	name := currentName(cfg)
	entry, ok := cfg.Contexts[name]
	if !ok {
		return nil
	}
	entry.Token = ""
	entry.RefreshToken = ""
	entry.RefreshExpiresAt = ""
	entry.Email = ""
	cfg.Contexts[name] = entry
	return saveConfig(cfg)
}

// CurrentContext returns the active context.
func CurrentContext() (Context, error) {
	cfg, err := loadConfig()
	if err != nil {
		return Context{}, err
	}
	return cfg.Contexts[currentName(cfg)], nil
}

// SetContext upserts a context's API URL and tenant, preserving any session.
func SetContext(name, apiURL string, tenantID int64) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	entry := cfg.Contexts[name]
	entry.APIURL = apiURL
	entry.TenantID = tenantID
	cfg.Contexts[name] = entry
	if cfg.CurrentContext == "" {
		cfg.CurrentContext = name
	}
	return saveConfig(cfg)
}

// SetContextValue sets a single field on a named context ("api_url" or "tenant_id").
func SetContextValue(name, key, value string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	entry := cfg.Contexts[name]
	switch key {
	case "api_url":
		entry.APIURL = value
	case "tenant_id":
		id, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("tenant_id must be a number, got %q", value)
		}
		entry.TenantID = id
	default:
		return fmt.Errorf("unknown key %q; supported keys: api_url, tenant_id", key)
	}
	cfg.Contexts[name] = entry
	if cfg.CurrentContext == "" {
		cfg.CurrentContext = name
	}
	return saveConfig(cfg)
}

// UnsetContextValue clears a single field on a named context.
func UnsetContextValue(name, key string) error {
	switch key {
	case "api_url":
		return SetContextValue(name, key, "")
	case "tenant_id":
		return SetContextValue(name, key, "0")
	default:
		return fmt.Errorf("unknown key %q; supported keys: api_url, tenant_id", key)
	}
}

// DeleteContext removes a context.
func DeleteContext(name string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if _, ok := cfg.Contexts[name]; !ok {
		return fmt.Errorf("no such context %q", name)
	}
	delete(cfg.Contexts, name)
	if cfg.CurrentContext == name {
		cfg.CurrentContext = ""
	}
	return saveConfig(cfg)
}

// CurrentContextName returns the name of the active context.
func CurrentContextName() (string, error) {
	cfg, err := loadConfig()
	if err != nil {
		return "", err
	}
	name := currentName(cfg)
	if _, ok := cfg.Contexts[name]; !ok {
		return "", fmt.Errorf("no context is set; create one with: optikk config init")
	}
	return name, nil
}

// UseContext switches the active context, erroring if it does not exist.
func UseContext(name string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	if _, ok := cfg.Contexts[name]; !ok {
		return fmt.Errorf("no such context %q; create it with: optikk config set-context %s --api-url <url>", name, name)
	}
	cfg.CurrentContext = name
	return saveConfig(cfg)
}

// ListContexts returns all contexts (sorted names) and the current one.
func ListContexts() (names []string, contexts map[string]Context, current string, err error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, nil, "", err
	}
	for name := range cfg.Contexts {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, cfg.Contexts, currentName(cfg), nil
}
