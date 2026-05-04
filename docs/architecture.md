# Architecture

SentinelForge EDR is a Windows-only endpoint monitoring lab project with three main components:

- Go Windows Service agent
- FastAPI ingestion and dashboard API
- React + Tailwind operator dashboard

```mermaid
flowchart LR
  subgraph Windows Endpoint
    Agent[SentinelForge Agent]
    Process[Process Monitor]
    File[File Watcher]
    Net[Network Monitor]
    Svc[Service Monitor]
    Resp[Response Executor]
    Process --> Agent
    File --> Agent
    Net --> Agent
    Svc --> Agent
    Resp --> Agent
  end

  subgraph Backend
    API[FastAPI API]
    DB[(SQLite)]
    Rules[Detection Engine]
    API --> DB
    API --> Rules
    Rules --> DB
  end

  subgraph Operator
    UI[React Dashboard]
  end

  Agent -- enrollment token --> API
  Agent -- API key heartbeat/telemetry --> API
  Agent -- poll commands --> API
  UI -- dashboard token --> API
```

## Agent Flow

1. Load `C:\ProgramData\SentinelForge\agent.json`.
2. Generate `agent_id` if it is missing or set to `auto-generated`.
3. Enroll with `/api/enroll` using `tenant_id` and `enrollment_token`.
4. Persist the returned per-agent API key.
5. Start enabled monitors.
6. Send heartbeats and telemetry batches on configured intervals.
7. Poll for response commands and report command results as telemetry.

## Backend Flow

1. Validate enrollment tokens.
2. Issue per-agent API keys.
3. Validate heartbeats, telemetry, and command polling with agent API keys.
4. Store normalized events in SQLite.
5. Run every event through the built-in detection rules.
6. Store generated alerts.
7. Serve dashboard views behind simple local operator auth.

## Safety Boundaries

The project intentionally avoids stealth, evasion, credential access, unauthorized persistence, or offensive tooling. The service install is transparent, uninstallable, and logged. Host isolation is simulated by default.
