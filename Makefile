.PHONY: install dev-backend dev-frontend build test

install:
	cd frontend && npm install
	cd backend && go mod download

dev-backend:
	cd backend && go run ./cmd/server

dev-frontend:
	cd frontend && npm run dev

build:
	cd frontend && npm run build
	cd backend && go build -o ../railway-chat-platform ./cmd/server

test:
	cd frontend && npm run type-check
	cd backend && go test ./...
