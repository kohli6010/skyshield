.PHONY: help run run-api run-event test test-integration fmt vet tidy

help:
	@echo "SkyShield Makefile targets:"
	@echo "  make run-event         Start the event worker & CSV writer (cmd/event)"
	@echo "  make run-api           Enqueue claim assessment events to Redis (cmd/api)"
	@echo "  make run               Alias for make run-api"
	@echo "  make test              Run offline unit tests"
	@echo "  make test-integration  Run OpenRouter & Redis integration tests (loads .env)"
	@echo "  make fmt               Format all Go packages"
	@echo "  make vet               Run go vet on all packages"
	@echo "  make tidy              Tidy Go module dependencies"

run: run-api

run-api:
	go run ./cmd/api

run-event:
	go run ./cmd/event

test:
	go test -race -v -count=1 ./...

test-integration:
	@if [ -f .env ]; then set -a; . ./.env; set +a; fi; \
	go test -v -count=1 -tags=integration -run _Integration ./...

fmt:
	go fmt ./...

vet:
	go vet ./...

tidy:
	go mod tidy
