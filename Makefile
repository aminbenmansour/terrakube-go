SHELL := /bin/bash

GO       ?= go
PODMAN   ?= podman
BIN_DIR  := bin
MODULE   := github.com/aminbenmansour/terrakube-go

IMAGE_SERVICE := $(or $(SERVICE),api)
DOCKERFILE := $(if $(filter executor,$(IMAGE_SERVICE)),deploy/docker/executor.Dockerfile,deploy/docker/Dockerfile)

VERSION  ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
DATE     ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)

LDFLAGS := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)

.PHONY: help all build api executor registry migrate backup test test-race vet fmt lint tidy clean check secret-scan \
	services-up services-down services-status services-wipe run-api run-executor run-registry \
	db-migrate docker-build tools generate smoke state-smoke tfe-smoke executor-e2e ui-e2e tofu-state-conformance

help: ## Show this help
	@grep -hE '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

all: build ## Build every binary

build: api executor registry migrate backup rotatekeys ## Build every binary

api: ## Build the API server
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/terrakube-api ./cmd/api

executor: ## Build the executor
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/terrakube-executor ./cmd/executor

registry: ## Build the registry
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/terrakube-registry ./cmd/registry

migrate: ## Build the migration command
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/terrakube-migrate ./cmd/migrate

backup: ## Build the import/export command
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/terrakube-backup ./cmd/backup

rotatekeys: ## Build the secret key rotation command
	@mkdir -p $(BIN_DIR)
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/terrakube-rotatekeys ./cmd/rotatekeys

test: ## Run the unit tests
	$(GO) test ./...

test-race: ## Run the unit tests with the race detector
	$(GO) test -race ./...

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format the source tree
	gofmt -l -w .

lint: ## Run golangci-lint when installed
	@command -v golangci-lint >/dev/null || { echo "golangci-lint is not installed"; exit 1; }
	golangci-lint run

tidy: ## Tidy go.mod/go.sum
	$(GO) mod tidy

check: fmt vet test ## Format, vet and test

clean: ## Remove build artifacts and local state
	rm -rf $(BIN_DIR) .data

services-up: ## Start Postgres, Redis and MinIO with podman
	./scripts/dev-services.sh up

services-down: ## Stop the development services (keeps volumes)
	./scripts/dev-services.sh down

services-status: ## Show development service status
	./scripts/dev-services.sh status

services-wipe: ## Stop the development services and delete their volumes
	./scripts/dev-services.sh wipe

run-api: ## Run the API server from source
	$(GO) run ./cmd/api

run-executor: ## Run the executor from source
	$(GO) run ./cmd/executor

run-registry: ## Run the registry from source
	$(GO) run ./cmd/registry

db-migrate: ## Apply database migrations
	$(GO) run ./cmd/migrate

rotate-keys: ## Re-encrypt secrets under the active key (DRY_RUN=1 to preview)
	$(GO) run ./cmd/rotatekeys $(if $(DRY_RUN),-dry-run,)

docker-build: ## Build the container image (SERVICE=api|executor|registry|migrate)
	$(PODMAN) build --build-arg SERVICE=$(IMAGE_SERVICE) -t terrakube-$(IMAGE_SERVICE):$(VERSION) -f $(DOCKERFILE) .

tools: ## Install code generation tools
	$(GO) install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1
	$(GO) install github.com/99designs/gqlgen@v0.17.98
	$(GO) install golang.org/x/vuln/cmd/govulncheck@v1.10.0

generate: ## Regenerate sqlc code
	sqlc generate

generate-graphql: ## Regenerate the GraphQL server from internal/graphql/schema.graphqls
	gqlgen generate

vuln: ## Scan dependencies for known vulnerabilities
	govulncheck ./...

secret-scan: ## Scan the working tree for committed secrets
	go run github.com/zricethezav/gitleaks/v8@v8.28.0 detect --no-git --source . --redact --exit-code 1 --config .gitleaks.toml

smoke: ## Run the management API smoke test against a running server
	./scripts/smoke.sh

load-test: ## Load test the UI fan-out and CLI paths against a running server
	./scripts/load-test.sh

provider-acceptance: ## Run the upstream Terraform provider against a running server
	./scripts/provider-acceptance.sh

state-smoke: ## Run the state backend smoke test against a running server
	./scripts/state-smoke.sh

tfe-smoke: ## Run the TFE v2 API smoke test against a running server
	./scripts/tfe-smoke.sh

executor-e2e: ## Run a real OpenTofu plan/apply through the executor
	./scripts/executor-e2e.sh

ui-e2e: ## Run the browser journey against an upstream UI build (TERRAKUBE_E2E_UI_DIR)
	./scripts/ui-e2e.sh

tofu-state-conformance: ## Run the OpenTofu HTTP backend conformance test
	./scripts/tofu-state-conformance.sh
