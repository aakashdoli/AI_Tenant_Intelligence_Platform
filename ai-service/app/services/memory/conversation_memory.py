import json
from typing import List
from uuid import UUID

import structlog
import tiktoken

from app.core.config import settings
from app.models.requests import HistoryMessage

log = structlog.get_logger(__name__)

MEMORY_KEY_PREFIX = "memory:chat:"


class ConversationMemory:
    """
    Redis-backed short-term conversation memory with token-aware truncation.
    Stores recent message pairs and trims when approaching the token budget.
    """

    def __init__(self, redis_client):
        self._redis = redis_client
        try:
            self._tokenizer = tiktoken.encoding_for_model("gpt-4")
        except Exception:
            self._tokenizer = tiktoken.get_encoding("cl100k_base")

    def _key(self, chat_id: UUID) -> str:
        return f"{MEMORY_KEY_PREFIX}{chat_id}"

    async def load(self, chat_id: UUID) -> List[HistoryMessage]:
        raw = await self._redis.get(self._key(chat_id))
        if not raw:
            return []
        try:
            data = json.loads(raw)
            return [HistoryMessage(**m) for m in data]
        except Exception:
            return []

    async def append(self, chat_id: UUID, user_content: str, assistant_content: str) -> None:
        history = await self.load(chat_id)

        history.append(HistoryMessage(role="user", content=user_content))
        history.append(HistoryMessage(role="assistant", content=assistant_content))

        # Trim to token budget
        history = self._trim(history)

        await self._redis.setex(
            self._key(chat_id),
            settings.memory_ttl_seconds,
            json.dumps([m.model_dump() for m in history]),
        )

    def _trim(self, history: List[HistoryMessage]) -> List[HistoryMessage]:
        while history and self._token_count(history) > settings.max_memory_tokens:
            # Remove oldest pair (user + assistant)
            history = history[2:] if len(history) >= 2 else []
        return history

    def _token_count(self, history: List[HistoryMessage]) -> int:
        text = " ".join(m.content for m in history)
        return len(self._tokenizer.encode(text))

    async def clear(self, chat_id: UUID) -> None:
        await self._redis.delete(self._key(chat_id))
