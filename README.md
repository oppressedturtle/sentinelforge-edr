# SentinelForge EDR Agent

SentinelForge is a Windows-only EDR-lite endpoint monitoring project for defensive cybersecurity labs and portfolio demonstrations. It includes a Go Windows Service agent, a FastAPI backend, SQLite storage, a detection engine, response command handling, and a React + Tailwind dashboard.

It is intentionally defensive: no stealth persistence, credential theft, evasion, exploit delivery, or offensive behavior.

## Architecture

```mermaid
flowchart LR
  Endpoint[Windows Endpoint Agent] -->|Enroll token| API[FastAPI Backend]
  Endpoint -->|API-key heartbeats| API
  Endpoint -->|Telemetry batches| API
  API --> DB[(SQLite)]
  API --> Rules[Detection Engine]
  Rules --> Alerts[Alerts]
  Dashboard[React Dashboard] -->|Dashboard token| API
  Dashboard -->|Response commands| API
  Endpoint -->|Poll commands| API
```

## Features

- Windows Service agent written in Go
- Single Windows `.exe` build target
- Configurable tenant/server URL and watched paths
- Process start and termination monitoring
- File create, modify, delete, and rename monitoring
- Network connection and listening port monitoring
- Startup folder monitoring
- Windows service change monitoring
- Basic host inventory: hostname, username, OS, IP, MAC, agent version
- Enrollment token validation and per-agent API keys
- Heartbeats and telemetry batch ingestion
- Multi-tenant SQLite schema
- Built-in detection rules with MITRE ATT&CK mappings
- Defensive response actions: kill process, quarantine file, simulated isolation
- React dashboard with tenants, agents, details, events, alerts, and commands
- Docker Compose, Makefile, seed data, and unit tests

## Screenshots

Add screenshots after running the project locally:

- `docs/screenshots/agents.png`
- `docs/screenshots/alerts.png`
- `docs/screenshots/agent-details.png`

## Project Structure

```text
sentinelforge-edr/
  agent/
    cmd/
    internal/
    config/
    README.md
  server/
    app/
    database/
    routes/
    detection/
    README.md
  dashboard/
    src/
    README.md
  scripts/
    install-agent.ps1
    uninstall-agent.ps1
    agent.example.json
  docs/
    architecture.md
    api.md
    detections.md
    deployment.md
  .env.example
  docker-compose.yml
  Makefile
  README.md
```

## Quick Start

```bash
cd sentinelforge-edr
cp .env.example .env
docker compose up --build
```

Open:

- Backend health: `http://localhost:8443/health`
- Dashboard: `http://localhost:5173`

Development login defaults are in `.env.example`.

## Server Setup

```bash
cd server
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --reload --host 0.0.0.0 --port 8443
```

Seed demo data:

```bash
python -m app.seed_demo
```

Run detection tests:

```bash
PYTHONPATH=. pytest
```

## Dashboard Setup

```bash
cd dashboard
npm install
npm run dev
```

Set a different backend URL:

```bash
VITE_API_URL=http://localhost:8443 npm run dev
```

## Build the Windows Agent

From Linux/macOS with Go installed:

```bash
make agent-build-windows
```

Manual command:

```bash
cd agent
GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -X main.version=0.1.0" -o ../dist/sentinelforge-agent.exe ./cmd/sentinelforge-agent
```

## Install the Agent on Windows

Copy these files to the Windows PC:

- `dist\sentinelforge-agent.exe`
- `scripts\install-agent.ps1`
- `scripts\uninstall-agent.ps1`
- `scripts\agent.example.json`

Run PowerShell as Administrator:

```powershell
.\install-agent.ps1 `
  -ServerUrl "https://192.168.1.50:8443" `
  -TenantId "company-a" `
  -EnrollmentToken "abc123" `
  -BinaryPath ".\sentinelforge-agent.exe"
```

Default config path:

```text
C:\ProgramData\SentinelForge\agent.json
```

Default log path:

```text
C:\ProgramData\SentinelForge\logs\agent.log
```

Uninstall:

```powershell
.\uninstall-agent.ps1
```

Use `-PurgeData` only when you also want to delete local config, logs, and quarantine contents.

## Example Telemetry Event

