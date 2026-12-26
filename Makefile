OBSERVABILITY_ON := $(shell sed -n 's/^COMPOSE_PROFILES=.*observability.*/1/p' .env 2>/dev/null)

# Application
run: $(if $(OBSERVABILITY_ON),observability-up)
	go run ./cmd/api

mock:
	mockery --config=.mockery.yaml

# Migrations (using Go wrapper)
migrate-up:
	go run cmd/migrate/main.go up

migrate-down:
	go run cmd/migrate/main.go down

migrate-status:
	go run cmd/migrate/main.go status

migrate-create:
	go run cmd/migrate/main.go create $(NAME)

migrate-reset:
	go run cmd/migrate/main.go reset

migrate-fresh:
	go run cmd/migrate/main.go reset
	go run cmd/migrate/main.go up
	go run cmd/seed/main.go $(or $(SEED),core)

# Seeding
seed:
	go run cmd/seed/main.go core

seed-full:
	go run cmd/seed/main.go full

# Docker
# Targets pull the published images by default; pass build=1 to build from source instead
COMPOSE = docker compose $(if $(build),-f ./docker-compose.yaml -f ./docker-compose.build.yaml)
FETCH = $(if $(build),--build,--pull always)

# make run starts only these when .env turns them on, and Prometheus and Alloy read the API on your host
OBSERVABILITY := prometheus loki alloy grafana
SERVER_PORT_ENV := $(shell sed -n 's/^SERVER_PORT=\([0-9]*\).*/\1/p' .env 2>/dev/null)

docker-up:
	$(COMPOSE) up -d $(FETCH)

# The profile stops the observability services even after .env turns them off
docker-down:
	docker compose --profile observability down

docker-restart:
	docker compose restart

observability-up:
	LOGS_SOURCE=./logs PROMETHEUS_TARGET=host.docker.internal:$(or $(SERVER_PORT_ENV),8080) docker compose up -d $(OBSERVABILITY)

observability-down:
	docker compose down $(OBSERVABILITY)

docker-migrate:
	$(COMPOSE) run --rm $(FETCH) migrate $(or $(type),up)

docker-seed:
	$(COMPOSE) run --rm $(FETCH) --entrypoint seed migrate $(or $(type),core)

# SQLC
sqlc:
	sqlc generate

# Tests
test:
	go test -race -count=1 -tags integration ./...

# cover=<file> writes a coverage profile
test-unit:
	go test -race -count=1 $(if $(cover),-coverpkg=./... -coverprofile=$(cover)) ./...

test-integration:
	go test -race -count=1 -tags integration -run '^TestIntegration' $(if $(cover),-coverpkg=./... -coverprofile=$(cover)) ./...

check-test-names:
	@bad=$$(git grep -l '^//go:build integration' -- '*_test.go' | xargs -r grep -HnE '^func Test' | grep -vE ':func Test(Integration|Main\()'); \
	if [ -n "$$bad" ]; then echo "$$bad"; echo "tests in integration-tagged files must start with TestIntegration"; exit 1; fi

test-coverage:
	go test -race -tags integration -coverpkg=./... -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# Lint
lint:
	golangci-lint run

lint-fix:
	gofmt -w .
	golangci-lint run --fix

tidy:
	go mod tidy
	go mod verify

# Pre push checklist
pre-push:
	@echo "--- Bootstrap ---"
	mockery --config=.mockery.yaml
	@echo "--- App ---"
	@go build ./... && echo "build successful" || (echo "build failed" && exit 1)
	@golangci-lint run && echo "lint successful" || (echo "lint failed" && exit 1)
	@go test -race -count=1 -tags integration ./... && echo "tests successful" || (echo "tests failed" && exit 1)
	@echo ""
	@echo "--- Client ---"
	@cd client && pnpm run build && echo "build successful" || (echo "build failed" && exit 1)
	@cd client && pnpm run format && echo "format successful" || (echo "format failed" && exit 1)
	@cd client && pnpm run lint && echo "lint successful" || (echo "lint failed" && exit 1)