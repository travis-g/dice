.DEFAULT_GOAL := help

PORT ?= 8000

# Benchmark comparison (bench-compare).
BASEREF ?= HEAD
BENCHPAT ?= .
BENCHSKIP ?= CryptoIntn|CryptoInt64|Source_Intn
BENCHPKGS ?= ./...
BENCHCOUNT ?= 10
BENCHTIME ?= 100ms
BENCHSHORT ?= -short
BENCHMAX ?= 10
BENCHMAXTIME ?= 10

help:
	@echo "Targets: fmt fmt-check vet test check build all lint bench bench-compare cover cover-html clean tidy pkgsite ast"

fmt:
	@echo "==> Running gofmt..."
	go fmt ./...

fmt-check:
	@echo "==> Checking gofmt..."
	@out=$$(gofmt -l .); \
	if [ -n "$$out" ]; then \
		echo "gofmt required for:"; echo "$$out"; \
		echo "Run make fmt to fix."; \
		exit 1; \
	fi

vet:
	@echo "==> Running go vet..."
	@go vet ./...

test:
	@echo "==> Running tests..."
	@go test -cover ./...

check: fmt vet test

build:
	@echo "==> Building the CLI..."
	@go build -ldflags="-s -w" -o dice ./cmd/dice

all: check build

lint:
	@command -v golangci-lint >/dev/null || { echo "golangci-lint not found; see https://golangci-lint.run/usage/install/"; exit 1; }
	@echo "==> Running golangci-lint..."
	@golangci-lint run

bench:
	@echo "==> Running benchmarks (may take a while)..."
	@go test -run=XXX -bench=. ./...

bench-compare:
	@command -v benchstat >/dev/null || { echo "benchstat not found; install with: go install golang.org/x/perf/cmd/benchstat@latest"; exit 1; }
	@unset GIT_DIR GIT_INDEX_FILE GIT_WORK_TREE GIT_COMMON_DIR; \
	tmp=$$(mktemp -d "$${TMPDIR:-/tmp}/dice-bench.XXXXXX"); \
	trap 'git worktree remove --force "$$tmp/base" >/dev/null 2>&1; rm -rf "$$tmp"' EXIT INT TERM; \
	run_bench() { go test -run=XXX $(BENCHSHORT) -skip='$(BENCHSKIP)' -bench='$(BENCHPAT)' -benchmem -benchtime=$(BENCHTIME) -count=$(BENCHCOUNT) $(BENCHPKGS); }; \
	run_base() { git worktree add --detach "$$tmp/base" $(BASEREF) >/dev/null && (cd "$$tmp/base" && run_bench) > "$$1" && git worktree remove --force "$$tmp/base" >/dev/null 2>&1; }; \
	echo "==> Benchmarking $(BASEREF) ($$(git rev-parse --short $(BASEREF)))..."; \
	run_base "$$tmp/old.txt" || exit 1; \
	echo "==> Benchmarking the working tree..."; \
	run_bench > "$$tmp/new.txt" || exit 1; \
	if ! grep -q '^Benchmark' "$$tmp/new.txt"; then \
		echo "==> No benchmarks matched BENCHPAT='$(BENCHPAT)' with BENCHSKIP='$(BENCHSKIP)'"; exit 1; \
	fi; \
	benchstat "$$tmp/old.txt" "$$tmp/new.txt" | tee "$$tmp/report.txt" && \
	benchstat -format csv "$$tmp/old.txt" "$$tmp/new.txt" 2>/dev/null | awk -F, -v maxa=$(BENCHMAX) -v maxt=$(BENCHMAXTIME) 'BEGIN { fail = 0 } $$2 == "sec/op" { metric = "sec/op"; limit = maxt; next } $$2 == "B/op" { metric = "B/op"; limit = maxa; next } $$2 == "allocs/op" { metric = "allocs/op"; limit = maxa; next } limit != "" && $$6 ~ /^\+/ { pct = substr($$6, 2) + 0; if (pct > limit) { printf "REGRESSION (%s): %s %s\n", metric, $$1, $$6; fail = 1 } } END { if (fail) { printf "==> FAIL: regression above %s%% (sec/op) or %s%% (B/op, allocs/op)\n", maxt, maxa; exit 1 } printf "==> OK: no regression above %s%% (sec/op) or %s%% (B/op, allocs/op)\n", maxt, maxa }'

cover:
	@echo "==> Calculating coverage..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -func=coverage.out | grep -vE "^total" | sort -k3,3n

cover-html: cover
	@echo "==> Opening coverage report in the browser..."
	@go tool cover -html=coverage.out

clean:
	@rm -f dice dice.exe coverage.out

tidy:
	@echo "==> Tidying modules..."
	@go mod tidy

pkgsite:
	@command -v pkgsite >/dev/null || { echo "pkgsite not found; install with: go install golang.org/x/pkgsite/cmd/pkgsite@latest"; exit 1; }
	@echo "==> View pkgsite at http://localhost:8080/github.com/travis-g/dice"
	@pkgsite -http=:8080

ast:
	@command -v railroad >/dev/null || { echo "railroad not found; install with: go install github.com/alecthomas/participle/v2/cmd/railroad@latest"; exit 1; }
	@command -v python3 >/dev/null || { echo "python3 not found; it is required to serve the diagram"; exit 1; }
	@echo "==> Rendering the AST grammar diagram..."
	@tmpdir=$$(mktemp -d "$${TMPDIR:-/tmp}/dice-ast.XXXXXX"); \
	trap 'rm -rf "$$tmpdir"' EXIT INT TERM; \
	go run ./cmd/dice ast --diagram > "$$tmpdir/grammar.ebnf" && \
	(cd "$$tmpdir" && railroad -o index.html -w < grammar.ebnf) && \
	echo "==> Serving diagram at http://localhost:$(PORT) (Ctrl-C to quit)" && \
	python3 -m http.server $(PORT) --directory "$$tmpdir"

.PHONY: help fmt fmt-check vet test check build all lint bench bench-compare cover cover-html clean tidy pkgsite ast
