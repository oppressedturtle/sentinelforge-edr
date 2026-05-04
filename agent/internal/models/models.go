package models

import "time"

type SystemInfo struct {
	Hostname     string `json:"hostname"`
	Username     string `json:"username"`
	OSVersion    string `json:"os_version"`
	IPAddress    string `json:"ip_address"`
	MACAddress   string `json:"mac_address"`
	AgentVersion string `json:"agent_version"`
	Interfaces   []NIC  `json:"interfaces,omitempty"`
}

type NIC struct {
	Name       string   `json:"name"`
	MACAddress string   `json:"mac_address"`
	Addresses  []string `json:"addresses"`
}

type TelemetryEvent struct {
	Timestamp  time.Time      `json:"timestamp"`
	TenantID   string         `json:"tenant_id"`
	AgentID    string         `json:"agent_id"`
	Hostname   string         `json:"hostname"`
	EventType  string         `json:"event_type"`
	Severity   string         `json:"severity"`
	Source     string         `json:"source"`
	RawData    map[string]any `json:"raw_data"`
	Normalized map[string]any `json:"normalized"`
}

type EnrollRequest struct {
	TenantID        string         `json:"tenant_id"`
	AgentID         string         `json:"agent_id"`
	EnrollmentToken string         `json:"enrollment_token"`
	Hostname        string         `json:"hostname"`
	SystemInfo      SystemInfo     `json:"system_info"`
	Capabilities    map[string]any `json:"capabilities"`
}

type EnrollResponse struct {
	AgentID string `json:"agent_id"`
	APIKey  string `json:"api_key"`
}

type HeartbeatRequest struct {
	TenantID        string         `json:"tenant_id"`
	AgentID         string         `json:"agent_id"`
	Hostname        string         `json:"hostname"`
	SystemInfo      SystemInfo     `json:"system_info"`
	IsolationStatus string         `json:"isolation_status"`
	Health          map[string]any `json:"health"`
}

type TelemetryBatch struct {
	TenantID string           `json:"tenant_id"`
	AgentID  string           `json:"agent_id"`
	Hostname string           `json:"hostname"`
	Events   []TelemetryEvent `json:"events"`
}

type Command struct {
	ID        string         `json:"id"`
	TenantID  string         `json:"tenant_id"`
	AgentID   string         `json:"agent_id"`
	Action    string         `json:"action"`
	Arguments map[string]any `json:"arguments"`
	Status    string         `json:"status"`
	CreatedAt time.Time      `json:"created_at"`
}
