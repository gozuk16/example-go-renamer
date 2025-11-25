.PHONY: test build lint clean fmt vet coverage help

# デフォルトターゲット
.DEFAULT_GOAL := help

# テストを実行
test:
	@echo "Running tests..."
	go test -v -race ./...

# カバレッジ付きテストを実行
coverage:
	@echo "Running tests with coverage..."
	go test -v -race -coverprofile=coverage.out -covermode=atomic ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated: coverage.html"

# ビルド
build:
	@echo "Building..."
	go build -v ./...

# コードフォーマット
fmt:
	@echo "Formatting code..."
	go fmt ./...

# 静的解析
vet:
	@echo "Running go vet..."
	go vet ./...

# リント(golangci-lintが必要)
lint:
	@echo "Running linter..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		echo "golangci-lint is not installed. Skipping..."; \
		echo "Install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"; \
	fi

# クリーンアップ
clean:
	@echo "Cleaning up..."
	go clean
	rm -f coverage.out coverage.html

# すべてのチェックを実行
check: fmt vet lint test
	@echo "All checks passed!"

# ヘルプ
help:
	@echo "Available targets:"
	@echo "  make test      - Run tests"
	@echo "  make coverage  - Run tests with coverage report"
	@echo "  make build     - Build the project"
	@echo "  make fmt       - Format code"
	@echo "  make vet       - Run go vet"
	@echo "  make lint      - Run linter (requires golangci-lint)"
	@echo "  make clean     - Clean build artifacts"
	@echo "  make check     - Run all checks (fmt, vet, lint, test)"
	@echo "  make help      - Show this help message"
