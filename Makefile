# Untuk Linux/macOS/Git Bash. Pengguna PowerShell: pakai .\scripts\dev.ps1 <task>
-include .env
export

MIG = migrate -path db/migrations -database "$(DATABASE_URL)"
PSQL = psql "$(DATABASE_URL)" -v ON_ERROR_STOP=1

.PHONY: help up down migrate-up migrate-down seed demo db-test sqlc fmt vet test run

help:
	@echo "Target: up down migrate-up migrate-down seed demo db-test sqlc fmt vet test run"

up:
	docker compose up -d db
down:
	docker compose down
migrate-up:
	$(MIG) up
migrate-down:
	$(MIG) down 1
seed:
	$(PSQL) -f db/seeds/seed.sql
demo:
	$(PSQL) -f db/seeds/demo_data.sql
db-test:
	$(PSQL) -f db/tests/constraints_test.sql
sqlc:
	sqlc generate
fmt:
	gofmt -l -w .
vet:
	go vet ./...
test:
	go test ./...
run:
	go run ./cmd/api
