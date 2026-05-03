# TenantIQ AI Platform

Production-shaped AI tenant support and knowledge intelligence platform with a Go API gateway, Python AI service, PostgreSQL, Redis, Qdrant, and Next.js frontend.

## Architecture

- `backend`: Gin API gateway for auth, routing, uploads, chat streaming proxy, analytics, health, structured logs, and metrics.
- `ai-service`: FastAPI service for ingestion, embeddings, retrieval, reranking, RAG generation, memory, evaluation, and AI observability.
- `frontend`: Next.js TypeScript UI for chat, citations, document uploads, admin metrics, and analytics.
- `infrastructure`: Dockerfiles, Nginx config, and Prometheus scrape config.

## Run Locally

```bash
cp .env.example .env
docker compose up --build
```

Services:

- Frontend: http://localhost:3000
- Go API: http://localhost:18080
- AI service: http://localhost:18000
- Qdrant: http://localhost:6333/dashboard
- PostgreSQL: localhost:15432
- Redis: localhost:6380

## Core APIs

### Authentication

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `POST /api/v1/auth/refresh`

### Documents

- `POST /api/v1/documents/upload`
- `GET /api/v1/documents/:id/ingestion`

### Chat and Retrieval

- `POST /api/v1/chat`
- `POST /api/v1/chat/stream`
- `POST /api/v1/retrieval/query`

### Admin and Health

- `GET /api/v1/analytics/summary`
- `GET /health/live`
- `GET /health/ready`
- `GET /metrics`

## Development Notes

The initial implementation is intentionally modular. The AI service uses FastAPI background tasks for ingestion and Redis for job status; the interface can later move to a queue worker without changing gateway routes. Qdrant payloads include tenant IDs, document IDs, chunk IDs, source names, and tags so retrieval is tenant-isolated by design.
