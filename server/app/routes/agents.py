from __future__ import annotations

import uuid
import hmac
from datetime import datetime, timedelta, timezone

from fastapi import APIRouter, Depends, HTTPException, Query, Request, status
from sqlalchemy import desc, select
from sqlalchemy.orm import Session

from ..database import get_db
from ..models import Agent, Alert, Command, Event, Tenant, utcnow
from ..schemas import AgentOut, AlertOut, CommandCreate, CommandOut, EventOut, TenantOut
from ..config import Settings, get_settings
from ..security import bearer_or_header, require_dashboard_auth, verify_api_key

router = APIRouter(prefix="/api", tags=["dashboard and commands"])


@router.get("/tenants", response_model=list[TenantOut], dependencies=[Depends(require_dashboard_auth)])
def tenants(db: Session = Depends(get_db)) -> list[Tenant]:
    return list(db.scalars(select(Tenant).order_by(Tenant.id)).all())


@router.get("/agents", response_model=list[AgentOut], dependencies=[Depends(require_dashboard_auth)])
def agents(
    tenant_id: str | None = Query(default=None),
    hostname: str | None = Query(default=None),
    db: Session = Depends(get_db),
) -> list[Agent]:
    mark_stale_agents(db)
    stmt = select(Agent).order_by(desc(Agent.last_heartbeat), Agent.hostname)
    if tenant_id:
        stmt = stmt.where(Agent.tenant_id == tenant_id)
    if hostname:
        stmt = stmt.where(Agent.hostname.contains(hostname))
    return list(db.scalars(stmt).all())


@router.get("/agents/{agent_id}", response_model=AgentOut, dependencies=[Depends(require_dashboard_auth)])
def agent_detail(agent_id: str, db: Session = Depends(get_db)) -> Agent:
    agent = db.get(Agent, agent_id)
    if not agent:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="agent not found")
    return agent


@router.get("/events", response_model=list[EventOut], dependencies=[Depends(require_dashboard_auth)])
def events(
    tenant_id: str | None = None,
    hostname: str | None = None,
    severity: str | None = None,
    event_type: str | None = None,
    limit: int = Query(default=200, ge=1, le=1000),
    db: Session = Depends(get_db),
) -> list[Event]:
    stmt = select(Event).order_by(desc(Event.timestamp)).limit(limit)
    if tenant_id:
        stmt = stmt.where(Event.tenant_id == tenant_id)
    if hostname:
        stmt = stmt.where(Event.hostname.contains(hostname))
    if severity:
        stmt = stmt.where(Event.severity == severity)
    if event_type:
        stmt = stmt.where(Event.event_type == event_type)
    return list(db.scalars(stmt).all())


@router.get("/agents/{agent_id}/events", response_model=list[EventOut], dependencies=[Depends(require_dashboard_auth)])
def agent_events(agent_id: str, limit: int = Query(default=200, ge=1, le=1000), db: Session = Depends(get_db)) -> list[Event]:
    return list(db.scalars(select(Event).where(Event.agent_id == agent_id).order_by(desc(Event.timestamp)).limit(limit)).all())


@router.get("/alerts", response_model=list[AlertOut], dependencies=[Depends(require_dashboard_auth)])
def alerts(
    tenant_id: str | None = None,
    severity: str | None = None,
    limit: int = Query(default=200, ge=1, le=1000),
    db: Session = Depends(get_db),
) -> list[Alert]:
    stmt = select(Alert).order_by(desc(Alert.timestamp)).limit(limit)
    if tenant_id:
        stmt = stmt.where(Alert.tenant_id == tenant_id)
    if severity:
        stmt = stmt.where(Alert.severity == severity)
    return list(db.scalars(stmt).all())


@router.post("/agents/{agent_id}/commands", response_model=CommandOut, dependencies=[Depends(require_dashboard_auth)])
def create_command(agent_id: str, payload: CommandCreate, db: Session = Depends(get_db)) -> Command:
    agent = db.get(Agent, agent_id)
    if not agent:
        raise HTTPException(status_code=status.HTTP_404_NOT_FOUND, detail="agent not found")
    command = Command(
        id=str(uuid.uuid4()),
        tenant_id=agent.tenant_id,
        agent_id=agent.id,
        action=payload.action,
        arguments=payload.arguments,
        status="pending",
    )
    db.add(command)
    db.commit()
    db.refresh(command)
    return command


@router.get("/agents/{agent_id}/commands", response_model=list[CommandOut])
def get_commands(
    agent_id: str,
    request: Request,
    db: Session = Depends(get_db),
    settings: Settings = Depends(get_settings),
) -> list[Command]:
    agent = authenticate_agent_request(request, db)
    if agent is not None:
        if agent.id != agent_id:
            raise HTTPException(status_code=status.HTTP_403_FORBIDDEN, detail="agent cannot fetch another agent's commands")
        commands = list(
            db.scalars(
                select(Command)
                .where(Command.agent_id == agent_id, Command.status == "pending")
                .order_by(Command.created_at)
                .limit(25)
            ).all()
        )
        for command in commands:
            command.status = "sent"
            command.sent_at = utcnow()
        db.commit()
        return commands

    authenticate_dashboard_request(request, settings)
    commands = list(db.scalars(select(Command).where(Command.agent_id == agent_id).order_by(desc(Command.created_at)).limit(100)).all())
    return commands


def authenticate_agent_request(request: Request, db: Session) -> Agent | None:
    x_agent_id = request.headers.get("x-agent-id")
    x_tenant_id = request.headers.get("x-tenant-id")
    header_api_key = request.headers.get("x-agent-api-key")
    if not any([x_agent_id, x_tenant_id, header_api_key]):
        return None
    api_key = bearer_or_header(request, header_api_key)
    if not x_agent_id or not x_tenant_id or not api_key:
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="complete agent authentication headers are required")
    agent = db.get(Agent, x_agent_id)
    if not agent or agent.tenant_id != x_tenant_id or not verify_api_key(api_key, agent.api_key_hash):
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="invalid agent authentication")
    return agent


def authenticate_dashboard_request(request: Request, settings: Settings) -> None:
    token = request.headers.get("x-dashboard-token")
    auth = request.headers.get("authorization", "")
    if not token and auth.startswith("Bearer "):
        token = auth.removeprefix("Bearer ").strip()
    if not token or not hmac.compare_digest(token, settings.dashboard_token):
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="dashboard authentication required")


def mark_stale_agents(db: Session) -> None:
    cutoff = datetime.now(timezone.utc) - timedelta(minutes=3)
    stale = list(db.scalars(select(Agent).where(Agent.last_heartbeat.is_not(None), Agent.last_heartbeat < cutoff, Agent.status == "online")).all())
    for agent in stale:
        agent.status = "offline"
    if stale:
        db.commit()
