package config

import (
	"errors"
	"os"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	Verbose   bool   `yaml:"verbose"`
	GRPCAddr  string `yaml:"grpc_addr"`
	Output    string `yaml:"output"`
	TenantID  int64  `yaml:"team_id"`
	Token     string `yaml:"-"`
	AgentMode bool   `yaml:"-"`
}

func Load(file string) (Config, error) {
	cfg := Config{}
	path, err := resolveConfigFile(file)
	if err != nil {
		return Config{}, err
	}
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, err
		}
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return Config{}, err
		}
	}
	applyEnv(&cfg)
	return cfg, nil
}

func resolveConfigFile(file string) (string, error) {
	if file != "" {
		if _, err := os.Stat(file); err != nil {
			return "", err
		}
		return file, nil
	}
	for _, candidate := range ConfigCandidates() {
		if _, err := os.Stat(candidate); err == nil {
			return candidate, nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return "", err
		}
	}
	return "", nil
}

func applyEnv(cfg *Config) {
	if v := strings.TrimSpace(os.Getenv("OPTIKK_VERBOSE")); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			cfg.Verbose = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("OPTIKK_GRPC_ADDR")); v != "" {
		cfg.GRPCAddr = v
	}
	if v := strings.TrimSpace(os.Getenv("OPTIKK_OUTPUT")); v != "" {
		cfg.Output = v
	}
	if v := strings.TrimSpace(os.Getenv("OPTIKK_TENANT_ID")); v != "" {
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
			cfg.TenantID = parsed
		}
	}
	if v := strings.TrimSpace(os.Getenv("OPTIKK_TOKEN")); v != "" {
		cfg.Token = v
	}
	if v := strings.TrimSpace(os.Getenv("OPTIKK_AGENT")); v != "" {
		if parsed, err := strconv.ParseBool(v); err == nil {
			cfg.AgentMode = parsed
		}
	}
}
