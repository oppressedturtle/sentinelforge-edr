//go:build !windows

package monitor

import (
	"context"
	"log/slog"

	"github.com/sentinelforge/edr-agent/internal/models"
)

type servicesMon struct {
	logger *slog.Logger
}

func ServicesMonitor(_ BaseEventFields, _ int, _ chan<- models.TelemetryEvent, logger *slog.Logger) *servicesMon {
	return &servicesMon{logger: logger}
}

func (m *servicesMon) Run(ctx context.Context) {
	m.logger.Info("windows services monitor disabled on non-Windows OS")
	<-ctx.Done()
}
