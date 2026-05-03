import time
from typing import List

import structlog
import tiktoken

from app.core.config import settings
from app.models.requests import ChatRequest, HistoryMessage
from app.models.responses import ChatResponse, Citation

log = structlog.get_logger(__name__)

SYSTEM_PROMPT = """You are TenantIQ, an AI assistant for property management teams.
You answer questions based exclusively on the provided context documents.
When citing information, reference the source document clearly.
If the answer is not found in the context, say so honestly rather than speculating.
Be concise, professional, and accurate."""

CONTEXT_TEMPLATE = """<context>
{context}
</context>

Based on the context above, answer the following question:
{query}"""


class LLMOrchestrator:
    """
    Orchestrates RAG: builds prompt with retrieved context, calls LLM,
    returns grounded response with source citations.
    """

    def __init__(self):
        self._llm = self._build_llm()
        try:
            self._tokenizer = tiktoken.encoding_for_model("gpt-4")
        except Exception:
            self._tokenizer = tiktoken.get_encoding("cl100k_base")

    def _build_llm(self):
        if settings.llm_provider == "anthropic":
            from langchain_anthropic import ChatAnthropic
            return ChatAnthropic(
                model=settings.llm_model,
                anthropic_api_key=settings.anthropic_api_key,
                temperature=0.1,
                max_tokens=2048,
            )
        elif settings.llm_provider == "openai":
            from langchain_openai import ChatOpenAI
            return ChatOpenAI(
                model=settings.llm_model,
                openai_api_key=settings.openai_api_key,
                temperature=0.1,
                max_tokens=2048,
            )
        else:
            raise ValueError(f"Unsupported LLM provider: {settings.llm_provider}")

    async def generate(
        self,
        request: ChatRequest,
        citations: List[Citation],
    ) -> ChatResponse:
        start = time.monotonic()

        context_blocks = self._build_context(citations)
        messages = self._build_messages(request.query, request.history, context_blocks)

        response = await self._llm.ainvoke(messages)
        answer = response.content

        usage = getattr(response, "usage_metadata", None)
        tokens_used = 0
        if usage:
            tokens_used = getattr(usage, "total_tokens", 0) or 0

        latency_ms = int((time.monotonic() - start) * 1000)

        log.info(
            "LLM response generated",
            tokens=tokens_used,
            latency_ms=latency_ms,
            model=settings.llm_model,
            citations=len(citations),
        )

        return ChatResponse(
            answer=answer,
            citations=citations,
            tokens_used=tokens_used,
            latency_ms=latency_ms,
            model_used=settings.llm_model,
        )

    def _build_context(self, citations: List[Citation]) -> str:
        blocks = []
        for i, c in enumerate(citations, 1):
            blocks.append(
                f"[Source {i}: {c.document_name} | Score: {c.score:.3f}]\n{c.content}"
            )
        return "\n\n---\n\n".join(blocks)

    def _build_messages(
        self,
        query: str,
        history: List[HistoryMessage],
        context: str,
    ) -> List[dict]:
        from langchain_core.messages import SystemMessage, HumanMessage, AIMessage

        messages = [SystemMessage(content=SYSTEM_PROMPT)]

        # Add conversation history
        for msg in history:
            if msg.role == "user":
                messages.append(HumanMessage(content=msg.content))
            elif msg.role == "assistant":
                messages.append(AIMessage(content=msg.content))

        # Current turn with context
        user_content = CONTEXT_TEMPLATE.format(context=context, query=query)
        messages.append(HumanMessage(content=user_content))

        return messages

    def count_tokens(self, text: str) -> int:
        return len(self._tokenizer.encode(text))
