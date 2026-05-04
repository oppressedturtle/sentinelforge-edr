package response

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/sentinelforge/edr-agent/internal/config"
	"github.com/sentinelforge/edr-agent/internal/models"
)

type State struct {
	IsolationStatus string    `json:"isolation_status"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Result struct {
	Success    bool           `json:"success"`
	Message    string         `json:"message"`
	Severity   string         `json:"severity"`
	Normalized map[string]any `json:"normalized"`
}

type Executor struct {
	cfg    config.Config
	state  *State
	logger *slog.Logger
}

func LoadState(path string) (*State, error) {
	state := &State{IsolationStatus: "not_isolated", UpdatedAt: time.Now().UTC()}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return state, nil
		}
		return nil, err
	}
	if err := json.Unmarshal(data, state); err != nil {
		return nil, err
	}
	if state.IsolationStatus == "" {
		state.IsolationStatus = "not_isolated"
	}
	return state, nil
}

func NewExecutor(cfg config.Config, state *State, logger *slog.Logger) *Executor {
	return &Executor{cfg: cfg, state: state, logger: logger}
}

func (e *Executor) Execute(command models.Command) Result {
	switch command.Action {
	case "kill_process":
		return e.killProcess(command.Arguments)
	case "quarantine_file":
		return e.quarantineFile(command.Arguments)
	case "simulate_isolate_host":
		return e.simulateIsolation()
	case "isolate_host":
		return e.realIsolation(command.Arguments)
	default:
		return Result{Success: false, Severity: "low", Message: "unsupported response action", Normalized: map[string]any{"action": command.Action}}
	}
}

func (e *Executor) killProcess(args map[string]any) Result {
	pid, ok := numericArg(args, "pid")
	if !ok || pid <= 0 {
		return Result{Success: false, Severity: "low", Message: "kill_process requires a positive pid", Normalized: args}
	}
	proc, err := os.FindProcess(pid)
	if err != nil {
		return Result{Success: false, Severity: "medium", Message: err.Error(), Normalized: map[string]any{"pid": pid}}
	}
	if err := proc.Kill(); err != nil {
		return Result{Success: false, Severity: "medium", Message: err.Error(), Normalized: map[string]any{"pid": pid}}
	}
	return Result{Success: true, Severity: "medium", Message: "process terminated", Normalized: map[string]any{"pid": pid}}
}

func (e *Executor) quarantineFile(args map[string]any) Result {
	path, _ := args["path"].(string)
	path = strings.TrimSpace(path)
	if path == "" {
		return Result{Success: false, Severity: "low", Message: "quarantine_file requires path", Normalized: args}
	}
	if err := os.MkdirAll(e.cfg.QuarantinePath(), 0o700); err != nil {
		return Result{Success: false, Severity: "medium", Message: err.Error(), Normalized: map[string]any{"path": path}}
	}
	dest := filepath.Join(e.cfg.QuarantinePath(), fmt.Sprintf("%d_%s", time.Now().Unix(), filepath.Base(path)))
	if err := os.Rename(path, dest); err != nil {
		return Result{Success: false, Severity: "medium", Message: err.Error(), Normalized: map[string]any{"path": path, "destination": dest}}
	}
	return Result{Success: true, Severity: "high", Message: "file moved to quarantine", Normalized: map[string]any{"path": path, "destination": dest}}
}

func (e *Executor) simulateIsolation() Result {
	e.state.IsolationStatus = "simulated_isolated"
	e.state.UpdatedAt = time.Now().UTC()
	_ = saveState(e.cfg.StatePath(), e.state)
	return Result{Success: true, Severity: "high", Message: "host isolation simulated", Normalized: map[string]any{"isolation_status": e.state.IsolationStatus}}
}

func (e *Executor) realIsolation(args map[string]any) Result {
	if !e.cfg.EnableRealIsolation {
		return Result{
			Success:  false,
			Severity: "medium",
			Message:  "real isolation is disabled; set enable_real_isolation=true only in a controlled lab",
			Normalized: map[string]any{
				"requested":                true,
				"enable_real_isolation":    false,
				"safe_default_enforcement": "blocked",
				"arguments":                args,
			},
		}
	}
	return Result{
		Success:  false,
		Severity: "medium",
		Message:  "real firewall isolation interface is intentionally left for controlled extension",
		Normalized: map[string]any{
			"enable_real_isolation": true,
			"implementation":        "not_enabled_in_sample_build",
		},
	}
}

func saveState(path string, state *State) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func numericArg(args map[string]any, key string) (int, bool) {
	value, ok := args[key]
	if !ok {
		return 0, false
	}
	switch v := value.(type) {
	case float64:
		return int(v), true
	case int:
		return v, true
	case string:
		parsed, err := strconv.Atoi(v)
		return parsed, err == nil
	default:
		return 0, false
	}
}
