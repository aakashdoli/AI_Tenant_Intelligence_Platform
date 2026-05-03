from functools import lru_cache
from typing import List

import structlog
from sentence_transformers import CrossEncoder

from app.core.config import settings
from app.models.responses import Citation

log = structlog.get_logger(__name__)


class Reranker:
    """
    Cross-encoder reranker for precision-first re-scoring of retrieved chunks.
    Uses a lightweight ms-marco model for low-latency inference.
    """

    def __init__(self, model_name: str = settings.reranker_model):
        log.info("Loading reranker model", model=model_name)
        self._model = CrossEncoder(model_name, max_length=512)
        log.info("Reranker model loaded")

    def rerank(
        self,
        query: str,
        citations: List[Citation],
        top_k: int = settings.rerank_top_k,
    ) -> List[Citation]:
        if not citations:
            return []

        pairs = [(query, c.content) for c in citations]
        scores = self._model.predict(pairs)

        # Attach reranker scores and sort descending
        scored = sorted(
            zip(citations, scores),
            key=lambda x: x[1],
            reverse=True,
        )

        top = scored[:top_k]
        reranked = []
        for citation, score in top:
            reranked.append(
                Citation(
                    document_id=citation.document_id,
                    document_name=citation.document_name,
                    chunk_id=citation.chunk_id,
                    content=citation.content,
                    score=float(score),
                    page_number=citation.page_number,
                )
            )

        log.info("Reranking complete", input=len(citations), output=len(reranked))
        return reranked


@lru_cache(maxsize=1)
def get_reranker() -> Reranker:
    """Cached singleton reranker instance."""
    return Reranker()
