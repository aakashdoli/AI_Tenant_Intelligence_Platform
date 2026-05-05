# TenantIQ AI Platform

Production-shaped AI tenant support and knowledge intelligence platform with a Go API gateway, Python AI service, PostgreSQL, Redis, Qdrant, and Next.js frontend.

## Screenshots

### Chat Interface
![TenantIQ Chat UI](docs/screenshots/tenantiq-chat-ui.png)

### Qdrant Vector Store — `tenantiq_docs` Collection
![Qdrant Collections Dashboard](docs/screenshots/qdrant-collections.png)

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

---

## Azure Deployment

TenantIQ can also be deployed to Microsoft Azure using Terraform. All Azure infrastructure is defined in `infra/terraform/azure/`.

### Prerequisites

- Azure CLI (`az`) configured with appropriate permissions
- Terraform >= 1.5.0
- Docker (for building images)
- An existing Azure Storage Account for Terraform remote state (`tenantiq-tfstate-rg` / `tenantiqtfstate`)

### Deploy

```bash
cd infra/terraform/azure
terraform init
terraform apply \
  -var="db_admin_password=<your_db_password>" \
  -var="jwt_secret=<your_jwt_secret>" \
  -var="openai_api_key=<your_openai_key>" \
  -var="qdrant_url=<your_qdrant_url>"
```

### Architecture

```
Internet
   │
   ▼
Azure Container Apps (backend – Go)  ──► Azure PostgreSQL Flexible Server
        │                            ──► Azure Cache for Redis
        │                            ──► Azure Blob Storage (documents)
        └──► Azure Container Apps (ai-service – Python)
                    └──► Qdrant Cloud
```

### Azure Services Used

| Service                           | Purpose                                        |
|-----------------------------------|------------------------------------------------|
| Azure Container Apps              | Serverless container orchestration             |
| Azure Container Registry (ACR)    | Private Docker image registry                  |
| Azure PostgreSQL Flexible Server  | Managed relational database (PostgreSQL 15)    |
| Azure Cache for Redis             | Session cache and conversation memory          |
| Azure Blob Storage                | Document and file storage                      |
| Application Insights              | Distributed tracing and performance monitoring |
| Log Analytics Workspace           | Centralised log aggregation (30-day retention) |
| Azure Virtual Network             | Isolated network with app and db subnets       |

### CI/CD Pipeline (Azure)

The `.github/workflows/deploy-azure.yml` pipeline runs automatically on every push to `main`:

1. **test** – Spins up the full Docker Compose stack and validates `/health` returns HTTP 200.
2. **build-and-push** – Builds backend and ai-service images using Docker Buildx and pushes them to ACR tagged with the commit SHA.
3. **deploy** – Runs `terraform init` and `terraform apply` in `infra/terraform/azure/`, passing image URIs as `TF_VAR` variables, then prints deployed Container App URLs.

#### Required GitHub Secrets

| Secret                       | Description                                  |
|------------------------------|----------------------------------------------|
| `AZURE_CLIENT_ID`            | Service principal application (client) ID    |
| `AZURE_CLIENT_SECRET`        | Service principal client secret              |
| `AZURE_TENANT_ID`            | Azure Active Directory tenant ID             |
| `AZURE_SUBSCRIPTION_ID`      | Target Azure subscription ID                 |
| `TF_VAR_db_admin_password`   | PostgreSQL Flexible Server admin password    |
| `TF_VAR_jwt_secret`          | JWT signing secret for the backend service   |
| `TF_VAR_openai_api_key`      | OpenAI API key for the AI service            |

#### Required GitHub Variables (non-secret)

| Variable      | Description                  |
|---------------|------------------------------|
| `QDRANT_URL`  | Qdrant Cloud cluster URL     |

---

## Extensions

Four production extensions were added on top of the base platform.

### RDS Query Logging

Every RAG query is persisted to a `query_logs` table in the existing RDS PostgreSQL instance (`tenantiq-db`).

- Table columns: `id`, `query_text`, `retrieved_chunks`, `latency_ms`, `tokens_used`, `cost_usd`, `timestamp`
- The table is created automatically on service startup via SQLAlchemy `create_all`.
- DB credentials are stored in **AWS Secrets Manager** (`tenantiq/rds/credentials`) and injected into the ECS task at runtime. The ECS task execution role has `secretsmanager:GetSecretValue` permission.
- New endpoint: `GET /api/v1/query-logs?limit=50` — returns recent log rows (newest first). Requires Cognito JWT.

### Cognito Authentication

A Cognito User Pool (`tenant-rag-users`) protects the AI service endpoints.

- Terraform resources: `aws_cognito_user_pool`, `aws_cognito_user_pool_client` (no secret, for API use), `aws_cognito_user_pool_domain`.
- Protected endpoints (require `Authorization: Bearer <token>`): `POST /api/v1/chat`, `POST /api/v1/ingest`, `GET /api/v1/query-logs`
- Public endpoints (no auth): `GET /api/v1/health`, `GET /metrics`, `GET /api/v1/metrics/info`
- JWT verification uses `python-jose` and validates against the Cognito JWKS endpoint. JWKS response is cached in process memory.
- Terraform outputs: `cognito_user_pool_id`, `cognito_client_id`, `cognito_domain`.
- Required env vars: `COGNITO_USER_POOL_ID`, `COGNITO_CLIENT_ID`, `COGNITO_REGION`

### Langfuse Observability

Every RAG query is traced in [Langfuse](https://langfuse.com) with a structured span hierarchy.

- Trace name: `rag-query`
- Spans: `document-retrieval` (latency, chunks retrieved), `llm-generation` (latency, tokens, model), `ragas-evaluation`
- Trace metadata: total latency, tokens used, estimated cost in USD
- The `/api/v1/metrics/info` endpoint returns `{"observability": "langfuse", ...}` to signal the tracing backend.
- Required env vars: `LANGFUSE_PUBLIC_KEY`, `LANGFUSE_SECRET_KEY`, `LANGFUSE_HOST` (default: `https://cloud.langfuse.com`)

### GitLab CI/CD

`.gitlab-ci.yml` mirrors the GitHub Actions pipeline with native GitLab syntax.

| Stage    | What it does                                                  |
|----------|---------------------------------------------------------------|
| `lint`   | Runs `flake8` on `ai-service/`                               |
| `test`   | Spins up `docker compose` and health-checks `/api/v1/health` |
| `build`  | Builds and pushes backend + ai-service images to ECR         |
| `deploy` | `terraform apply`, forces new ECS deployments, waits stable  |

`build` and `deploy` only run on the `main` branch.

Required GitLab CI/CD variables: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, `AWS_DEFAULT_REGION`, `AWS_ACCOUNT_ID`, plus all `TF_VAR_*` equivalents of the GitHub secrets listed above.
