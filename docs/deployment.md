# Deployment Guide

## Local Development

1. Copy environment variables:

```bash
cp .env.example .env
```

2. Run the backend:

```bash
cd server
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
uvicorn app.main:app --reload --host 0.0.0.0 --port 8443
```

3. Seed demo data:

```bash
cd server
python -m app.seed_demo
```

4. Run the dashboard:

```bash
cd dashboard
npm install
npm run dev
```

## Docker Compose

```bash
cp .env.example .env
docker compose up --build
```

Services:

- Backend: `http://localhost:8443`
- Dashboard: `http://localhost:5173`

## HTTPS-Ready Deployment

The FastAPI app is HTTPS-ready behind a reverse proxy such as Nginx, Caddy, Traefik, or a cloud load balancer.

Recommended production settings:

- Use a real TLS certificate.
- Replace every `.env` secret.
- Use long, tenant-specific enrollment tokens.
- Keep dashboard access on a private network or behind SSO/VPN.
- Move from SQLite to PostgreSQL for multi-user or long-running deployments.
- Restrict firewall ingress to the API and dashboard ports.

## Windows Agent Install

Build or copy `sentinelforge-agent.exe` and run PowerShell as Administrator:

```powershell
.\install-agent.ps1 `
  -ServerUrl "https://192.168.1.50:8443" `
  -TenantId "company-a" `
  -EnrollmentToken "abc123" `
  -BinaryPath ".\sentinelforge-agent.exe"
```

The installer:

- Creates `C:\ProgramData\SentinelForge`
- Copies the binary
- Creates or updates `agent.json`
- Generates `agent_id`
- Installs `SentinelForgeAgent`
- Configures crash recovery
- Starts the service

## Least Privilege

The installer defaults to `LocalService`. That is safer, but some telemetry and response actions may be limited by Windows permissions. For a controlled lab that needs deeper visibility, use:

```powershell
.\install-agent.ps1 -ServiceAccount LocalSystem -Force
```

Prefer `LocalService` unless your lab scenario requires otherwise.
