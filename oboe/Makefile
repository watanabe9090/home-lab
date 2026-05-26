.PHONY: build dev test docker-up docker-down docker-build docs

BIN := ./bin/server

## Build
build:
	go build -ldflags="-s -w" -o $(BIN) ./cmd/api

## Dev
dev:
	air

test:
	go test ./...

## Docker
docker-up:
	docker compose up --build

docker-down:
	docker compose down

docker-build:
	docker compose build

## Docs
docs:
	npx --yes serve docs
