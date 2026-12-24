LINT_VERSION := 2.15.0
TOOLS := $(CURDIR)/.cache/tools
LINT := $(TOOLS)/golangci-lint-$(LINT_VERSION)
export GOLANGCI_LINT_CACHE := $(CURDIR)/.cache/lint
export GOWORK := off

.PHONY: build fmt lint test check check-docs integration

build:
	CGO_ENABLED=0 go build ./...

$(LINT):
	@mkdir -p "$(TOOLS)"
	@set -e; installed="$$(go env GOPATH)/bin/golangci-lint"; \
	if "$$installed" version 2>/dev/null | grep -Fq 'version $(LINT_VERSION) '; then \
		cp "$$installed" "$@"; \
	else \
		GOBIN="$(TOOLS)" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v$(LINT_VERSION); \
		mv "$(TOOLS)/golangci-lint" "$@"; \
	fi

fmt: $(LINT)
	"$(LINT)" fmt ./...

lint: $(LINT)
	go mod tidy -diff
	go mod verify
	go vet ./...
	"$(LINT)" run ./...

test:
	go test -race ./...

check: lint test build check-docs

check-docs:
	GOPROXY=off python3 -B scripts/test_check_docs.py
	python3 -B scripts/check_docs.py

integration:
	sh scripts/check-consumer.sh
