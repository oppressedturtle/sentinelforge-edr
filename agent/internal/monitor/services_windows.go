//go:build windows

package monitor

import (
	"context"
	"log/slog"
	"time"

	"github.com/sentinelforge/edr-agent/internal/models"
	"golang.org/x/sys/windows/svc"
	"golang.org/x/sys/windows/svc/mgr"
)

type servicesMon struct {
	base     BaseEventFields
	interval int
	out      chan<- models.TelemetryEvent
	logger   *slog.Logger
	seen     map[string]serviceInfo
}

type serviceInfo struct {
	Name        string `json:"name"`
	DisplayName string `json:"display_name"`
	State       string `json:"state"`
	StartType   string `json:"start_type"`
	BinaryPath  string `json:"binary_path"`
}

func ServicesMonitor(base BaseEventFields, intervalSeconds int, out chan<- models.TelemetryEvent, logger *slog.Logger) *servicesMon {
	if intervalSeconds < 10 {
		intervalSeconds = 20
	}
	return &servicesMon{base: base, interval: intervalSeconds, out: out, logger: logger, seen: map[string]serviceInfo{}}
}

func (m *servicesMon) Run(ctx context.Context) {
	m.logger.Info("services monitor started")
	m.seen = snapshotServices()
	ticker := time.NewTicker(time.Duration(m.interval) * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.scan()
		}
	}
}

func (m *servicesMon) scan() {
	current := snapshotServices()
	for name, info := range current {
		old, ok := m.seen[name]
		if !ok {
			raw := serviceMap(info)
			trySend(m.out, event(m.base, "service_created", "medium", "service_monitor", raw, raw))
			continue
		}
		if old.State != info.State || old.BinaryPath != info.BinaryPath || old.StartType != info.StartType {
			raw := serviceMap(info)
			raw["previous_state"] = old.State
			raw["previous_binary_path"] = old.BinaryPath
			trySend(m.out, event(m.base, "service_changed", "info", "service_monitor", raw, raw))
		}
	}
	for name, old := range m.seen {
		if _, ok := current[name]; !ok {
			raw := serviceMap(old)
			trySend(m.out, event(m.base, "service_deleted", "medium", "service_monitor", raw, raw))
		}
	}
	m.seen = current
}

func snapshotServices() map[string]serviceInfo {
	manager, err := mgr.Connect()
	if err != nil {
		return map[string]serviceInfo{}
	}
	defer manager.Disconnect()

	names, err := manager.ListServices()
	if err != nil {
		return map[string]serviceInfo{}
	}
	result := make(map[string]serviceInfo, len(names))
	for _, name := range names {
		serviceHandle, err := manager.OpenService(name)
		if err != nil {
			continue
		}
		status, _ := serviceHandle.Query()
		cfg, _ := serviceHandle.Config()
		serviceHandle.Close()
		result[name] = serviceInfo{
			Name:        name,
			DisplayName: cfg.DisplayName,
			State:       serviceState(status.State),
			StartType:   startType(cfg.StartType),
			BinaryPath:  cfg.BinaryPathName,
		}
	}
	return result
}

func serviceMap(s serviceInfo) map[string]any {
	return map[string]any{
		"name":         s.Name,
		"display_name": s.DisplayName,
		"state":        s.State,
		"start_type":   s.StartType,
		"binary_path":  s.BinaryPath,
	}
}

func serviceState(state svc.State) string {
	switch state {
	case svc.Stopped:
		return "stopped"
	case svc.StartPending:
		return "start_pending"
	case svc.StopPending:
		return "stop_pending"
	case svc.Running:
		return "running"
	case svc.ContinuePending:
		return "continue_pending"
	case svc.PausePending:
		return "pause_pending"
	case svc.Paused:
		return "paused"
	default:
		return "unknown"
	}
}

func startType(start uint32) string {
	switch start {
	case mgr.StartAutomatic:
		return "automatic"
	case mgr.StartManual:
		return "manual"
	case mgr.StartDisabled:
		return "disabled"
	default:
		return "other"
	}
}
