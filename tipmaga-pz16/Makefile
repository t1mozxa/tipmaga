.PHONY: up down test test-tc run

up:
	docker compose up -d

down:
	docker compose down -v

test:
	DB_DSN="postgres://test:test@localhost:54321/notes_test?sslmode=disable" go test -v ./integration/...

test-tc:
	go test -v -tags tc ./integration/...

run:
	go run ./cmd/api