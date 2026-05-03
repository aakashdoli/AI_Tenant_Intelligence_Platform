from functools import lru_cache
from typing import List

import numpy as np
import structlog
from sentence_transformers import SentenceTransformer

from app.core.config import settings

log = structlog.get_logger(__name__)


class Embedder:
    """Generates dense vector embeddings using a SentenceTransformer model."""

    def __init__(self, model_name: str = settings.embedding_model):
        log.info("Loading embedding model", model=model_name)
        self._model = SentenceTransformer(model_name)
        log.info("Embedding model loaded")

    def embed(self, text: str) -> np.ndarray:
        return self._model.encode(text, normalize_embeddings=True)

    def embed_batch(self, texts: List[str], batch_size: int = 32) -> List[np.ndarray]:
        embeddings = self._model.encode(
            texts,
            batch_size=batch_size,
            normalize_embeddings=True,
            show_progress_bar=False,
        )
        return [embeddings[i] for i in range(len(embeddings))]

    @property
    def dimension(self) -> int:
        return self._model.get_sentence_embedding_dimension()


@lru_cache(maxsize=1)
def get_embedder() -> Embedder:
    """Cached singleton embedder instance."""
    return Embedder()
