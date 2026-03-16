.PHONY: dev-backend dev-frontend dev-extension db-up db-down db-migrate demo-seed sqlc build-backend build-frontend build-extension

# Database
db-up:
	docker compose up -d postgres

db-down:
	docker compose down

db-migrate:
	cd backend && goose -dir internal/database/migrations postgres "$$DATABASE_URL" up

demo-seed:
	cd backend && go run ./cmd/demo-seed

# Code generation
sqlc:
	cd backend && sqlc generate

# Development
dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

dev-extension:
	cd extension && npm run watch

# Build
build-backend:
	cd backend && go build -o ../bin/server ./cmd/server

build-frontend:
	cd frontend && npm run build

build-extension:
	cd extension && npm run build
