# SentinelForge Backend

FastAPI service for enrolling agents, receiving heartbeats, ingesting telemetry, running detections, and serving dashboard data.

## Local Run

```bash
cd server
python -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
cp ../.env.example ../.env
uvicorn app.main:app --reload --host 0.0.0.0 --port 8443
```

For local HTTP testing, set agent `server_url` to `http://SERVER-IP:8443`.

## Seed Demo Data

```bash
cd server
python -m app.seed_demo
```

## Tests

```bash
cd server
PYTHONPATH=. pytest
```
