package monitor

import (
	"time"

	"github.com/sentinelforge/edr-agent/internal/models"
)

type BaseEventFields struct {
	TenantID string
	AgentID  string
	Hostname string
}

func event(base BaseEventFields, eventType, severity, source string, raw, normalized map[string]any) models.TelemetryEvent {
	return models.TelemetryEvent{
		Timestamp:  time.Now().UTC(),
		TenantID:   base.TenantID,
		AgentID:    base.AgentID,
		Hostname:   base.Hostname,
		EventType:  eventType,
		Severity:   severity,
		Source:     source,
		RawData:    raw,
		Normalized: normalized,
	}
}

func trySend(out chan<- models.TelemetryEvent, ev models.TelemetryEvent) {
	select {
	case out <- ev:
	default:
	}
}
