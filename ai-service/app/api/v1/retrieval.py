import time
import structlog
from fastapi import APIRouter, Depends

from app.auth.cognito import require_auth
from app.core.config import settings
from app.db.query_log_repository import write_query_log
from app.models.requests import ChatRequest
from app.models.responses import ChatResponse
from app.observability.langfuse_client import get_langfuse
from app.services.retrieval.retriever import Retriever
from app.services.retrieval.reranker import get_reranker
from app.services.llm.orchestrator import LLMOrchestrator
from app.services.evaluation.evaluator import RAGEvaluator

log = structlog.get_logger(__name__)
router = APIRouter()

_retriever = Retriever()
_orchestrator = LLMOrchestrator()
_evaluator = RAGEvaluator()

_COST_PER_TOKEN: dict[str, float] = {
    "gpt-4o": 0.000005,
    "gpt-4o-mini": 0.0000002,
    "claude-sonnet-4-6": 0.000003,
    "claude-3-5-sonnet-20241022": 0.000003,
}


@router.post("/chat", response_model=ChatResponse, tags=["Chat"])
async def chat(
    req: ChatRequest,
    _claims: dict = Depends(require_auth),
) -> ChatResponse:
    logger = log.bind(chat_id=str(req.chat_id), tenant_id=str(req.tenant_id))
    logger.info("Chat request received", query_len=len(req.query))

    langfuse = get_langfuse()
    trace = langfuse.trace(
        name="rag-query",
        input=req.query,
        user_id=str(req.tenant_id),
        metadata={"chat_id": str(req.chat_id)},
    )

    top_k = req.top_k or settings.retrieval_top_k

    # 1. Semantic retrieval
    retrieval_span = trace.span(
        name="document-retrieval",
        input={"query": req.query, "top_k": top_k},
    )
    t0 = time.perf_counter()
    candidates = await _retriever.retrieve(req.query, req.tenant_id, top_k=top_k)
    retrieval_ms = int((time.perf_counter() - t0) * 1000)
    retrieval_span.end(
        output={"chunks_retrieved": len(candidates)},
        metadata={"latency_ms": retrieval_ms},
    )

    # 2. Cross-encoder reranking (synchronous, CPU-bound — no separate span needed)
    reranker = get_reranker()
    reranked = reranker.rerank(req.query, candidates, top_k=settings.rerank_top_k)

    # 3. LLM generation with grounded context
    llm_span = trace.span(
        name="llm-generation",
        input={"chunks_count": len(reranked), "query": req.query},
    )
    t1 = time.perf_counter()
    response = await _orchestrator.generate(req, reranked)
    llm_ms = int((time.perf_counter() - t1) * 1000)
    llm_span.end(
        output={"answer_len": len(response.answer)},
        metadata={
            "latency_ms": llm_ms,
            "tokens_used": response.tokens_used,
            "model": response.model_used,
        },
    )

    # 4. RAGAS evaluation (non-blocking)
    eval_span = trace.span(name="ragas-evaluation")
    _evaluator.evaluate(req.query, response.answer, reranked)
    eval_span.end()

    cost_usd = response.tokens_used * _COST_PER_TOKEN.get(response.model_used, 0.000003)

    trace.update(
        output=response.answer,
        metadata={
            "total_latency_ms": response.latency_ms,
            "tokens_used": response.tokens_used,
            "cost_usd": round(cost_usd, 6),
        },
    )

    # 5. Persist query log to RDS (swallows errors — never blocks response)
    await write_query_log(
        query_text=req.query,
        retrieved_chunks=len(reranked),
        latency_ms=response.latency_ms,
        tokens_used=response.tokens_used,
        cost_usd=round(cost_usd, 6),
    )

    logger.info("Chat response ready", latency_ms=response.latency_ms, citations=len(reranked))
    return response
