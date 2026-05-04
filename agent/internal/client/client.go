package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/sentinelforge/edr-agent/internal/config"
	"github.com/sentinelforge/edr-agent/internal/models"
)

type Client struct {
	cfg    config.Config
	http   *http.Client
	logger *slog.Logger
}

func New(cfg config.Config, logger *slog.Logger) *Client {
	return &Client{
		cfg: cfg,
		http: &http.Client{
			Timeout: 15 * time.Second,
		},
		logger: logger,
	}
}

func (c *Client) Enroll(ctx context.Context, info models.SystemInfo) (models.EnrollResponse, error) {
	payload := models.EnrollRequest{
		TenantID:        c.cfg.TenantID,
		AgentID:         c.cfg.AgentID,
		EnrollmentToken: c.cfg.EnrollmentToken,
		Hostname:        info.Hostname,
		SystemInfo:      info,
		Capabilities: map[string]any{
			"process_monitoring": c.cfg.EnableProcessMonitoring,
			"file_monitoring":    c.cfg.EnableFileMonitoring,
			"network_monitoring": c.cfg.EnableNetworkMonitoring,
			"response_actions":   c.cfg.EnableResponseActions,
			"real_isolation":     c.cfg.EnableRealIsolation,
		},
	}
	var result models.EnrollResponse
	if err := c.post(ctx, "/api/enroll", "", payload, &result); err != nil {
		return result, err
	}
	return result, nil
}

func (c *Client) Heartbeat(ctx context.Context, hb models.HeartbeatRequest) error {
	return c.post(ctx, "/api/heartbeat", c.cfg.APIKey, hb, nil)
}

func (c *Client) SendTelemetry(ctx context.Context, batch models.TelemetryBatch) error {
	if len(batch.Events) == 0 {
		return nil
	}
	return c.post(ctx, "/api/telemetry", c.cfg.APIKey, batch, nil)
}

func (c *Client) FetchCommands(ctx context.Context, agentID string) ([]models.Command, error) {
	path := fmt.Sprintf("/api/agents/%s/commands", url.PathEscape(agentID))
	var commands []models.Command
	if err := c.get(ctx, path, c.cfg.APIKey, &commands); err != nil {
		return nil, err
	}
	return commands, nil
}

func (c *Client) post(ctx context.Context, path, apiKey string, payload any, out any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.url(path), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	c.addAgentHeaders(req, apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decode(resp, out)
}

func (c *Client) get(ctx context.Context, path, apiKey string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.url(path), nil)
	if err != nil {
		return err
	}
	c.addAgentHeaders(req, apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return decode(resp, out)
}

func (c *Client) addAgentHeaders(req *http.Request, apiKey string) {
	req.Header.Set("User-Agent", "SentinelForge-EDR-Agent")
	req.Header.Set("X-Tenant-ID", c.cfg.TenantID)
	req.Header.Set("X-Agent-ID", c.cfg.AgentID)
	if strings.TrimSpace(apiKey) != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
		req.Header.Set("X-Agent-API-Key", apiKey)
	}
}

func (c *Client) url(path string) string {
	base := strings.TrimRight(c.cfg.ServerURL, "/")
	return base + path
}

func decode(resp *http.Response, out any) error {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("server returned %s: %s", resp.Status, strings.TrimSpace(string(data)))
	}
	if out == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, out)
}
