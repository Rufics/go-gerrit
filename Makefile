# Makefile for the go-gerrit client library.
#
# The Go toolchain must be on PATH. If it is not (e.g. it lives in
# /usr/local/go/bin), override GO:  make GO=/usr/local/go/bin/go test

GO        ?= go
PKG       ?= ./...
COVERFILE ?= cover.out

.DEFAULT_GOAL := help

.PHONY: help build test test-race cover cover-html cover-check bench \
        bench-profile flamegraph vet fmt fmt-check errcheck lint tidy tools ci

help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN{FS=":.*?## "}{printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}'

build: ## Build the library
	$(GO) build ./...

test: ## Run all tests
	$(GO) test ./...

test-race: ## Run tests with the race detector
	$(GO) test -race ./...

cover: ## Run tests with coverage and print the total
	$(GO) test -covermode=set -coverprofile=$(COVERFILE) $(PKG)
	$(GO) tool cover -func=$(COVERFILE) | tail -1

cover-html: cover ## Open the HTML coverage report in a browser
	$(GO) tool cover -html=$(COVERFILE)

cover-check: ## Fail if statement coverage is below 100%
	$(GO) test -covermode=set -coverprofile=$(COVERFILE) $(PKG)
	@$(GO) tool cover -func=$(COVERFILE) | awk '/^total:/ {sub(/%/,"",$$3); \
		if ($$3+0 < 100) {print "coverage " $$3 "% < 100%"; exit 1} \
		else {print "coverage " $$3 "% OK"}}'

bench: ## Run allocation benchmarks (-benchmem)
	$(GO) test -run=^$$ -bench=. -benchmem $(PKG)

bench-profile: ## Run benchmarks and write cpu/mem profiles
	$(GO) test -run=^$$ -bench=. -benchmem -memprofile=mem.out -cpuprofile=cpu.out $(PKG)

flamegraph: bench-profile ## Open an allocation flame graph (needs graphviz)
	$(GO) tool pprof -http=: -alloc_space mem.out

vet: ## go vet
	$(GO) vet ./...

fmt: ## Format the code
	$(GO) fmt ./...

fmt-check: ## Fail if any file is not gofmt-clean
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "gofmt needed for:"; echo "$$out"; exit 1; fi

tools: ## Install dev tools (errcheck)
	$(GO) install github.com/kisielk/errcheck@latest

errcheck: ## Run errcheck (run 'make tools' first)
	errcheck ./...

lint: vet errcheck ## go vet + errcheck

tidy: ## Tidy go.mod
	$(GO) mod tidy

ci: fmt-check vet test-race cover-check ## Full CI gate
