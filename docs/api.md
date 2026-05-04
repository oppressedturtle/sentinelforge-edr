# API Reference

Default local base URL:

```text
http://localhost:8443
```

For production or lab HTTPS, terminate TLS at a reverse proxy and use:

```text
https://SERVER-IP:8443
```

## Authentication

Agent endpoints after enrollment require:

```http
X-Tenant-ID: tenant-demo
X-Agent-ID: agent-id
X-Agent-API-Key: sf_generated_key
```

Dashboard endpoints require:

```http
X-Dashboard-Token: dev-dashboard-token-change-me
```

## Endpoints

### POST /api/enroll

Enrolls or re-enrolls an agent with a tenant enrollment token.

```json
{
  "tenant_id": "tenant-demo",
  "agent_id": "agent-001",
  "enrollment_token": "CHANGE_ME",
  "hostname": "WIN-01",
  "system_info": {
    "hostname": "WIN-01",
    "username": "ACME\\alice",
    "os_version": "Windows 11",
    "ip_address": "192.168.1.20",
    "mac_address": "00-11-22-33-44-55",
    "agent_version": "0.1.0"
  },
  "capabilities": {
    "process_monitoring": true,
    "file_monitoring": true,
    "network_monitoring": true,
    "response_actions": true
  }
}
```

Response:

```json
{
  "agent_id": "agent-001",
  "api_key": "sf_generated_agent_api_key"
}
```

### POST /api/heartbeat

Updates status, system info, heartbeat time, and isolation state.

### POST /api/telemetry

Ingests a batch of telemetry events and returns the number of stored events and generated alerts.

### GET /api/agents

Dashboard endpoint. Optional query filters:

- `tenant_id`
- `hostname`

### GET /api/agents/{agent_id}

Dashboard endpoint for one agent.

### POST /api/agents/{agent_id}/commands

Dashboard endpoint to queue a response command.

```json
{
  "action": "kill_process",
  "arguments": {
    "pid": 4242
  }
}
```

Supported actions:

- `kill_process`
- `quarantine_file`
- `simulate_isolate_host`
- `isolate_host` blocked unless explicitly enabled and extended

### GET /api/agents/{agent_id}/commands

Agent endpoint when called with agent API key: returns pending commands and marks them `sent`.

Dashboard endpoint when called with dashboard token: returns recent command history.

## Extra Dashboard Endpoints

- `POST /api/auth/login`
- `GET /api/tenants`
- `GET /api/events`
- `GET /api/agents/{agent_id}/events`
- `GET /api/alerts`
