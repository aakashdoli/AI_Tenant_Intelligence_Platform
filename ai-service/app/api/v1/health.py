from fastapi import APIRouter, Request

from app.models.responses import HealthResponse

router = APIRouter()


@router.get("/health", response_model=HealthResponse, tags=["Health"])
async def health(request: Request) -> HealthResponse:
    services = {}

    # Qdrant
    try:
        qdrant = request.app.state.qdrant
        await qdrant.client.get_collections()
        services["qdrant"] = "healthy"
    except Exception:
        services["qdrant"] = "unhealthy"

    # Redis
    try:
        redis = request.app.state.redis
        await redis.client.ping()
        services["redis"] = "healthy"
    except Exception:
        services["redis"] = "unhealthy"

    all_healthy = all(v == "healthy" for v in services.values())
    return HealthResponse(
        status="healthy" if all_healthy else "degraded",
        version="1.0.0",
        services=services,
    )
