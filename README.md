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

## AWS Deployment

TenantIQ can be deployed to AWS using Terraform. All infrastructure is defined in `infra/terraform/`.

### Prerequisites

- AWS CLI configured with appropriate permissions
- Terraform >= 1.5.0
- Docker (for building images)

### Deploy

```bash
cd infra/terraform
terraform init
terraform apply \
  -var="db_password=<your_db_password>" \
  -var="jwt_secret=<your_jwt_secret>" \
  -var="openai_api_key=<your_openai_key>" \
  -var="qdrant_url=<your_qdrant_url>" \
  -var="redis_url=<your_redis_url>"
```

### Architecture

```
Internet
   │
   ▼
ECS Fargate (backend – Go)
   ├──► RDS PostgreSQL (tenantiq-db)
   ├──► Redis
   ├──► S3 (document storage – tenantiq-documents)
   └──► ECS Fargate (ai-service – Python)
              └──► Qdrant Cloud
```

### AWS Services Used

| Service      | Purpose                                      |
|--------------|----------------------------------------------|
| ECS          | Container orchestration                      |
| Fargate      | Serverless compute for containers            |
| ECR          | Private Docker image registry                |
| RDS          | Managed PostgreSQL database                  |
| S3           | Document and file storage                    |
| CloudWatch   | Centralised logs (14-day retention)          |
| IAM          | Task execution roles and S3 access policies  |
| VPC          | Isolated network with public/private subnets |

### CI/CD Pipeline

The `.github/workflows/deploy.yml` pipeline runs automatically on every push to `main`:

1. **test** – Spins up the full Docker Compose stack and validates `/health`.
2. **build-and-push** – Builds backend and ai-service images and pushes them to ECR tagged with the commit SHA.
3. **deploy** – Runs `terraform apply` to reconcile infrastructure, then forces a new ECS deployment for both services.

#### Required GitHub Secrets

| Secret                   | Description                            |
|--------------------------|----------------------------------------|
| `AWS_ACCESS_KEY_ID`      | AWS IAM access key                     |
| `AWS_SECRET_ACCESS_KEY`  | AWS IAM secret key                     |
| `TF_VAR_db_password`     | RDS PostgreSQL password                |
| `TF_VAR_jwt_secret`      | JWT signing secret                     |
| `TF_VAR_openai_api_key`  | OpenAI API key                         |

#### Required GitHub Variables (non-secret)

| Variable      | Description           |
|---------------|-----------------------|
| `QDRANT_URL`  | Qdrant Cloud URL      |
| `REDIS_URL`   | Redis connection URL  |
