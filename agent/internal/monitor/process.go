package monitor

import (
	"context"
	"log/slog"
	"time"

	"github.com/sentinelforge/edr-agent/internal/models"
	"github.com/shirou/gopsutil/v4/process"
)

type processMon struct {
	base   BaseEventFields
	out    chan<- models.TelemetryEvent
	logger *slog.Logger
	seen   map[int32]processInfo
}

type processInfo struct {
	PID        int32  `json:"pid"`
	PPID       int32  `json:"ppid"`
	Name       string `json:"name"`
	ParentName string `json:"parent_name"`
	Exe        string `json:"exe"`
	Cmdline    string `json:"cmdline"`
	Username   string `json:"username"`
	CreateTime int64  `json:"create_time"`
}

func ProcessMonitor(base BaseEventFields, out chan<- models.TelemetryEvent, logger *slog.Logger) *processMon {
	return &processMon{base: base, out: out, logger: logger, seen: map[int32]processInfo{}}
}

func (m *processMon) Run(ctx context.Context) {
	m.logger.Info("process monitor started")
	m.seen = snapshotProcesses()
	m.sendSnapshot()
	ticker := time.NewTicker(3 * time.Second)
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

func (m *processMon) scan() {
	current := snapshotProcesses()
	for pid, info := range current {
		if _, ok := m.seen[pid]; !ok {
			raw := map[string]any{
				"pid":         info.PID,
				"ppid":        info.PPID,
				"name":        info.Name,
				"parent_name": info.ParentName,
				"exe":         info.Exe,
				"cmdline":     info.Cmdline,
				"username":    info.Username,
				"create_time": info.CreateTime,
			}
			trySend(m.out, event(m.base, "process_start", "info", "process_monitor", raw, raw))
		}
	}
	for pid, info := range m.seen {
		if _, ok := current[pid]; !ok {
			raw := map[string]any{
				"pid":         info.PID,
				"ppid":        info.PPID,
				"name":        info.Name,
				"parent_name": info.ParentName,
				"exe":         info.Exe,
				"cmdline":     info.Cmdline,
			}
			trySend(m.out, event(m.base, "process_termination", "info", "process_monitor", raw, raw))
		}
	}
	m.seen = current
}

func (m *processMon) sendSnapshot() {
	processes := processList(m.seen, 500)
	trySend(m.out, event(
		m.base,
		"process_snapshot",
		"info",
		"process_monitor",
		map[string]any{"process_count": len(m.seen), "processes": processes},
		map[string]any{"process_count": len(m.seen)},
	))
}

func snapshotProcesses() map[int32]processInfo {
	procs, err := process.Processes()
	if err != nil {
		return map[int32]processInfo{}
	}
	result := make(map[int32]processInfo, len(procs))
	for _, p := range procs {
		info := processInfo{PID: p.Pid}
		info.Name, _ = p.Name()
		info.PPID, _ = p.Ppid()
		info.Exe, _ = p.Exe()
		info.Cmdline, _ = p.Cmdline()
		info.Username, _ = p.Username()
		info.CreateTime, _ = p.CreateTime()
		result[p.Pid] = info
	}
	for pid, info := range result {
		if parent, ok := result[info.PPID]; ok {
			info.ParentName = parent.Name
			result[pid] = info
		}
	}
	return result
}

func processList(processes map[int32]processInfo, limit int) []processInfo {
	result := make([]processInfo, 0, min(len(processes), limit))
	count := 0
	for _, info := range processes {
		if count >= limit {
			break
		}
		result = append(result, info)
		count++
	}
	return result
}
