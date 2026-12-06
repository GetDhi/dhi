APP := dhi

.PHONY: dev build test fmt tidy migrate-up seed db-up db-down db-logs db-reset

dev:
	go run ./cmd/cms

db-up:
	docker compose up -d postgres

db-down:
	docker compose stop postgres

db-logs:
	docker compose logs -f postgres

db-reset:
	@printf 'Delete all local Docker Postgres data and reseed? Type yes: '; \
	read -r answer; \
	if [ "$$answer" != "yes" ]; then echo 'Reset cancelled.'; exit 1; fi
	docker compose down --volumes
	docker compose up -d postgres
	@attempt=0; until docker compose exec -T postgres pg_isready -h postgres -U postgres -d dhi >/dev/null 2>&1; do \
		attempt=$$((attempt + 1)); \
		if [ "$$attempt" -ge 60 ]; then echo 'Postgres did not become ready within 60 seconds.'; exit 1; fi; \
		sleep 1; \
	done
	DHI_DATABASE_URL='postgres://postgres:postgres@localhost:5432/dhi?sslmode=disable' $(MAKE) seed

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
