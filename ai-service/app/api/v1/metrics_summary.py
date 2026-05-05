from fastapi import APIRouter
from pydantic import BaseModel

router = APIRouter()


class MetricsSummary(BaseModel):
    service: str
    version: str
    observability: str
    prometheus_metrics: str


@router.get("/metrics/info", response_model=MetricsSummary, tags=["Observability"])
async def metrics_info() -> MetricsSummary:
    """JSON summary of service observability stack. Prometheus scrape target is at /metrics."""
    return MetricsSummary(
        service="tenantiq-ai-service",
        version="1.0.0",
        observability="langfuse",
        prometheus_metrics="/metrics",
    )
