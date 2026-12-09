fmt:
	@echo "==> Running gofmt..."
	go fmt ./...

build: fmt test
	@echo "==> Building the parser..."
	go build -o ./cmd/ast/ast -ldflags="-s -w" ./cmd/ast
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
	@go test -coverprofile=coverage.out . ./math ./ast
	@go tool cover -func=coverage.out | grep -vE "^total" | sort -k3,3n
	@go tool cover -html=coverage.out

clean:
	@rm -f dice dice.exe parser parser.exe coverage.out cmd/ast/ast cmd/ast/ast.exe

godoc:
	@echo "==> View godoc at http://localhost:8080/pkg/github.com/travis-g/dice/"
	@godoc -http ":8080"

ast: fmt test
	@echo "==> Building AST package"
	@cd cmd/ast && go build && ./ast -diagram | railroad -o index.html -w && python -m http.server 8000

.PHONY: clean build godoc
