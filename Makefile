# Сборка утилиты
build:
	@go build -o unix_cut_lite cmd/main.go

# Тестирование
test:
	@go test -v ./internal/usecase

test-cover:
	@go test -v -covermode=atomic -coverprofile=coverage.out ./internal/usecase

# Качество кода
fmt:
	@go fmt ./...

vet:
	@go vet ./...

lint:
	@golangci-lint run

# Справка
help:
	@echo "Unix Cut Lite - Available commands:"
	@echo ""
	@echo "Build command:"
	@echo "  build         - Build binary for current OS"
	@echo ""
	@echo "Run commands:"
	@echo "  cut           - Cut fields from text"
	@echo "                  FLAGS='-f 1,3 -d \",\"' INPUT_FILE='data.csv'"
	@echo "                  FLAGS='-f 2-4' INPUT_TEXT='a,b,c,d,e'"
	@echo "                  If INPUT_FILE empty, uses INPUT_TEXT"
	@echo "                  If FLAGS empty, uses default (tab delimiter)"
	@echo ""
	@echo "Test commands:"
	@echo "  test          - Run all tests"
	@echo "  test-cover    - Run tests with coverage"
	@echo ""
	@echo "Code quality:"
	@echo "  fmt           - Format code"
	@echo "  vet           - Run go vet"
	@echo "  lint          - Run golangci-lint"

.PHONY: build cut test test-cover help fmt vet lint