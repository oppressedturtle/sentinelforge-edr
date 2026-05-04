from __future__ import annotations

from datetime import datetime, timezone

from .database import SessionLocal, init_db
from .detection import run_detections
from .models import Agent, Alert, Event, Tenant, utcnow
from .security import hash_api_key


def seed() -> None:
    init_db()
    db = SessionLocal()
    try:
        tenant = db.get(Tenant, "tenant-demo")
        if not tenant:
            tenant = Tenant(id="tenant-demo", name="tenant-demo")
            db.add(tenant)

        agent = db.get(Agent, "demo-agent-001")
        if not agent:
            agent = Agent(
                id="demo-agent-001",
                tenant_id="tenant-demo",
                hostname="WIN-DEMO-01",
                api_key_hash=hash_api_key("demo-agent-key"),
                status="online",
                last_heartbeat=utcnow(),
                system_info={
                    "hostname": "WIN-DEMO-01",
                    "username": "DEMO\\analyst",
                    "os_version": "Windows 11 23H2",
                    "ip_address": "192.168.1.25",
                    "mac_address": "00-11-22-33-44-55",
                    "agent_version": "0.1.0",
                },
                capabilities={"process_monitoring": True, "file_monitoring": True, "network_monitoring": True, "response_actions": True},
            )
            db.add(agent)
            db.flush()

        event = Event(
            tenant_id="tenant-demo",
            agent_id="demo-agent-001",
            hostname="WIN-DEMO-01",
            timestamp=datetime.now(timezone.utc),
            event_type="process_start",
            severity="info",
            source="process_monitor",
            raw_data={
                "name": "powershell.exe",
                "cmdline": "powershell.exe -EncodedCommand SQBFAFgA",
                "pid": 4242,
                "parent_name": "cmd.exe",
            },
            normalized={
                "name": "powershell.exe",
                "cmdline": "powershell.exe -EncodedCommand SQBFAFgA",
                "pid": 4242,
                "parent_name": "cmd.exe",
            },
        )
        db.add(event)
        db.flush()
        for detection in run_detections(
            {
                "event_type": event.event_type,
                "severity": event.severity,
                "source": event.source,
                "raw_data": event.raw_data,
                "normalized": event.normalized,
                "tenant_id": event.tenant_id,
                "agent_id": event.agent_id,
                "hostname": event.hostname,
            }
        ):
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
        db.commit()
    finally:
        db.close()


if __name__ == "__main__":
    seed()
    print("Seeded SentinelForge demo data.")
