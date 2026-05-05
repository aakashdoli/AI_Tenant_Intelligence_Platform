import structlog
from fastapi import APIRouter, Depends, HTTPException

from app.auth.cognito import require_auth
from app.models.requests import IngestRequest
from app.models.responses import IngestResponse
from app.services.ingestion.pipeline import IngestionPipeline

log = structlog.get_logger(__name__)
router = APIRouter()

_pipeline = IngestionPipeline()


@router.post("/ingest", response_model=IngestResponse, tags=["Ingestion"])
async def ingest_document(
    req: IngestRequest,
    _claims: dict = Depends(require_auth),
) -> IngestResponse:
    log.info("Ingestion request received", document_id=str(req.document_id))
    result = await _pipeline.run(req)
    if result.status == "failed":
        log.error("Ingestion failed", document_id=str(req.document_id), error=result.error)
    return result
