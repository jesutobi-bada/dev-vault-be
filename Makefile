.PHONY: build run dev test clean migrate-up migrate-down generate

dev:
	air -c air.toml

generate:
	sqlc generate

BINARY_NAME=dev-vault-api

build:
	go build -o bin/$(BINARY_NAME) cmd/api/main.go

run:
	go run cmd/api/main.go

test:
	go test -v ./...

clean:
	go clean
	rm -rf bin/

# Database connection string from environment or .env
DB_URL=$(DATABASE_URL)

migrate-up:
	goose -dir internal/auth/migrations postgres "$(DB_URL)" up
	goose -dir internal/links/migrations postgres "$(DB_URL)" up
	goose -dir internal/tags/migrations postgres "$(DB_URL)" up
	goose -dir internal/scrapbook/migrations postgres "$(DB_URL)" up

migrate-down:
	goose -dir internal/auth/migrations postgres "$(DB_URL)" down
	goose -dir internal/links/migrations postgres "$(DB_URL)" down
	goose -dir internal/tags/migrations postgres "$(DB_URL)" down
	goose -dir internal/scrapbook/migrations postgres "$(DB_URL)" down
