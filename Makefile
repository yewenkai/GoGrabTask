.PHONY: build test lint check dev dev-infra web up down logs smoke

build:
	./scripts/build-source.sh

test:
	go test ./...
	cd web && npm ci && npm run lint

lint:
	go vet ./...
	cd web && npm run lint

check:
	go test -race ./...
	go vet ./...
	cd web && npm ci && npm run lint && npm run build
	sh -n scripts/build-source.sh scripts/smoke.sh

dev:
	go run ./cmd/server

dev-infra:
	docker compose -f compose.yaml -f compose.dev.yaml up -d postgres redis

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
