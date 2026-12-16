.PHONY: generate run test lint check-contract

generate:
	go tool oapi-codegen -config api/oapi-codegen.yaml api/openapi.yaml
	bun x --bun openapi-typescript api/openapi.yaml -o api/generated/types.d.ts

run:
	go run ./cmd/server

test:
	go test ./...

lint:
	golangci-lint run

check-contract:
	./scripts/contract-check.sh
