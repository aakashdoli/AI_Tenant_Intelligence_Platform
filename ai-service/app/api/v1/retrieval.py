import structlog
from fastapi import APIRouter, HTTPException

from app.core.config import settings
from app.models.requests import ChatRequest
from app.models.responses import ChatResponse
from app.services.retrieval.retriever import Retriever
from app.services.retrieval.reranker import get_reranker
from app.services.llm.orchestrator import LLMOrchestrator
from app.services.evaluation.evaluator import RAGEvaluator

log = structlog.get_logger(__name__)
router = APIRouter()

_retriever = Retriever()
_orchestrator = LLMOrchestrator()
_evaluator = RAGEvaluator()


@router.post("/chat", response_model=ChatResponse, tags=["Chat"])
async def chat(req: ChatRequest) -> ChatResponse:
    logger = log.bind(chat_id=str(req.chat_id), tenant_id=str(req.tenant_id))
    logger.info("Chat request received", query_len=len(req.query))

    top_k = req.top_k or settings.retrieval_top_k

    # 1. Semantic retrieval
    candidates = await _retriever.retrieve(req.query, req.tenant_id, top_k=top_k)

    # 2. Cross-encoder reranking
    reranker = get_reranker()
    reranked = reranker.rerank(req.query, candidates, top_k=settings.rerank_top_k)

    # 3. LLM generation with grounded context
    response = await _orchestrator.generate(req, reranked)

    # 4. Evaluate quality (async-friendly, non-blocking)
    _evaluator.evaluate(req.query, response.answer, reranked)

    logger.info("Chat response ready", latency_ms=response.latency_ms, citations=len(reranked))
    return response
