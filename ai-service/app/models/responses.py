from typing import List, Optional
from uuid import UUID

from pydantic import BaseModel


class Citation(BaseModel):
    document_id: str
    document_name: str
    chunk_id: str
    content: str
    score: float
    page_number: Optional[int] = None


class IngestResponse(BaseModel):
    document_id: UUID
    status: str
    chunk_count: int
    error: Optional[str] = None


class ChatResponse(BaseModel):
    answer: str
    citations: List[Citation]
    tokens_used: int
    latency_ms: int
    model_used: str


class HealthResponse(BaseModel):
    status: str
    version: str
    services: dict
