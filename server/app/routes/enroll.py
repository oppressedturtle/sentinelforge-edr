from __future__ import annotations

from fastapi import APIRouter, Depends, HTTPException, status
from sqlalchemy.orm import Session

from ..config import Settings, get_settings
from ..database import get_db
from ..models import Agent, Tenant, utcnow
from ..schemas import EnrollRequest, EnrollResponse
from ..security import generate_api_key, hash_api_key, validate_enrollment_token

router = APIRouter(prefix="/api", tags=["agent enrollment"])


@router.post("/enroll", response_model=EnrollResponse)
def enroll(payload: EnrollRequest, db: Session = Depends(get_db), settings: Settings = Depends(get_settings)) -> EnrollResponse:
    if not validate_enrollment_token(settings, payload.tenant_id, payload.enrollment_token):
        raise HTTPException(status_code=status.HTTP_401_UNAUTHORIZED, detail="invalid enrollment token")

    tenant = db.get(Tenant, payload.tenant_id)
    if not tenant:
        tenant = Tenant(id=payload.tenant_id, name=payload.tenant_id)
        db.add(tenant)

    api_key = generate_api_key()
    agent = db.get(Agent, payload.agent_id)
    if agent and agent.tenant_id != payload.tenant_id:
        raise HTTPException(status_code=status.HTTP_409_CONFLICT, detail="agent_id already belongs to another tenant")
    if not agent:
        agent = Agent(
            id=payload.agent_id,
            tenant_id=payload.tenant_id,
            hostname=payload.hostname,
            api_key_hash=hash_api_key(api_key),
            system_info=payload.system_info,
            capabilities=payload.capabilities,
            status="enrolled",
        )
        db.add(agent)
    else:
        agent.hostname = payload.hostname
        agent.api_key_hash = hash_api_key(api_key)
        agent.system_info = payload.system_info
        agent.capabilities = payload.capabilities
        agent.status = "enrolled"
        agent.updated_at = utcnow()

    db.commit()
    return EnrollResponse(agent_id=agent.id, api_key=api_key)
