.DEFAULT_GOAL := help

help:
	@echo "Targets: fmt build test lint bench cover clean pkgsite ast"

fmt:
	@echo "==> Running gofmt..."
	go fmt ./...

build: fmt test
	@echo "==> Building library..."
	go build -ldflags="-s -w" ./...
	@echo "==> Building the CLI..."
	go build -ldflags="-s -w" ./cmd/dice

test:
	@echo "==> Running tests..."
	@go test -cover ./...

lint: fmt
	@echo "==> Running golangci-lint..."
	@golangci-lint run

bench: test
	@echo "==> Running benchmarks (may take a while)..."
	@go test -run=XXX -bench=. ./...

cover:
	@echo "==> Calculating coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | grep -vE "^total" | sort -k3,3n
	@go tool cover -html=coverage.out

clean:
	@rm -f dice dice.exe coverage.out

pkgsite:
	@echo "==> View pkgsite at http://localhost:8080/github.com/travis-g/dice"
	@pkgsite -http=:8080

ast: fmt test
	@echo "==> Building AST package"
	@tmpdir=$$(mktemp -d "$${TMPDIR:-/tmp}/dice-ast.XXXXXX"); \
	trap 'rm -rf "$$tmpdir"' EXIT INT TERM; \
	go run ./cmd/dice ast --diagram > "$$tmpdir/grammar.ebnf" && \
	(cd "$$tmpdir" && railroad -o index.html -w < grammar.ebnf) && \
	echo "==> Serving diagram at http://localhost:8000 (Ctrl-C to quit)" && \
	python3 -m http.server 8000 --directory "$$tmpdir"

.PHONY: help fmt build test lint bench cover clean pkgsite ast
