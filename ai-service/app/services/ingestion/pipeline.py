import time
import uuid
import structlog
from typing import List

from qdrant_client.models import PointStruct

from app.core.config import settings
from app.db.qdrant_client import get_qdrant_manager
from app.models.requests import IngestRequest
from app.models.responses import IngestResponse
from app.services.ingestion.chunker import TextChunker
from app.services.ingestion.extractor import TextExtractor
from app.services.embeddings.embedder import Embedder

log = structlog.get_logger(__name__)


class IngestionPipeline:
    def __init__(self):
        self.extractor = TextExtractor()
        self.chunker = TextChunker()
        self.embedder = Embedder()

    async def run(self, req: IngestRequest) -> IngestResponse:
        start = time.monotonic()
        logger = log.bind(document_id=str(req.document_id), tenant_id=str(req.tenant_id))

        try:
            # 1. Extract text
            logger.info("Extracting text", mime_type=req.mime_type)
            raw_text = self.extractor.extract(req.storage_path, req.mime_type)

            if not raw_text.strip():
                return IngestResponse(
                    document_id=req.document_id,
                    status="failed",
                    chunk_count=0,
                    error="No extractable text found in document",
                )

            # 2. Chunk
            logger.info("Chunking text", text_length=len(raw_text))
            base_metadata = {
                "document_id": str(req.document_id),
                "tenant_id": str(req.tenant_id),
                "document_name": req.document_name,
                "mime_type": req.mime_type,
            }
            chunks = self.chunker.chunk(raw_text, base_metadata)
            logger.info("Chunks generated", count=len(chunks))

            if not chunks:
                return IngestResponse(
                    document_id=req.document_id,
                    status="failed",
                    chunk_count=0,
                    error="No chunks generated",
                )

            # 3. Embed
            texts = [c.text for c in chunks]
            vectors = self.embedder.embed_batch(texts)

            # 4. Upsert to Qdrant
            await self._upsert_vectors(req, chunks, vectors)

            elapsed = int((time.monotonic() - start) * 1000)
            logger.info("Ingestion complete", chunks=len(chunks), latency_ms=elapsed)

            return IngestResponse(
                document_id=req.document_id,
                status="completed",
                chunk_count=len(chunks),
            )

        except Exception as exc:
            logger.exception("Ingestion pipeline failed", error=str(exc))
            return IngestResponse(
                document_id=req.document_id,
                status="failed",
                chunk_count=0,
                error=str(exc),
            )

    async def _upsert_vectors(self, req: IngestRequest, chunks, vectors) -> None:
        qdrant = get_qdrant_manager()
        points: List[PointStruct] = []

        for chunk, vector in zip(chunks, vectors):
            point_id = str(uuid.uuid5(uuid.NAMESPACE_DNS, f"{req.document_id}:{chunk.index}"))
            points.append(
                PointStruct(
                    id=point_id,
                    vector=vector.tolist(),
                    payload={
                        "document_id": str(req.document_id),
                        "tenant_id": str(req.tenant_id),
                        "document_name": req.document_name,
                        "chunk_index": chunk.index,
                        "content": chunk.text,
                        "char_start": chunk.char_start,
                        "char_end": chunk.char_end,
                    },
                )
            )

        # Batch upsert in chunks of 100
        batch_size = 100
        for i in range(0, len(points), batch_size):
            batch = points[i : i + batch_size]
            await qdrant.client.upsert(
                collection_name=settings.qdrant_collection,
                points=batch,
            )
