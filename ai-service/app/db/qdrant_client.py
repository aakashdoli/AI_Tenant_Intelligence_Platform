import structlog
from qdrant_client import AsyncQdrantClient
from qdrant_client.models import Distance, VectorParams, OptimizersConfigDiff

from app.core.config import settings

log = structlog.get_logger(__name__)


class QdrantClientManager:
    def __init__(self):
        self._client = AsyncQdrantClient(
            host=settings.qdrant_host,
            port=settings.qdrant_port,
        )
        self.collection = settings.qdrant_collection

    @property
    def client(self) -> AsyncQdrantClient:
        return self._client

    async def ensure_collection(self) -> None:
        """Create the vector collection if it doesn't exist."""
        collections = await self._client.get_collections()
        names = {c.name for c in collections.collections}

        if self.collection not in names:
            await self._client.create_collection(
                collection_name=self.collection,
                vectors_config=VectorParams(
                    size=settings.embedding_dimension,
                    distance=Distance.COSINE,
                ),
                optimizers_config=OptimizersConfigDiff(
                    indexing_threshold=10_000,
                ),
            )
            log.info("Qdrant collection created", collection=self.collection)
        else:
            log.info("Qdrant collection exists", collection=self.collection)

    async def close(self) -> None:
        await self._client.close()


# Module-level singleton
_manager: QdrantClientManager | None = None


def get_qdrant_manager() -> QdrantClientManager:
    global _manager
    if _manager is None:
        _manager = QdrantClientManager()
    return _manager
