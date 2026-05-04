.PHONY: help server-dev server-seed server-test dashboard-dev dashboard-build agent-build-windows agent-test fmt docker-up docker-down

help:
	@echo "SentinelForge EDR targets:"
	@echo "  make server-dev          Run FastAPI backend on :8443"
	@echo "  make server-seed         Seed demo tenant, agent, event, and alert"
	@echo "  make server-test         Run backend detection tests"
	@echo "  make dashboard-dev       Run React dashboard on :5173"
	@echo "  make dashboard-build     Build dashboard production bundle"
	@echo "  make agent-build-windows Cross-compile Windows agent"
	@echo "  make agent-test          Run Go tests"
	@echo "  make docker-up           Start server and dashboard containers"

server-dev:
	cd server && uvicorn app.main:app --reload --host 0.0.0.0 --port 8443

server-seed:
	cd server && python -m app.seed_demo

server-test:
	cd server && PYTHONPATH=. pytest

dashboard-dev:
	cd dashboard && npm run dev

dashboard-build:
	cd dashboard && npm run build

agent-build-windows:
	mkdir -p dist
	cd agent && GOOS=windows GOARCH=amd64 go build -ldflags "-s -w -X main.version=0.1.0" -o ../dist/sentinelforge-agent.exe ./cmd/sentinelforge-agent

agent-test:
	cd agent && go test ./...

fmt:
	cd agent && gofmt -w ./cmd ./internal

docker-up:
	docker compose up --build

docker-down:
	docker compose down
