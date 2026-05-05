import structlog
from sqlalchemy import select

from app.db.postgres_client import AsyncSessionLocal
from app.db.query_log_model import QueryLog

log = structlog.get_logger(__name__)


async def write_query_log(
    query_text: str,
    retrieved_chunks: int,
    latency_ms: int,
    tokens_used: int,
    cost_usd: float,
) -> None:
    """Persist a RAG query log row to RDS. Errors are swallowed so they never
    break the caller's response path."""
    try:
        async with AsyncSessionLocal() as session:
            row = QueryLog(
                query_text=query_text,
                retrieved_chunks=retrieved_chunks,
                latency_ms=latency_ms,
                tokens_used=tokens_used,
                cost_usd=cost_usd,
            )
            session.add(row)
            await session.commit()
    except Exception:
        log.exception("Failed to write query log", query_prefix=query_text[:80])


async def get_recent_logs(limit: int = 50) -> list[QueryLog]:
    """Return up to *limit* most recent query log rows, newest first."""
    async with AsyncSessionLocal() as session:
        result = await session.execute(
            select(QueryLog).order_by(QueryLog.timestamp.desc()).limit(limit)
        )
        return list(result.scalars().all())
