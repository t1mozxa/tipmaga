.PHONY: run swagger tidy

run:
	go run ./cmd/api

swagger:
	swag init -g cmd/api/main.go -o docs --parseInternal --parseDependency

tidy:
	go mod tidy