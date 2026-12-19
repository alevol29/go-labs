.PHONY: run build swagger

run:
	go run ./cmd/api

build:
	go build -o bin/notes-api.exe ./cmd/api

swagger:
	swag init -g cmd/api/main.go -o docs --parseInternal
