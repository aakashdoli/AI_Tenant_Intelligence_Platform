import structlog
from contextlib import asynccontextmanager

from fastapi import FastAPI
from fastapi.middleware.cors import CORSMiddleware
from prometheus_fastapi_instrumentator import Instrumentator

from app.api.router import api_router
from app.core.config import settings
from app.core.logging import configure_logging
from app.db.qdrant_client import QdrantClientManager
from app.db.redis_client import RedisClientManager

configure_logging()
log = structlog.get_logger(__name__)


@asynccontextmanager
async def lifespan(app: FastAPI):
    log.info("Starting TenantIQ AI Service", version="1.0.0", environment=settings.environment)

    # Initialize Qdrant collection
    qdrant = QdrantClientManager()
    await qdrant.ensure_collection()
    app.state.qdrant = qdrant

    # Initialize Redis
    redis = RedisClientManager()
    await redis.connect()
    app.state.redis = redis

    # Create query_logs table if it does not exist
    import app.db.query_log_model  # noqa: F401 — registers the model with Base
    from app.db.postgres_client import engine, Base
    async with engine.begin() as conn:
        await conn.run_sync(Base.metadata.create_all)

    # Warm up Langfuse client (no-op when keys are blank)
    from app.observability.langfuse_client import get_langfuse
    get_langfuse()

    log.info("All connections initialized — service ready")
    yield

    # Shutdown
    await redis.disconnect()
    log.info("AI Service shutdown complete")


app = FastAPI(
    title="TenantIQ AI Service",
    description="RAG pipeline, embeddings, retrieval, and LLM orchestration",
    version="1.0.0",
    docs_url="/docs" if settings.environment != "production" else None,
    redoc_url=None,
    lifespan=lifespan,
)

app.add_middleware(
    CORSMiddleware,
    allow_origins=["http://localhost:8080", "http://backend:8080"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# Prometheus metrics (public — no auth)
Instrumentator().instrument(app).expose(app, endpoint="/metrics")

# API routes
app.include_router(api_router)
