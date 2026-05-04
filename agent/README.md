# SentinelForge Windows Agent

The SentinelForge EDR Agent is a defensive Windows endpoint monitor written in Go. It runs as a Windows Service, enrolls with the SentinelForge backend, sends authenticated telemetry, and can execute limited response commands.

## Build

```powershell
cd agent
$env:GOOS="windows"
$env:GOARCH="amd64"
go build -ldflags "-s -w -X main.version=0.1.0" -o ..\dist\sentinelforge-agent.exe .\cmd\sentinelforge-agent
```

## Configuration

The default service configuration path is:

```text
C:\ProgramData\SentinelForge\agent.json
```

Use `agent/config/agent.example.json` as the starting point. The installer can set `server_url`, `tenant_id`, and `enrollment_token` automatically.

## Safety Boundaries

The agent intentionally avoids stealth persistence, credential access, evasion, and offensive behavior. Host isolation is simulated by default and reports `simulated_isolated` in heartbeat telemetry. Real firewall isolation is disabled unless `enable_real_isolation` is explicitly set, and this sample keeps the real isolation implementation as a documented extension point.
