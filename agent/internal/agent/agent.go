package agent

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/sentinelforge/edr-agent/internal/client"
	"github.com/sentinelforge/edr-agent/internal/config"
	"github.com/sentinelforge/edr-agent/internal/models"
	"github.com/sentinelforge/edr-agent/internal/monitor"
	"github.com/sentinelforge/edr-agent/internal/response"
	"github.com/sentinelforge/edr-agent/internal/system"
)

type Agent struct {
	cfg         config.Config
	configPath  string
	version     string
	logger      *slog.Logger
	client      *client.Client
	events      chan models.TelemetryEvent
	state       *response.State
	stateLocker sync.Mutex
}

func New(cfg config.Config, configPath, version string, logger *slog.Logger) (*Agent, error) {
	state, err := response.LoadState(cfg.StatePath())
	if err != nil {
		return nil, err
	}
	return &Agent{
		cfg:        cfg,
		configPath: configPath,
		version:    version,
		logger:     logger,
		client:     client.New(cfg, logger),
		events:     make(chan models.TelemetryEvent, 4096),
		state:      state,
	}, nil
}

func (a *Agent) Run(ctx context.Context) error {
	info := system.Collect(a.version)
	a.logger.Info("starting SentinelForge agent", "agent_id", a.cfg.AgentID, "tenant_id", a.cfg.TenantID, "hostname", info.Hostname)

	if a.cfg.APIKey == "" {
		if err := a.enroll(ctx, info); err != nil {
			a.logger.Warn("enrollment failed; agent will retry in background", "error", err)
		}
	}

	var wg sync.WaitGroup
	a.startMonitors(ctx, &wg, info.Hostname)
	wg.Add(4)
	go func() {
		defer wg.Done()
		a.heartbeatLoop(ctx)
	}()
	go func() {
		defer wg.Done()
		a.telemetryLoop(ctx)
	}()
	go func() {
		defer wg.Done()
		a.enrollmentRetryLoop(ctx)
	}()
	go func() {
		defer wg.Done()
		a.commandLoop(ctx, info.Hostname)
	}()

	<-ctx.Done()
	a.logger.Info("agent stopping")
	wg.Wait()
	return nil
}

func (a *Agent) enroll(ctx context.Context, info models.SystemInfo) error {
	resp, err := a.client.Enroll(ctx, info)
	if err != nil {
		return err
	}
	a.cfg.AgentID = resp.AgentID
	a.cfg.APIKey = resp.APIKey
	if err := config.Save(a.configPath, a.cfg); err != nil {
		return err
	}
	a.client = client.New(a.cfg, a.logger)
	a.logger.Info("agent enrolled", "agent_id", a.cfg.AgentID)
	return nil
}

func (a *Agent) enrollmentRetryLoop(ctx context.Context) {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if a.cfg.APIKey != "" {
				continue
			}
			if err := a.enroll(ctx, system.Collect(a.version)); err != nil {
				a.logger.Warn("enrollment retry failed", "error", err)
			}
		}
	}
}

func (a *Agent) startMonitors(ctx context.Context, wg *sync.WaitGroup, hostname string) {
	base := monitor.BaseEventFields{
		TenantID: a.cfg.TenantID,
		AgentID:  a.cfg.AgentID,
		Hostname: hostname,
	}

	if a.cfg.EnableProcessMonitoring {
		wg.Add(1)
		go func() {
			defer wg.Done()
			monitor.ProcessMonitor(base, a.events, a.logger).Run(ctx)
		}()
	}
	if a.cfg.EnableFileMonitoring {
		wg.Add(1)
		go func() {
			defer wg.Done()
			monitor.FileMonitor(base, a.cfg.WatchedPaths, a.events, a.logger).Run(ctx)
		}()
		wg.Add(1)
		go func() {
			defer wg.Done()
			monitor.StartupMonitor(base, a.events, a.logger).Run(ctx)
		}()
	}
	if a.cfg.EnableNetworkMonitoring {
		wg.Add(1)
		go func() {
			defer wg.Done()
			monitor.NetworkMonitor(base, a.events, a.logger).Run(ctx)
		}()
	}
	wg.Add(1)
	go func() {
		defer wg.Done()
		monitor.ServicesMonitor(base, a.cfg.ServicePollIntervalSeconds, a.events, a.logger).Run(ctx)
	}()
}

func (a *Agent) heartbeatLoop(ctx context.Context) {
	interval := time.Duration(a.cfg.HeartbeatIntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		a.sendHeartbeat(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (a *Agent) sendHeartbeat(ctx context.Context) {
	if a.cfg.APIKey == "" {
		return
	}
	info := system.Collect(a.version)
	hb := models.HeartbeatRequest{
		TenantID:        a.cfg.TenantID,
		AgentID:         a.cfg.AgentID,
		Hostname:        info.Hostname,
		SystemInfo:      info,
		IsolationStatus: a.state.IsolationStatus,
		Health: map[string]any{
			"queue_depth": len(a.events),
			"version":     a.version,
		},
	}
	if err := a.client.Heartbeat(ctx, hb); err != nil {
		a.logger.Warn("heartbeat failed", "error", err)
	}
}

func (a *Agent) telemetryLoop(ctx context.Context) {
	interval := time.Duration(a.cfg.TelemetryIntervalSeconds) * time.Second
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	batch := make([]models.TelemetryEvent, 0, a.cfg.MaxTelemetryBatchSize)
	flush := func() {
		if len(batch) == 0 || a.cfg.APIKey == "" {
			return
		}
		info := system.Collect(a.version)
		payload := models.TelemetryBatch{
			TenantID: a.cfg.TenantID,
			AgentID:  a.cfg.AgentID,
			Hostname: info.Hostname,
			Events:   batch,
		}
		if err := a.client.SendTelemetry(ctx, payload); err != nil {
			a.logger.Warn("telemetry send failed", "events", len(batch), "error", err)
			return
		}
		batch = batch[:0]
	}

	for {
		select {
		case <-ctx.Done():
			flush()
			return
		case event := <-a.events:
			batch = append(batch, event)
			if len(batch) >= a.cfg.MaxTelemetryBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (a *Agent) commandLoop(ctx context.Context, hostname string) {
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	executor := response.NewExecutor(a.cfg, a.state, a.logger)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if a.cfg.APIKey == "" || !a.cfg.EnableResponseActions {
				continue
			}
			commands, err := a.client.FetchCommands(ctx, a.cfg.AgentID)
			if err != nil {
				a.logger.Warn("command fetch failed", "error", err)
				continue
			}
			for _, command := range commands {
				result := executor.Execute(command)
				a.events <- models.TelemetryEvent{
					Timestamp: time.Now().UTC(),
					TenantID:  a.cfg.TenantID,
					AgentID:   a.cfg.AgentID,
					Hostname:  hostname,
					EventType: "response_action_result",
					Severity:  result.Severity,
					Source:    "response_executor",
					RawData: map[string]any{
						"command_id": command.ID,
						"action":     command.Action,
						"success":    result.Success,
						"message":    result.Message,
					},
					Normalized: result.Normalized,
				}
			}
		}
	}
}
