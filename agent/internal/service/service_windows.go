//go:build windows

package service

import (
	"context"
	"log/slog"
	"time"

	"github.com/sentinelforge/edr-agent/internal/agent"
	"github.com/sentinelforge/edr-agent/internal/config"
	"github.com/sentinelforge/edr-agent/internal/logging"
	"golang.org/x/sys/windows/svc"
)

type windowsService struct {
	configPath string
	version    string
	cancel     context.CancelFunc
	logger     *slog.Logger
}

func IsWindowsService() bool {
	isService, err := svc.IsWindowsService()
	return err == nil && isService
}

func Run(name, configPath, version string) error {
	return svc.Run(name, &windowsService{configPath: configPath, version: version})
}

func (m *windowsService) Execute(args []string, requests <-chan svc.ChangeRequest, status chan<- svc.Status) (bool, uint32) {
	status <- svc.Status{State: svc.StartPending}
	cfg, err := config.LoadOrCreate(m.configPath)
	if err != nil {
		return true, 1
	}
	logger, closeLog, err := logging.New(cfg.LogPath(), cfg.LogLevel)
	if err != nil {
		return true, 1
	}
	defer closeLog()
	m.logger = logger

	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel

	runner, err := agent.New(cfg, m.configPath, m.version, logger)
	if err != nil {
		logger.Error("agent initialization failed", "error", err)
		return true, 1
	}
	go func() {
		if err := runner.Run(ctx); err != nil {
			logger.Error("agent stopped with error", "error", err)
		}
	}()

	status <- svc.Status{State: svc.Running, Accepts: svc.AcceptStop | svc.AcceptShutdown}
	for req := range requests {
		switch req.Cmd {
		case svc.Interrogate:
			status <- req.CurrentStatus
		case svc.Stop, svc.Shutdown:
			status <- svc.Status{State: svc.StopPending}
			cancel()
			time.Sleep(2 * time.Second)
			status <- svc.Status{State: svc.Stopped}
			return false, 0
		default:
			logger.Warn("unsupported service control request", "command", req.Cmd)
		}
	}
	return false, 0
}
