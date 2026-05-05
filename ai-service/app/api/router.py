from fastapi import APIRouter

from app.api.v1.health import router as health_router
from app.api.v1.ingestion import router as ingestion_router
from app.api.v1.metrics_summary import router as metrics_router
from app.api.v1.query_logs import router as query_logs_router
from app.api.v1.retrieval import router as retrieval_router

api_router = APIRouter(prefix="/api/v1")

api_router.include_router(health_router)
api_router.include_router(ingestion_router)
api_router.include_router(retrieval_router)
api_router.include_router(query_logs_router)
api_router.include_router(metrics_router)
