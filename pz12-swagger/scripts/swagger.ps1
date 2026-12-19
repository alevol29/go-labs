# Генерация документации (после изменения аннотаций)
go install github.com/swaggo/swag/cmd/swag@latest
swag init -g cmd/api/main.go -o docs --parseInternal

# Запуск
go run ./cmd/api
# Swagger UI: http://localhost:8080/docs/index.html
