APP := dhi

.PHONY: dev build test fmt tidy migrate-up seed

dev:
	go run ./cmd/cms

build:
	go build -o bin/$(APP) ./cmd/cms

test:
	go test ./...

fmt:
	go fmt ./...

tidy:
	go mod tidy

migrate-up:
	go run ./cmd/cms -migrate-only

seed:
	go run ./cmd/cms -seed-demo
