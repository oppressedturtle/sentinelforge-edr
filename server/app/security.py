from __future__ import annotations

import hashlib
import hmac
import secrets
from typing import Annotated

from fastapi import Depends, Header, HTTPException, Request, status
from sqlalchemy.orm import Session

from .config import Settings, get_settings
from .database import get_db
from .models import Agent


def generate_api_key() -> str:
    return "sf_" + secrets.token_urlsafe(36)


def hash_api_key(api_key: str) -> str:
    return hashlib.sha256(api_key.encode("utf-8")).hexdigest()


def verify_api_key(api_key: str, stored_hash: str) -> bool:
    return hmac.compare_digest(hash_api_key(api_key), stored_hash)


def validate_enrollment_token(settings: Settings, tenant_id: str, token: str) -> bool:
    expected = settings.tenant_tokens().get(tenant_id, settings.default_enrollment_token)
    return hmac.compare_digest(expected, token)


def bearer_or_header(request: Request, x_agent_api_key: str | None) -> str | None:
    if x_agent_api_key:
        return x_agent_api_key
    auth = request.headers.get("authorization", "")
    prefix = "Bearer "
    if auth.startswith(prefix):
        return auth[len(prefix) :].strip()
    return None


def get_current_agent(
    request: Request,
    x_tenant_id: Annotated[str | None, Header(alias="X-Tenant-ID")] = None,
    x_agent_id: Annotated[str | None, Header(alias="X-Agent-ID")] = None,
    x_agent_api_key: Annotated[str | None, Header(alias="X-Agent-API-Key")] = None,
    db: Session = Depends(get_db),
) -> Agent:
    api_key = bearer_or_header(request, x_agent_api_key)
    if not api_key or not x_agent_id or not x_tenant_id:
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="agent authentication headers are required")
    agent = db.get(Agent, x_agent_id)
    if not agent or agent.tenant_id != x_tenant_id:
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="unknown agent")
    if not verify_api_key(api_key, agent.api_key_hash):
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="invalid agent API key")
    return agent


def require_dashboard_auth(
    request: Request,
    x_dashboard_token: Annotated[str | None, Header(alias="X-Dashboard-Token")] = None,
    settings: Settings = Depends(get_settings),
) -> None:
    token = x_dashboard_token
    auth = request.headers.get("authorization", "")
    if not token and auth.startswith("Bearer "):
        token = auth.removeprefix("Bearer ").strip()
    if not token or not hmac.compare_digest(token, settings.dashboard_token):
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="dashboard authentication required")
