.PHONY: db-up db-down migrate-up migrate-down run-api test-api

# データベースの接続情報
DB_URL := "postgres://gmc_user:gmc_password@localhost:5432/gmc_db?sslmode=disable"

db-up:
	docker-compose up -d postgres

db-down:
	docker-compose stop postgres

migrate-up:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest -path servers/api/migrations -database $(DB_URL) up

migrate-down:
	go run -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest -path servers/api/migrations -database $(DB_URL) down

run-api:
	cd servers/api && go run main.go

test-api:
	cd servers/api && go test -v ./...
