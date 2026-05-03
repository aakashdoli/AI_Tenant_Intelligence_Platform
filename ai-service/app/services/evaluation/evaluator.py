from dataclasses import dataclass
from typing import List, Optional

import structlog

from app.models.responses import Citation

log = structlog.get_logger(__name__)


@dataclass
class EvaluationResult:
    has_context: bool
    context_used: bool
    citation_count: int
    avg_retrieval_score: float
    top_score: float
    faithfulness_flag: Optional[str]
    quality_tier: str


class RAGEvaluator:
    """
    Lightweight evaluation layer for RAG response quality.
    Computes retrieval quality metrics and flags potential faithfulness issues.
    Production systems should augment this with an LLM judge for hallucination detection.
    """

    SCORE_THRESHOLDS = {
        "high": 0.75,
        "medium": 0.50,
        "low": 0.0,
    }

    def evaluate(
        self,
        query: str,
        answer: str,
        citations: List[Citation],
    ) -> EvaluationResult:
        has_context = len(citations) > 0
        avg_score = sum(c.score for c in citations) / len(citations) if citations else 0.0
        top_score = max((c.score for c in citations), default=0.0)

        # Simple faithfulness signal: check if answer references "I don't know" patterns
        # when context was available (may indicate retrieval failure)
        faithfulness_flag = None
        no_info_phrases = ["i don't know", "i cannot find", "no information", "not mentioned"]
        if has_context and any(p in answer.lower() for p in no_info_phrases):
            faithfulness_flag = "possible_retrieval_failure"

        quality_tier = self._compute_tier(avg_score, has_context)

        result = EvaluationResult(
            has_context=has_context,
            context_used=has_context and faithfulness_flag is None,
            citation_count=len(citations),
            avg_retrieval_score=round(avg_score, 4),
            top_score=round(top_score, 4),
            faithfulness_flag=faithfulness_flag,
            quality_tier=quality_tier,
        )

        log.info(
            "RAG evaluation",
            quality_tier=quality_tier,
            citations=len(citations),
            avg_score=result.avg_retrieval_score,
            flag=faithfulness_flag,
        )

        return result

    def _compute_tier(self, avg_score: float, has_context: bool) -> str:
        if not has_context:
            return "no_context"
        if avg_score >= self.SCORE_THRESHOLDS["high"]:
            return "high"
        if avg_score >= self.SCORE_THRESHOLDS["medium"]:
            return "medium"
        return "low"
