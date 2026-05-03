from typing import List
from uuid import UUID

import structlog
from qdrant_client.models import Filter, FieldCondition, MatchValue

from app.core.config import settings
from app.db.qdrant_client import get_qdrant_manager
from app.models.responses import Citation
from app.services.embeddings.embedder import get_embedder

log = structlog.get_logger(__name__)


class Retriever:
    """Semantic vector retrieval against Qdrant with tenant isolation."""

    async def retrieve(
        self,
        query: str,
        tenant_id: UUID,
        top_k: int = settings.retrieval_top_k,
    ) -> List[Citation]:
        embedder = get_embedder()
        query_vector = embedder.embed(query).tolist()

        qdrant = get_qdrant_manager()

        results = await qdrant.client.search(
            collection_name=settings.qdrant_collection,
            query_vector=query_vector,
            query_filter=Filter(
                must=[
                    FieldCondition(
                        key="tenant_id",
                        match=MatchValue(value=str(tenant_id)),
                    )
                ]
            ),
            limit=top_k,
            with_payload=True,
        )

        citations: List[Citation] = []
        for hit in results:
            payload = hit.payload or {}
            citations.append(
                Citation(
                    document_id=payload.get("document_id", ""),
                    document_name=payload.get("document_name", "Unknown"),
                    chunk_id=str(hit.id),
                    content=payload.get("content", ""),
                    score=float(hit.score),
                )
            )

        log.info("Retrieval complete", query_len=len(query), results=len(citations), tenant_id=str(tenant_id))
        return citations
