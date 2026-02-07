.DEFAULT_GOAL := help
.PHONY: build test coverage clean help

build:
	@go build -o $(PWD)/bin/git-repos . && which git-repos

test:
	@go test -v ./...

coverage:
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
	@live-server cover.html

clean:
	@rm -rf cover.html coverage.out

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'
