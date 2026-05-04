from __future__ import annotations

from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.orm import Session

from ..database import get_db
from ..detection import run_detections
from ..models import Agent, Alert, Command, Event, utcnow
from ..schemas import HeartbeatRequest, TelemetryBatch
from ..security import get_current_agent

router = APIRouter(prefix="/api", tags=["agent telemetry"])


@router.post("/heartbeat")
def heartbeat(payload: HeartbeatRequest, agent: Agent = Depends(get_current_agent), db: Session = Depends(get_db)) -> dict[str, str]:
    if payload.agent_id != agent.id or payload.tenant_id != agent.tenant_id:
        raise HTTPException(status_code=status.HTTP_403_FORBIDDEN, detail="heartbeat identity mismatch")
    agent.hostname = payload.hostname
    agent.system_info = payload.system_info
    agent.isolation_status = payload.isolation_status
    agent.last_heartbeat = utcnow()
    agent.status = "online"
    agent.updated_at = utcnow()
    db.commit()
    return {"status": "ok"}


@router.post("/telemetry")
def telemetry(payload: TelemetryBatch, agent: Agent = Depends(get_current_agent), db: Session = Depends(get_db)) -> dict[str, int]:
    if payload.agent_id != agent.id or payload.tenant_id != agent.tenant_id:
        raise HTTPException(status_code=status.HTTP_403_FORBIDDEN, detail="telemetry identity mismatch")

    stored = 0
    alerts = 0
    for item in payload.events:
        if item.agent_id != agent.id or item.tenant_id != agent.tenant_id:
            raise HTTPException(status_code=status.HTTP_403_FORBIDDEN, detail="event identity mismatch")
        event = Event(
            tenant_id=item.tenant_id,
            agent_id=item.agent_id,
            hostname=item.hostname,
            timestamp=item.timestamp,
            event_type=item.event_type,
            severity=item.severity,
            source=item.source,
            raw_data=item.raw_data,
            normalized=item.normalized,
        )
        db.add(event)
        db.flush()
        stored += 1
        for detection in run_detections(event_to_detection_dict(event)):
            db.add(
                Alert(
                    tenant_id=event.tenant_id,
                    agent_id=event.agent_id,
                    event_id=event.id,
                    timestamp=event.timestamp,
                    rule_id=detection.rule_id,
                    rule_name=detection.rule_name,
                    severity=detection.severity,
                    mitre_attack=detection.mitre_attack,
                    explanation=detection.explanation,
                    related_event=detection.related_event,
                )
            )
            alerts += 1
        maybe_update_command_from_event(event, db)

    agent.last_heartbeat = utcnow()
    agent.status = "online"
    db.commit()
    return {"stored_events": stored, "generated_alerts": alerts}


def event_to_detection_dict(event: Event) -> dict:
    return {
        "timestamp": event.timestamp.isoformat(),
        "tenant_id": event.tenant_id,
        "agent_id": event.agent_id,
        "hostname": event.hostname,
        "event_type": event.event_type,
        "severity": event.severity,
        "source": event.source,
        "raw_data": event.raw_data,
        "normalized": event.normalized,
    }


def maybe_update_command_from_event(event: Event, db: Session) -> None:
    if event.event_type != "response_action_result":
        return
    command_id = (event.raw_data or {}).get("command_id")
    if not command_id:
        return
    command = db.get(Command, str(command_id))
    if not command:
        return
    command.status = "completed" if (event.raw_data or {}).get("success") else "failed"
    command.result = event.raw_data
    command.completed_at = utcnow()