```json
{
  "timestamp": "2026-05-04T12:00:00Z",
  "tenant_id": "tenant-demo",
  "agent_id": "demo-agent-001",
  "hostname": "WIN-DEMO-01",
  "event_type": "process_start",
  "severity": "info",
  "source": "process_monitor",
  "raw_data": {
    "pid": 4242,
    "name": "powershell.exe",
    "cmdline": "powershell.exe -EncodedCommand SQBFAFgA",
    "parent_name": "cmd.exe"
  },
  "normalized": {
    "pid": 4242,
    "name": "powershell.exe",
    "cmdline": "powershell.exe -EncodedCommand SQBFAFgA",
    "parent_name": "cmd.exe"
  }
}
```

## Example Alert

```json
{
  "rule_id": "SF-PS-001",
  "rule_name": "PowerShell Encoded Command",
  "severity": "high",
  "mitre_attack": "T1059.001",
  "explanation": "PowerShell was launched with encoded command arguments, a common obfuscation pattern."
}
```

## Detection Rules

| Rule ID | Name | Severity | MITRE |
|---|---|---:|---|
| SF-PS-001 | PowerShell Encoded Command | high | T1059.001 |
| SF-PS-002 | PowerShell Remote Download | high | T1105 |
| SF-CMD-001 | cmd.exe Spawned PowerShell | medium | T1059 |
| SF-RUNDLL32-001 | Suspicious rundll32 Usage | high | T1218.011 |
| SF-REGSVR32-001 | Suspicious regsvr32 Usage | high | T1218.010 |
| SF-CERTUTIL-001 | certutil File Download | high | T1105 |
| SF-MSHTA-001 | mshta Execution | high | T1218.005 |
| SF-TEMP-001 | Execution From Temp Directory | medium | T1204.002 |
| SF-STARTUP-001 | Startup Folder Persistence Change | medium | T1547.001 |
| SF-NET-001 | Unusual Listening Port | medium | T1571 |
| SF-SVC-001 | Suspicious Windows Service Creation | high | T1543.003 |

More detail: [docs/detections.md](docs/detections.md)

## Test Telemetry

1. Start the server.
2. Enroll a test agent:

```bash
curl -s http://localhost:8443/api/enroll \
  -H 'Content-Type: application/json' \
  -d '{"tenant_id":"tenant-demo","agent_id":"curl-agent","enrollment_token":"CHANGE_ME","hostname":"WIN-CURL","system_info":{"agent_version":"curl"},"capabilities":{"process_monitoring":true}}'
```

3. Copy the returned `api_key` and send a detection test:

```bash
curl -s http://localhost:8443/api/telemetry \
  -H 'Content-Type: application/json' \
  -H 'X-Tenant-ID: tenant-demo' \
  -H 'X-Agent-ID: curl-agent' \
  -H 'X-Agent-API-Key: REPLACE_WITH_API_KEY' \
  -d '{"tenant_id":"tenant-demo","agent_id":"curl-agent","hostname":"WIN-CURL","events":[{"timestamp":"2026-05-04T12:00:00Z","tenant_id":"tenant-demo","agent_id":"curl-agent","hostname":"WIN-CURL","event_type":"process_start","severity":"info","source":"manual-test","raw_data":{"name":"powershell.exe","cmdline":"powershell.exe -EncodedCommand SQBFAFgA"},"normalized":{"name":"powershell.exe","cmdline":"powershell.exe -EncodedCommand SQBFAFgA"}}]}'
```

## Safe Detection Triggers

Run only in a lab VM:

```powershell
powershell.exe -EncodedCommand SQBFAFgA
powershell.exe -Command "Invoke-WebRequest https://example.com -UseBasicParsing | Out-Null"
cmd.exe /c powershell.exe -NoProfile -Command "Write-Host SentinelForgeTest"
```

## Limitations

- This is EDR-lite, not a replacement for a commercial EDR.
- File monitoring uses recursive watchers and periodic rescans; extremely large directory trees should be scoped carefully.
- SQLite is for local development and demos.
- The dashboard uses simple local token auth, suitable for labs but not enterprise identity.
- Real firewall isolation is disabled by default and left as a controlled extension point.
- The Go agent is designed for Windows service deployment; non-Windows runs are for basic development checks only.

## Security Disclaimer

SentinelForge is a defensive monitoring project. Use it only on systems you own or are authorized to monitor. Do not modify it to add stealth, credential theft, evasion, unauthorized persistence, or offensive capabilities.

## Roadmap

- PostgreSQL deployment profile
- Signed Windows releases
- MSI installer
- ETW-backed process telemetry
- Windows Event Log ingestion
- Rule enable/disable controls
- Alert assignment and notes
- mTLS between agents and server
- Dashboard screenshots and demo video
