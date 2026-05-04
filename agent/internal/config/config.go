package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/google/uuid"
)

const (
	defaultWindowsConfig = `C:\ProgramData\SentinelForge\agent.json`
	defaultUnixConfig    = "./agent.json"
)

type Config struct {
	TenantID                   string   `json:"tenant_id"`
	AgentID                    string   `json:"agent_id"`
	ServerURL                  string   `json:"server_url"`
	EnrollmentToken            string   `json:"enrollment_token"`
	APIKey                     string   `json:"api_key,omitempty"`
	HeartbeatIntervalSeconds   int      `json:"heartbeat_interval_seconds"`
	TelemetryIntervalSeconds   int      `json:"telemetry_interval_seconds"`
	WatchedPaths               []string `json:"watched_paths"`
	LogLevel                   string   `json:"log_level"`
	EnableProcessMonitoring    bool     `json:"enable_process_monitoring"`
	EnableFileMonitoring       bool     `json:"enable_file_monitoring"`
	EnableNetworkMonitoring    bool     `json:"enable_network_monitoring"`
	EnableResponseActions      bool     `json:"enable_response_actions"`
	EnableRealIsolation        bool     `json:"enable_real_isolation"`
	MaxTelemetryBatchSize      int      `json:"max_telemetry_batch_size"`
	ServicePollIntervalSeconds int      `json:"service_poll_interval_seconds"`
}

func DefaultPath() string {
	if runtime.GOOS == "windows" {
		return defaultWindowsConfig
	}
	return defaultUnixConfig
}

func Default() Config {
	return Config{
		TenantID:                   "tenant-demo",
		AgentID:                    "auto-generated",
		ServerURL:                  "https://TENANT-IP:8443",
		EnrollmentToken:            "CHANGE_ME",
		HeartbeatIntervalSeconds:   30,
		TelemetryIntervalSeconds:   10,
		WatchedPaths:               []string{`C:\Users`, `C:\ProgramData`, `C:\Windows\Temp`},
		LogLevel:                   "info",
		EnableProcessMonitoring:    true,
		EnableFileMonitoring:       true,
		EnableNetworkMonitoring:    true,
		EnableResponseActions:      true,
		EnableRealIsolation:        false,
		MaxTelemetryBatchSize:      250,
		ServicePollIntervalSeconds: 20,
	}
}

func LoadOrCreate(path string) (Config, error) {
	if strings.TrimSpace(path) == "" {
		path = DefaultPath()
	}

	cfg := Default()
	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return Config{}, fmt.Errorf("read config: %w", err)
		}
		if err := ensureAgentID(&cfg); err != nil {
			return Config{}, err
		}
		if err := Save(path, cfg); err != nil {
			return Config{}, err
		}
		return cfg, nil
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	if err := ensureAgentID(&cfg); err != nil {
		return Config{}, err
	}
	return cfg, Save(path, cfg)
}

func Save(path string, cfg Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func (c Config) Validate() error {
	if strings.TrimSpace(c.TenantID) == "" {
		return errors.New("tenant_id is required")
	}
	if strings.TrimSpace(c.ServerURL) == "" {
		return errors.New("server_url is required")
	}
	if c.HeartbeatIntervalSeconds < 5 {
		return errors.New("heartbeat_interval_seconds must be at least 5")
	}
	if c.TelemetryIntervalSeconds < 3 {
		return errors.New("telemetry_interval_seconds must be at least 3")
	}
	if c.MaxTelemetryBatchSize <= 0 {
		return errors.New("max_telemetry_batch_size must be positive")
	}
	return nil
}

func (c Config) LogPath() string {
	if runtime.GOOS == "windows" {
		return `C:\ProgramData\SentinelForge\logs\agent.log`
	}
	return "./logs/agent.log"
}

func (c Config) QuarantinePath() string {
	if runtime.GOOS == "windows" {
		return `C:\ProgramData\SentinelForge\quarantine`
	}
	return "./quarantine"
}

func (c Config) StatePath() string {
	if runtime.GOOS == "windows" {
		return `C:\ProgramData\SentinelForge\state.json`
	}
	return "./state.json"
}

func ensureAgentID(cfg *Config) error {
	id := strings.TrimSpace(cfg.AgentID)
	if id == "" || strings.EqualFold(id, "auto-generated") {
		cfg.AgentID = uuid.NewString()
	}
	return nil
}
