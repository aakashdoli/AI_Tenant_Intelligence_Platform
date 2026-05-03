.PHONY: all up down build clean logs backend ai-service frontend migrate test lint help

COMPOSE := docker compose
GO := go
PYTHON := python3

help: ## Show this help
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ──────────────────────────────────────────────────────────────
# Infrastructure
# ──────────────────────────────────────────────────────────────

up: ## Start all services
	@cp -n .env.example .env 2>/dev/null || true
	$(COMPOSE) up -d
	@echo "✓ All services started"
	@echo "  Backend:    http://localhost:8080"
	@echo "  AI Service: http://localhost:8000"
	@echo "  Frontend:   http://localhost:3000"
	@echo "  Nginx:      http://localhost"

up-infra: ## Start only infrastructure (postgres, redis, qdrant)
	$(COMPOSE) up -d postgres redis qdrant
	@echo "✓ Infrastructure started"

down: ## Stop all services
	$(COMPOSE) down

down-clean: ## Stop all services and remove volumes
	$(COMPOSE) down -v
	@echo "✓ All services and volumes removed"

build: ## Build all Docker images
	$(COMPOSE) build

build-backend: ## Build Go API backend image
	$(COMPOSE) build backend

build-ai: ## Build Python AI service image
	$(COMPOSE) build ai-service

build-frontend: ## Build Next.js frontend image
	$(COMPOSE) build frontend

logs: ## Follow logs for all services
	$(COMPOSE) logs -f

logs-backend: ## Follow backend logs
	$(COMPOSE) logs -f backend

logs-ai: ## Follow AI service logs
	$(COMPOSE) logs -f ai-service

ps: ## Show running services
	$(COMPOSE) ps

restart: ## Restart all services
	$(COMPOSE) restart

# ──────────────────────────────────────────────────────────────
# Development
# ──────────────────────────────────────────────────────────────

dev-backend: ## Run Go backend in development mode
	cd backend && GIN_MODE=debug $(GO) run ./cmd/server

dev-ai: ## Run Python AI service in development mode
	cd ai-service && uvicorn main:app --reload --host 0.0.0.0 --port 8000

dev-frontend: ## Run Next.js frontend in development mode
	cd frontend && npm run dev

# ──────────────────────────────────────────────────────────────
# Go Backend
# ──────────────────────────────────────────────────────────────

backend-deps: ## Download Go dependencies
	cd backend && $(GO) mod download && $(GO) mod tidy

backend-build: ## Build Go binary
	cd backend && CGO_ENABLED=0 $(GO) build -ldflags="-s -w" -o bin/server ./cmd/server

backend-test: ## Run Go tests
	cd backend && $(GO) test -v -race -cover ./...

backend-lint: ## Run Go linter
	cd backend && golangci-lint run ./...

# ──────────────────────────────────────────────────────────────
# Python AI Service
# ──────────────────────────────────────────────────────────────

ai-deps: ## Install Python dependencies
	cd ai-service && pip install -r requirements.txt

ai-test: ## Run Python tests
	cd ai-service && pytest tests/ -v

ai-lint: ## Run Python linter
	cd ai-service && ruff check . && mypy .

# ──────────────────────────────────────────────────────────────
# Frontend
# ──────────────────────────────────────────────────────────────

frontend-deps: ## Install Node.js dependencies
	cd frontend && npm install

frontend-build: ## Build Next.js for production
	cd frontend && npm run build

frontend-lint: ## Lint frontend code
	cd frontend && npm run lint

# ──────────────────────────────────────────────────────────────
# Database
# ──────────────────────────────────────────────────────────────

db-shell: ## Open PostgreSQL shell
	$(COMPOSE) exec postgres psql -U ${POSTGRES_USER:-tenantiq} -d ${POSTGRES_DB:-tenantiq}

redis-shell: ## Open Redis CLI
	$(COMPOSE) exec redis redis-cli -a ${REDIS_PASSWORD:-redis_secret}

db-backup: ## Backup PostgreSQL database
	$(COMPOSE) exec postgres pg_dump -U ${POSTGRES_USER:-tenantiq} ${POSTGRES_DB:-tenantiq} > backup_$(shell date +%Y%m%d_%H%M%S).sql
	@echo "✓ Backup created"

# ──────────────────────────────────────────────────────────────
# Utilities
# ──────────────────────────────────────────────────────────────

setup: ## Initial project setup
	cp -n .env.example .env
	$(MAKE) frontend-deps
	$(MAKE) backend-deps
	@echo "✓ Project setup complete. Edit .env with your configuration."

clean: ## Remove generated artifacts
	rm -rf backend/bin
	rm -rf frontend/.next
	rm -rf frontend/node_modules
	find . -name "*.pyc" -delete
	find . -name "__pycache__" -type d -exec rm -rf {} + 2>/dev/null || true
