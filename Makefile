# The check that .synapse/rules.toml names. It runs in the sandbox of
# .synapse/sandbox.json, which lets it write below .cache and nowhere
# else: Go keeps its cache there, and the tests their repositories.
export GOCACHE := $(CURDIR)/.cache/go-build
export TMPDIR := $(CURDIR)/.cache/tmp
export GOENV := off
export GOFLAGS := -mod=readonly
export GOPROXY := off
export GOTOOLCHAIN := local
export GOTELEMETRY := off

# The linter is the release binary of this version, which
# `make lint-tool` loads; the check itself loads nothing. It stands
# outside the tree, so that a check in a new directory finds it
# (docs/approve.md); the sandbox may read that directory.
GOLANGCI_LINT_VERSION := 2.16.0
GOLANGCI_LINT := $(HOME)/.cache/synapsdlc/bin/golangci-lint-$(GOLANGCI_LINT_VERSION)
export GOLANGCI_LINT_CACHE := $(CURDIR)/.cache/golangci-lint

.PHONY: check
check:
	mkdir -p $(TMPDIR)
	test -z "$$(gofmt -l cmd internal)"
	go vet ./...
	@$(GOLANGCI_LINT) version 2> /dev/null | grep -q -F 'has version $(GOLANGCI_LINT_VERSION) ' || \
		{ echo 'golangci-lint $(GOLANGCI_LINT_VERSION) is not at $(GOLANGCI_LINT): run make lint-tool'; exit 1; }
	$(GOLANGCI_LINT) run ./...
	go test ./...

# Loads the linter of the check; it needs the network.
.PHONY: lint-tool
lint-tool:
	scripts/load-golangci-lint.sh $(GOLANGCI_LINT_VERSION) $(GOLANGCI_LINT)

# The program, for trying it out: .cache/synapse verify refs/heads/main
.PHONY: build
build:
	mkdir -p $(TMPDIR)
	go build -o .cache/synapse ./cmd/synapse
