.PHONY: dev docker-up docker-down migrate build test lint

# ── Local dev ─────────────────────────────────────────────────────────────────

dev:
	@echo "Starting backend (air hot-reload) + frontend (vite dev)..."
	@air -c .air.toml &
	@cd frontend && npm run dev

build:
	go build -o bin/gocloud ./cmd/server
	cd frontend && npm run build

test:
	go test ./...

lint:
	golangci-lint run ./...

# ── Docker ───────────────────────────────────────────────────────────────────

docker-up:
	docker compose up -d --build

docker-down:
	docker compose down

docker-logs:
	docker compose logs -f app

# ── Database ─────────────────────────────────────────────────────────────────

migrate-up:
	migrate -path ./migrations -database "$(POSTGRES_DSN)" up

migrate-down:
	migrate -path ./migrations -database "$(POSTGRES_DSN)" down

migrate-create:
	@read -p "Migration name: " name; \
	migrate create -ext sql -dir ./migrations -seq $$name

# ── Frontend ─────────────────────────────────────────────────────────────────

frontend-install:
	cd frontend && npm install

frontend-build:
	cd frontend && npm run build
