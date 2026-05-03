from typing import List, Optional
from uuid import UUID

from pydantic import BaseModel, Field


class IngestRequest(BaseModel):
    document_id: UUID
    tenant_id: UUID
    storage_path: str
    mime_type: str
    document_name: str


class HistoryMessage(BaseModel):
    role: str = Field(pattern="^(user|assistant|system)$")
    content: str


class ChatRequest(BaseModel):
    query: str = Field(min_length=1, max_length=32_000)
    tenant_id: UUID
    chat_id: UUID
    history: List[HistoryMessage] = Field(default_factory=list)
    top_k: Optional[int] = None
