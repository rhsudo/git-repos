.DEFAULT_GOAL := help
.PHONY: build test coverage clean help

build: ## Build the git-repos binary
	@go build -o $(PWD)/bin/git-repos . && which git-repos

test: ## Run tests
	@go test -v ./...

coverage: ## Run tests and generate coverage report
	@go test -v -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o cover.html
	@if ! command -v live-server &> /dev/null; then \
		echo "Error: live-server is not installed."; \
		echo ""; \
		echo "To install live-server, run:"; \
		echo "  npm install -g live-server"; \
		echo "or with Bun:"; \
		echo "  bun add -g live-server"; \
		exit 1; \
	fi

coverage-web: coverage ## Open coverage report in web browser
	@live-server cover.html

clean: ## Clean up generated files
	@rm -rf cover.html coverage.out

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'
