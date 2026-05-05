from datetime import datetime
from uuid import UUID

import structlog
from fastapi import APIRouter, Depends, Query
from pydantic import BaseModel

from app.auth.cognito import require_auth
from app.db.query_log_repository import get_recent_logs

log = structlog.get_logger(__name__)
router = APIRouter()


class QueryLogResponse(BaseModel):
    id: UUID
    query_text: str
    retrieved_chunks: int
    latency_ms: int
    tokens_used: int
    cost_usd: float
    timestamp: datetime

    model_config = {"from_attributes": True}


@router.get("/query-logs", response_model=list[QueryLogResponse], tags=["Observability"])
async def list_query_logs(
    limit: int = Query(default=50, ge=1, le=500, description="Number of recent log rows to return"),
    _claims: dict = Depends(require_auth),
) -> list[QueryLogResponse]:
    rows = await get_recent_logs(limit=limit)
    return [QueryLogResponse.model_validate(r) for r in rows]
