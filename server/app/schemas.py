from __future__ import annotations

from datetime import datetime, timezone
from typing import Any, Literal

from pydantic import BaseModel, ConfigDict, Field, field_validator


Severity = Literal["info", "low", "medium", "high", "critical"]
CommandAction = Literal["kill_process", "quarantine_file", "simulate_isolate_host", "isolate_host"]


class SystemInfo(BaseModel):
    model_config = ConfigDict(extra="allow")

    hostname: str = ""
    username: str = ""
    os_version: str = ""
    ip_address: str = ""
    mac_address: str = ""
    agent_version: str = ""


class EnrollRequest(BaseModel):
    tenant_id: str = Field(min_length=1, max_length=128)
    agent_id: str = Field(min_length=1, max_length=128)
    enrollment_token: str = Field(min_length=1, max_length=512)
    hostname: str = Field(min_length=1, max_length=255)
    system_info: dict[str, Any] = Field(default_factory=dict)
    capabilities: dict[str, Any] = Field(default_factory=dict)


class EnrollResponse(BaseModel):
    agent_id: str
    api_key: str


class HeartbeatRequest(BaseModel):
    tenant_id: str
    agent_id: str
    hostname: str
    system_info: dict[str, Any] = Field(default_factory=dict)
    isolation_status: str = "not_isolated"
    health: dict[str, Any] = Field(default_factory=dict)


class TelemetryEventIn(BaseModel):
    timestamp: datetime = Field(default_factory=lambda: datetime.now(timezone.utc))
    tenant_id: str
    agent_id: str
    hostname: str
    event_type: str = Field(min_length=1, max_length=128)
    severity: Severity = "info"
    source: str = Field(min_length=1, max_length=128)
    raw_data: dict[str, Any] = Field(default_factory=dict)
    normalized: dict[str, Any] = Field(default_factory=dict)

    @field_validator("timestamp")
    @classmethod
    def timestamp_must_have_tz(cls, value: datetime) -> datetime:
        if value.tzinfo is None:
            return value.replace(tzinfo=timezone.utc)
        return value


class TelemetryBatch(BaseModel):
    tenant_id: str
    agent_id: str
    hostname: str
    events: list[TelemetryEventIn] = Field(min_length=1, max_length=1000)


class CommandCreate(BaseModel):
    action: CommandAction
    arguments: dict[str, Any] = Field(default_factory=dict)


class LoginRequest(BaseModel):
    username: str
    password: str


class LoginResponse(BaseModel):
    token: str


class TenantOut(BaseModel):
    id: str
    name: str
    created_at: datetime

    model_config = ConfigDict(from_attributes=True)


class AgentOut(BaseModel):
    id: str
    tenant_id: str
    hostname: str
    status: str
    isolation_status: str
    system_info: dict[str, Any]
    capabilities: dict[str, Any]
    last_heartbeat: datetime | None
    created_at: datetime
    updated_at: datetime

    model_config = ConfigDict(from_attributes=True)


class EventOut(BaseModel):
    id: int
    tenant_id: str
    agent_id: str
    hostname: str
    timestamp: datetime
    event_type: str
    severity: str
    source: str
    raw_data: dict[str, Any]
    normalized: dict[str, Any]

    model_config = ConfigDict(from_attributes=True)


class AlertOut(BaseModel):
    id: int
    tenant_id: str
    agent_id: str
    event_id: int
    timestamp: datetime
    rule_id: str
    rule_name: str
    severity: str
    mitre_attack: str | None
    explanation: str
    related_event: dict[str, Any]
    status: str

    model_config = ConfigDict(from_attributes=True)


class CommandOut(BaseModel):
    id: str
    tenant_id: str
    agent_id: str
    action: str
    arguments: dict[str, Any]
    status: str
    result: dict[str, Any] | None
    created_at: datetime
    sent_at: datetime | None
    completed_at: datetime | None

    model_config = ConfigDict(from_attributes=True)
