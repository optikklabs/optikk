package apiclient

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/optikklabs/optikk/internal/clierr"
	"github.com/optikklabs/optikk/internal/config"
	"github.com/zalando/go-keyring"
)

// Context is one named CLI profile: API target, identity metadata, and session tokens.
type Context struct {
	APIURL           string `json:"api_url"`
	TenantID         int64  `json:"team_id,omitempty"`
	Email            string `json:"email,omitempty"`
	Storage          string `json:"storage,omitempty"`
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

// cliConfig is the on-disk CLI config and session metadata store (XDG or legacy ~/.optikk).
type cliConfig struct {
	CurrentContext string             `json:"current_context"`
	Contexts       map[string]Context `json:"contexts"`
}

type secretPayload struct {
	Token        string `json:"token,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
}

type secretStore interface {
	Get(service, account string) (string, error)
	Set(service, account, value string) error
	Delete(service, account string) error
}

type osKeyring struct{}

func (osKeyring) Get(service, account string) (string, error) {
	return keyring.Get(service, account)
}
func (osKeyring) Set(service, account, value string) error {
	return keyring.Set(service, account, value)
}
func (osKeyring) Delete(service, account string) error {
	return keyring.Delete(service, account)
}

const (
	defaultContextName = "default"
	keyringService     = "optikk-cli"
	storageKeyring     = "keyring"
)

var (
	secrets         secretStore = osKeyring{}
	keyringWarnOnce sync.Once
)

func keyringAccount(contextName string) string {
	return "context:" + contextName
}

func keyringDisabled() bool {
	v := strings.TrimSpace(os.Getenv("OPTIKK_NO_KEYRING"))
	if v == "" {
		return false
	}
	b, err := strconv.ParseBool(v)
	return err == nil && b
}

func storeSecrets(contextName, token, refreshToken string) error {
	data, err := json.Marshal(secretPayload{Token: token, RefreshToken: refreshToken})
	if err != nil {
		return err
	}
	err = secrets.Set(keyringService, keyringAccount(contextName), string(data))
	if errors.Is(err, keyring.ErrSetDataTooBig) && refreshToken != "" {
		// Fall back to storing only the compact refresh token when a large JWT
		// exceeds platform keyring item limits (e.g. macOS security -i 4095B line cap).
		data, err = json.Marshal(secretPayload{RefreshToken: refreshToken})
		if err != nil {
			return err
		}
		err = secrets.Set(keyringService, keyringAccount(contextName), string(data))
	}
	return err
}

func loadSecrets(contextName string) (secretPayload, error) {
	raw, err := secrets.Get(keyringService, keyringAccount(contextName))
	if err != nil {
		return secretPayload{}, err
	}
	var payload secretPayload
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		return secretPayload{}, fmt.Errorf("decode keyring session: %w", err)
	}
	return payload, nil
}

func deleteSecrets(contextName string) {
	if keyringDisabled() {
		return
	}
	_ = secrets.Delete(keyringService, keyringAccount(contextName))
}

func warnKeyringFallback(err error, path string) {
	keyringWarnOnce.Do(func() {
		_, _ = fmt.Fprintf(os.Stderr, "warning: OS keyring unavailable (%v); storing session in %s (mode 0600)\n", err, path)
	})
}

func configPath() (string, error) {
	return config.SessionPath()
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
// Secrets go to the OS keyring unless OPTIKK_NO_KEYRING=1; if a context was
// previously stored in the keyring and the keyring is unavailable, SaveSession
// refuses to downgrade silently to plaintext.
func SaveSession(apiBase string, s SessionUpdate) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	name := currentName(cfg)
	entry := cfg.Contexts[name]
	entry.APIURL = apiBase
	entry.RefreshExpiresAt = ""
	if s.RefreshToken != "" && s.RefreshExpiresIn > 0 {
		entry.RefreshExpiresAt = time.Now().UTC().Add(time.Duration(s.RefreshExpiresIn) * time.Second).Format(time.RFC3339)
	}
	entry.Email = s.Email
	entry.TenantID = s.TenantID

	if s.AccessToken == "" && s.RefreshToken == "" {
		deleteSecrets(name)
		entry.Storage = ""
		entry.Token = ""
		entry.RefreshToken = ""
	} else if keyringDisabled() {
		entry.Storage = ""
		entry.Token = s.AccessToken
		entry.RefreshToken = s.RefreshToken
	} else if err := storeSecrets(name, s.AccessToken, s.RefreshToken); err == nil {
		entry.Storage = storageKeyring
		entry.Token = ""
		entry.RefreshToken = ""
	} else if entry.Storage == storageKeyring {
		return clierr.New(
			clierr.Auth,
			"OS keyring unavailable: "+err.Error(),
			"unlock your keyring, or set OPTIKK_NO_KEYRING=1 to store credentials in config.json",
		)
	} else {
		path, _ := configPath()
		warnKeyringFallback(err, path)
		entry.Storage = ""
		entry.Token = s.AccessToken
		entry.RefreshToken = s.RefreshToken
	}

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
	name := currentName(cfg)
	entry := cfg.Contexts[name]
	if entry.Storage == storageKeyring {
		if keyringDisabled() {
			return Context{}, clierr.New(clierr.Auth, "session is stored in OS keyring, but OPTIKK_NO_KEYRING is set", "unset OPTIKK_NO_KEYRING or run: optikk auth login")
		}
		payload, err := loadSecrets(name)
		if errors.Is(err, keyring.ErrNotFound) {
			return Context{}, fmt.Errorf("no cached session; run: optikk auth login")
		}
		if err != nil {
			return Context{}, clierr.New(
				clierr.Auth,
				"OS keyring unavailable: "+err.Error(),
				"unlock your keyring, or re-authenticate with OPTIKK_NO_KEYRING=1",
			)
		}
		entry.Token = payload.Token
		entry.RefreshToken = payload.RefreshToken
		if entry.Token == "" && entry.RefreshToken == "" {
			return Context{}, fmt.Errorf("no cached session; run: optikk auth login")
		}
		return entry, nil
	}
	if entry.Token == "" && entry.RefreshToken == "" {
		return Context{}, fmt.Errorf("no cached session; run: optikk auth login")
	}
	// Migrate legacy plaintext tokens into the OS keyring when available.
	if !keyringDisabled() {
		if err := storeSecrets(name, entry.Token, entry.RefreshToken); err == nil {
			migrated := entry
			migrated.Storage = storageKeyring
			migrated.Token = ""
			migrated.RefreshToken = ""
			cfg.Contexts[name] = migrated
			_ = saveConfig(cfg)
		}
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
	if entry.Storage == storageKeyring {
		deleteSecrets(name)
	}
	entry.Storage = ""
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

// DeleteContext removes a context and any keyring entry stored for it.
func DeleteContext(name string) error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	entry, ok := cfg.Contexts[name]
	if !ok {
		return fmt.Errorf("no such context %q", name)
	}
	if entry.Storage == storageKeyring {
		deleteSecrets(name)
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
