# ============================================================
# AITU SuperApp — Makefile
# ============================================================

SHELL := /bin/bash
.DEFAULT_GOAL := help

SERVICES := education admin community
COMPOSE  := docker compose
COMPOSE_FILES := -f docker-compose.yml -f docker-compose.observability.yml

# ------------------------------------------------------------
# Help
# ------------------------------------------------------------
.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"; printf "\n\033[1mAITU SuperApp — make targets\033[0m\n\n"} \
	/^[a-zA-Z_0-9-]+:.*?##/ {printf "  \033[36m%-22s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ------------------------------------------------------------
# Build & run
# ------------------------------------------------------------
.PHONY: run
run: docker-up ## Alias for docker-up

.PHONY: docker-up
docker-up: ## Start full stack (core + observability)
	$(COMPOSE) $(COMPOSE_FILES) up -d --build

.PHONY: docker-up-core
docker-up-core: ## Start only core services (no Grafana stack)
	$(COMPOSE) -f docker-compose.yml up -d --build

.PHONY: docker-down
docker-down: ## Stop the whole stack
	$(COMPOSE) $(COMPOSE_FILES) down -v

.PHONY: docker-logs
docker-logs: ## Tail logs from all services
	$(COMPOSE) $(COMPOSE_FILES) logs -f --tail=100

# ------------------------------------------------------------
# Codegen
# ------------------------------------------------------------
.PHONY: proto-gen
proto-gen: ## Regenerate protobuf with buf
	buf generate

.PHONY: sqlc-gen
sqlc-gen: ## Regenerate sqlc for all services
	@for s in $(SERVICES); do \
		echo "==> sqlc generate for $$s"; \
		(cd services/$$s && sqlc generate); \
	done

.PHONY: mock-gen
mock-gen: ## Regenerate mocks for all services
	@for s in $(SERVICES); do \
		echo "==> mockery for $$s"; \
		(cd services/$$s && mockery --all --keeptree --output ./internal/mocks); \
	done

# ------------------------------------------------------------
# Migrations (golang-migrate)
# ------------------------------------------------------------
EDU_DSN ?= postgres://postgres:postgres@localhost:5433/education_db?sslmode=disable
ADM_DSN ?= postgres://postgres:postgres@localhost:5434/admin_db?sslmode=disable
COM_DSN ?= postgres://postgres:postgres@localhost:5435/community_db?sslmode=disable

.PHONY: migrate-up
migrate-up: ## Run migrations up for all services
	migrate -path services/education/migrations -database "$(EDU_DSN)" up
	migrate -path services/admin/migrations     -database "$(ADM_DSN)" up
	migrate -path services/community/migrations -database "$(COM_DSN)" up

.PHONY: migrate-down
migrate-down: ## Roll back the last migration for all services
	migrate -path services/education/migrations -database "$(EDU_DSN)" down 1
	migrate -path services/admin/migrations     -database "$(ADM_DSN)" down 1
	migrate -path services/community/migrations -database "$(COM_DSN)" down 1

.PHONY: migrate-create
migrate-create: ## Create a new migration: make migrate-create svc=education name=add_xxx
	@test -n "$(svc)" || (echo "svc=education|admin|community required" && exit 1)
	@test -n "$(name)" || (echo "name=... required" && exit 1)
	migrate create -ext sql -dir services/$(svc)/migrations -seq $(name)

# ------------------------------------------------------------
# Quality
# ------------------------------------------------------------
.PHONY: lint
lint: ## Run golangci-lint
	golangci-lint run ./...

.PHONY: vet
vet: ## go vet
	go vet ./...

.PHONY: fmt
fmt: ## gofmt
	gofmt -s -w .

# ------------------------------------------------------------
# Testing
# ------------------------------------------------------------
.PHONY: test
test: test-unit test-integration ## Run all tests

.PHONY: test-unit
test-unit: ## Run unit tests
	go test -race -count=1 -short ./...

.PHONY: test-integration
test-integration: ## Run integration tests (requires Docker)
	go test -race -count=1 -tags=integration ./tests/... ./services/.../tests/integration/...

.PHONY: test-coverage
test-coverage: ## Generate HTML coverage report
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Open coverage.html in your browser"

# ------------------------------------------------------------
# Kubernetes
# ------------------------------------------------------------
.PHONY: k8s-apply
k8s-apply: ## Apply all k8s manifests
	kubectl apply -f k8s/namespace.yaml
	kubectl apply -f k8s/

.PHONY: k8s-delete
k8s-delete: ## Delete all k8s resources
	kubectl delete -f k8s/ --ignore-not-found

# ------------------------------------------------------------
# Frontend
# ------------------------------------------------------------
.PHONY: frontend-dev
frontend-dev: ## Run frontend dev server
	cd frontend && npm install && npm run dev

.PHONY: frontend-build
frontend-build: ## Build frontend
	cd frontend && npm install && npm run build
