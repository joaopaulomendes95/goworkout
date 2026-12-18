# Build the application
all: build test

build:
	@echo "Building..."
	@cd backend && go build -o main cmd/app/main.go

# Develop everything with hot reload: database, Go API (air) and SvelteKit (vite).
# Needs a .env in the repo root, see .env.example. Ctrl+C stops all three.
dev:
	@test -f .env || { echo "Missing .env. Run: cp .env.example .env"; exit 1; }
	@if docker compose version >/dev/null 2>&1; then \
		docker compose -f docker-compose.dev.yml up --build; \
	else \
		echo "Falling back to Docker Compose V1"; \
		docker-compose -f docker-compose.dev.yml up --build; \
	fi

# Stop the containers.
dev-down:
	@if docker compose version >/dev/null 2>&1; then \
		docker compose -f docker-compose.dev.yml down; \
	else \
		docker-compose -f docker-compose.dev.yml down; \
	fi

# Test the application (no database needed, the store test skips itself)
test:
	@echo "Testing..."
	@cd backend && go test ./... -v

# Integration tests against the database from `make dev`
itest:
	@echo "Running integration tests..."
	@cd backend && GOWORKOUT_TEST_DB=1 go test ./internal/store -v

# Run every check in one go: formatting, vet, Go tests, frontend tests, types and lint.
# This is what a CI service would run on each push.
check:
	@echo "==> gofmt"
	@cd backend && test -z "$$(gofmt -l .)" || { gofmt -l .; echo "gofmt: the files above need formatting"; exit 1; }
	@echo "==> go vet"
	@cd backend && go vet ./...
	@echo "==> go test"
	@cd backend && go test ./...
	@echo "==> frontend test"
	@npm test --prefix frontend
	@echo "==> frontend types"
	@npm run check --prefix frontend
	@echo "==> frontend lint"
	@npm run lint --prefix frontend
	@echo "==> frontend build"
	@npm run build --prefix frontend
	@echo "All checks passed."

# Rebuild the API on save, without Docker. Run the frontend in a second terminal:
#   npm run dev --prefix frontend
watch:
	@cd backend && air

# Clean the binary from the last build
clean:
	@echo "Cleaning..."
	@rm -f backend/main backend/tmp/main

.PHONY: all build dev dev-down test itest check watch clean
