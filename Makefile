.PHONY: build test lint dev web up down logs smoke

build:
	cd web && npm ci && npm run build
	go build -o bin/gograbtask ./cmd/server

test:
	go test ./...
	cd web && npm ci && npm run lint

lint:
	go vet ./...
	cd web && npm run lint

dev:
	go run ./cmd/server

web:
	cd web && npm run dev

up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f app

smoke:
	./scripts/smoke.sh
