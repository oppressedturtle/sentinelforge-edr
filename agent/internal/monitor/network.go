package monitor

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/sentinelforge/edr-agent/internal/models"
	gonet "github.com/shirou/gopsutil/v4/net"
)

type networkMon struct {
	base   BaseEventFields
	out    chan<- models.TelemetryEvent
	logger *slog.Logger
	seen   map[string]netInfo
}

type netInfo struct {
	Family string `json:"family"`
	Type   string `json:"type"`
	Laddr  string `json:"local_address"`
	Raddr  string `json:"remote_address"`
	Status string `json:"status"`
	PID    int32  `json:"pid"`
}

func NetworkMonitor(base BaseEventFields, out chan<- models.TelemetryEvent, logger *slog.Logger) *networkMon {
	return &networkMon{base: base, out: out, logger: logger, seen: map[string]netInfo{}}
}

func (m *networkMon) Run(ctx context.Context) {
	m.logger.Info("network monitor started")
	m.seen = snapshotConnections()
	m.sendSnapshot()
	m.emitListeningPorts()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	snapshotTicker := time.NewTicker(60 * time.Second)
	defer snapshotTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			m.scan()
		case <-snapshotTicker.C:
			m.sendSnapshot()
		}
	}
}

func (m *networkMon) scan() {
	current := snapshotConnections()
	for key, info := range current {
		if _, ok := m.seen[key]; ok {
			continue
		}
		eventType := "network_connection"
		if info.Status == "LISTEN" {
			eventType = "listening_port"
		}
		raw := map[string]any{
			"pid":            info.PID,
			"family":         info.Family,
			"type":           info.Type,
			"local_address":  info.Laddr,
			"remote_address": info.Raddr,
			"status":         info.Status,
		}
		trySend(m.out, event(m.base, eventType, "info", "network_monitor", raw, raw))
	}
	for key, info := range m.seen {
		if _, ok := current[key]; !ok && info.Status == "LISTEN" {
			raw := map[string]any{
				"pid":           info.PID,
				"local_address": info.Laddr,
				"status":        "CLOSED",
			}
			trySend(m.out, event(m.base, "listening_port_closed", "info", "network_monitor", raw, raw))
		}
	}
	m.seen = current
}

func (m *networkMon) emitListeningPorts() {
	for _, info := range m.seen {
		if info.Status != "LISTEN" {
			continue
		}
		raw := map[string]any{
			"pid":            info.PID,
			"family":         info.Family,
			"type":           info.Type,
			"local_address":  info.Laddr,
			"remote_address": info.Raddr,
			"status":         info.Status,
		}
		trySend(m.out, event(m.base, "listening_port", "info", "network_monitor", raw, raw))
	}
}

func (m *networkMon) sendSnapshot() {
	connections := make([]netInfo, 0, min(len(m.seen), 500))
	listening := make([]netInfo, 0)
	count := 0
	for _, info := range m.seen {
		if info.Status == "LISTEN" {
			listening = append(listening, info)
		}
		if count < 500 {
			connections = append(connections, info)
			count++
		}
	}
	trySend(m.out, event(
		m.base,
		"network_snapshot",
		"info",
		"network_monitor",
		map[string]any{"connection_count": len(m.seen), "connections": connections, "listening_ports": listening},
		map[string]any{"connection_count": len(m.seen), "listening_port_count": len(listening)},
	))
}

func snapshotConnections() map[string]netInfo {
	conns, err := gonet.Connections("all")
	if err != nil {
		return map[string]netInfo{}
	}
	result := make(map[string]netInfo, len(conns))
	for _, c := range conns {
		info := netInfo{
			Family: fmt.Sprintf("%d", c.Family),
			Type:   fmt.Sprintf("%d", c.Type),
			Laddr:  addrString(c.Laddr),
			Raddr:  addrString(c.Raddr),
			Status: c.Status,
			PID:    c.Pid,
		}
		key := fmt.Sprintf("%s|%s|%s|%s|%d", info.Laddr, info.Raddr, info.Status, info.Type, info.PID)
		result[key] = info
	}
	return result
}

func addrString(a gonet.Addr) string {
	if a.IP == "" {
		return ""
	}
	return fmt.Sprintf("%s:%d", a.IP, a.Port)
}
