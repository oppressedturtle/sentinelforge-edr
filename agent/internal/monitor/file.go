package monitor

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/sentinelforge/edr-agent/internal/models"
)

type fileMon struct {
	base         BaseEventFields
	paths        []string
	out          chan<- models.TelemetryEvent
	logger       *slog.Logger
	watched      map[string]struct{}
	rescanTicker time.Duration
}

func FileMonitor(base BaseEventFields, paths []string, out chan<- models.TelemetryEvent, logger *slog.Logger) *fileMon {
	return &fileMon{base: base, paths: paths, out: out, logger: logger, watched: map[string]struct{}{}, rescanTicker: 60 * time.Second}
}

func (m *fileMon) Run(ctx context.Context) {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		m.logger.Error("file monitor watcher failed", "error", err)
		return
	}
	defer watcher.Close()

	for _, root := range m.paths {
		if err := m.addRecursive(watcher, root); err != nil {
			m.logger.Warn("watch path unavailable", "path", root, "error", err)
		}
	}
	m.logger.Info("file monitor started", "directories", len(m.watched))

	ticker := time.NewTicker(m.rescanTicker)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-watcher.Events:
			if !ok {
				return
			}
			m.handleEvent(watcher, ev)
		case err, ok := <-watcher.Errors:
			if ok {
				m.logger.Warn("file monitor error", "error", err)
			}
		case <-ticker.C:
			for _, root := range m.paths {
				_ = m.addRecursive(watcher, root)
			}
		}
	}
}

func (m *fileMon) handleEvent(watcher *fsnotify.Watcher, ev fsnotify.Event) {
	if ev.Name == "" || shouldIgnorePath(ev.Name) {
		return
	}
	if ev.Has(fsnotify.Create) {
		if stat, err := os.Stat(ev.Name); err == nil && stat.IsDir() {
			_ = m.addRecursive(watcher, ev.Name)
		}
	}
	eventType := fileEventType(ev)
	if eventType == "" {
		return
	}
	raw := map[string]any{
		"path":      ev.Name,
		"operation": ev.Op.String(),
	}
	trySend(m.out, event(m.base, eventType, "info", "file_monitor", raw, raw))
}

func (m *fileMon) addRecursive(watcher *fsnotify.Watcher, root string) error {
	cleanRoot := filepath.Clean(root)
	return filepath.WalkDir(cleanRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() || shouldIgnorePath(path) {
			return nil
		}
		if _, ok := m.watched[path]; ok {
			return nil
		}
		if err := watcher.Add(path); err != nil {
			return nil
		}
		m.watched[path] = struct{}{}
		return nil
	})
}

func fileEventType(ev fsnotify.Event) string {
	switch {
	case ev.Has(fsnotify.Create):
		return "file_create"
	case ev.Has(fsnotify.Write):
		return "file_modify"
	case ev.Has(fsnotify.Remove):
		return "file_delete"
	case ev.Has(fsnotify.Rename):
		return "file_rename"
	default:
		return ""
	}
}

func shouldIgnorePath(path string) bool {
	lower := strings.ToLower(path)
	return strings.Contains(lower, `\programdata\sentinelforge\logs`) ||
		strings.Contains(lower, `\programdata\sentinelforge\quarantine`) ||
		strings.Contains(lower, `/logs/`) ||
		strings.Contains(lower, `/quarantine/`)
}
