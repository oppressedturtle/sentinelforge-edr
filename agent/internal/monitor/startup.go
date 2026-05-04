package monitor

import (
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/sentinelforge/edr-agent/internal/models"
)

func StartupMonitor(base BaseEventFields, out chan<- models.TelemetryEvent, logger *slog.Logger) *fileMon {
	paths := startupFolders()
	return &fileMon{base: base, paths: paths, out: wrapStartup(out, base), logger: logger, watched: map[string]struct{}{}, rescanTicker: 60 * time.Second}
}

func wrapStartup(out chan<- models.TelemetryEvent, base BaseEventFields) chan<- models.TelemetryEvent {
	ch := make(chan models.TelemetryEvent, 256)
	go func() {
		for ev := range ch {
			ev.Source = "startup_monitor"
			if ev.EventType == "file_create" || ev.EventType == "file_modify" || ev.EventType == "file_rename" {
				ev.EventType = "startup_folder_change"
				ev.Severity = "medium"
			}
			trySend(out, ev)
		}
	}()
	return ch
}

func startupFolders() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	var paths []string
	if programData := os.Getenv("ProgramData"); programData != "" {
		paths = append(paths, filepath.Join(programData, `Microsoft\Windows\Start Menu\Programs\Startup`))
	}
	if appData := os.Getenv("APPDATA"); appData != "" {
		paths = append(paths, filepath.Join(appData, `Microsoft\Windows\Start Menu\Programs\Startup`))
	}
	return paths
}
