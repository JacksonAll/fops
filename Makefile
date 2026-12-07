# fops Makefile
#
# Every CI stage is a target here, and the CI workflows only call these
# targets. That keeps the pipeline reproducible on a laptop (`make ci`) and
# makes the CI host (GitHub Actions today) a thin, replaceable wrapper.
#
# Run `make help` for the list of targets.

SHELL := bash
# Note: GNU Make 3.81 (the version macOS ships) ignores .SHELLFLAGS, so
# recipes that pipe into tee also say `set -o pipefail` explicitly.
.SHELLFLAGS := -eu -o pipefail -c
.DEFAULT_GOAL := help
MAKEFLAGS += --no-print-directory

# ---- Project metadata -------------------------------------------------------

BINARY  := fops
MODULE  := github.com/JacksonAll/fops
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT  ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo none)
# Use the commit time, not "now", so the same commit always builds the same bytes.
DATE    ?= $(shell TZ=UTC git log -1 --format=%cd --date=format-local:%Y-%m-%dT%H:%M:%SZ 2>/dev/null || echo unknown)

LDFLAGS := -s -w \
	-X $(MODULE)/internal/version.Version=$(VERSION) \
	-X $(MODULE)/internal/version.Commit=$(COMMIT) \
	-X $(MODULE)/internal/version.Date=$(DATE)

# ---- Tool versions (pinned; bump deliberately, e.g. via Dependabot PRs) -----

# gotestsum and govulncheck are pinned as `tool` dependencies in go.mod, so
# `go tool <name>` runs the exact recorded version with the project's Go
# toolchain. golangci-lint is not, because its maintainers advise against
# building it from source; its version is pinned here and in CI instead.
GOLANGCI_LINT_VERSION := v2.15.0
GORELEASER_VERSION    := v2.20.5

GOTESTSUM   := go tool gotestsum
GOVULNCHECK := go tool govulncheck

# Tools installed with `go install` live in $(go env GOPATH)/bin, which is
# often not on PATH.
export PATH := $(shell go env GOPATH)/bin:$(PATH)

# Use a local golangci-lint if one is installed, otherwise the official image.
ifneq ($(shell PATH="$(PATH)" command -v golangci-lint 2>/dev/null),)
GOLANGCI_LINT := golangci-lint
else
GOLANGCI_LINT := docker run --rm -v "$(CURDIR)":/src -w /src \
	golangci/golangci-lint:$(GOLANGCI_LINT_VERSION) golangci-lint
endif

# ---- Settings ---------------------------------------------------------------

REPORTS      := reports
COVERAGE_MIN := 85

# Container image and CPU architecture for the .deb install test.
DEB_IMAGE ?= debian:bookworm
DEB_ARCH  ?= $(shell uname -m | sed -e 's/x86_64/amd64/' -e 's/aarch64/arm64/')
DEB_FILE   = $(firstword $(wildcard dist/fops_*_$(DEB_ARCH).deb))

# Images the install test runs on. Keep in sync with the install-test matrix
# in .github/workflows/ci.yml.
CI_IMAGES := debian:bookworm debian:trixie ubuntu:24.04

FUZZTIME ?= 30s

# The release tag being built, if HEAD is tagged. In Actions it is the tag that
# triggered the run. Otherwise it is the highest v* tag on HEAD, with
# pre-releases sorting below their release (versionsort.suffix), so a commit
# tagged both v1.0.0-rc.1 and v1.0.0 builds v1.0.0. It is passed to GoReleaser
# explicitly because GoReleaser cannot tell which of several tags was meant.
RELEASE_TAG ?= $(or $(filter v%,$(GITHUB_REF_NAME)),$(shell git -c versionsort.suffix=- tag --points-at HEAD --sort=-version:refname 'v*' 2>/dev/null | head -n1))
ifneq ($(RELEASE_TAG),)
export GORELEASER_CURRENT_TAG := $(RELEASE_TAG)
endif

# On a tagged commit `make deb` builds the real release version, so the
# packages CI install-tests are byte-identical to the ones the release job
# publishes (builds are reproducible). Anywhere else it builds a snapshot.
SNAPSHOT_FLAG := $(if $(RELEASE_TAG),,--snapshot)

# Where `make dist` writes the delivery tarball, and which directories it
# gathers CI evidence from (CI passes the downloaded workflow artifacts).
DIST_DIR       ?= dist
DIST_OUT       ?= out
EVIDENCE_DIRS  ?= $(REPORTS) dist

# ---- Targets ----------------------------------------------------------------

.PHONY: help
help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: fmt
fmt: ## Format all Go code (gofmt + goimports)
	$(GOLANGCI_LINT) fmt

.PHONY: lint
lint: ## Run golangci-lint (formatting, vet, staticcheck, gosec, ...)
	@mkdir -p $(REPORTS)
	$(GOLANGCI_LINT) run --output.text.path=stdout --output.checkstyle.path=$(REPORTS)/lint-checkstyle.xml

.PHONY: vuln
vuln: ## Scan dependencies and the standard library for known vulnerabilities
	@mkdir -p $(REPORTS)
	set -o pipefail; $(GOVULNCHECK) ./... | tee $(REPORTS)/govulncheck.txt

.PHONY: test
test: ## Run unit tests with the race detector and enforce the coverage gate
	@mkdir -p $(REPORTS)
	$(GOTESTSUM) --format pkgname --junitfile $(REPORTS)/junit-unit.xml -- \
		-race -covermode=atomic -coverpkg=./internal/... \
		-coverprofile=$(REPORTS)/coverage.out ./internal/... ./cmd/...
	go tool cover -html=$(REPORTS)/coverage.out -o $(REPORTS)/coverage.html
	go tool cover -func=$(REPORTS)/coverage.out > $(REPORTS)/coverage-summary.txt
	./scripts/check-coverage.sh $(REPORTS)/coverage.out $(COVERAGE_MIN)

.PHONY: test-integration
test-integration: ## Run end-to-end tests against the built binary (set FOPS_BIN to test a prebuilt one)
	@mkdir -p $(REPORTS)
	$(GOTESTSUM) --format testname --junitfile $(REPORTS)/junit-integration.xml -- \
		-count=1 ./test/integration/...

.PHONY: fuzz
fuzz: ## Run the combine fuzz test for FUZZTIME (default 30s)
	go test -run '^$$' -fuzz FuzzCombine -fuzztime $(FUZZTIME) ./internal/fileops/

.PHONY: build
build: ## Build a static fops binary for this machine into bin/
	CGO_ENABLED=0 go build -trimpath -ldflags '$(LDFLAGS)' -o bin/$(BINARY) ./cmd/fops

.PHONY: build-linux
build-linux: ## Cross-compile static Linux binaries (amd64, arm64) into bin/
	for arch in amd64 arm64; do \
		CGO_ENABLED=0 GOOS=linux GOARCH=$$arch go build -trimpath -ldflags '$(LDFLAGS)' \
			-o bin/$(BINARY)-linux-$$arch ./cmd/fops; \
	done

.PHONY: deb
deb: ## Build .deb packages and tarballs (amd64, arm64) into dist/ with GoReleaser
	goreleaser release $(SNAPSHOT_FLAG) --clean --skip=publish,sign,sbom

.PHONY: release
release: ## (CI only) Build, sign, and publish the GitHub Release for the current tag
	@mkdir -p $(REPORTS)
	@test -n "$(RELEASE_TAG)" || { echo "make release needs HEAD to carry a v* tag" >&2; exit 1; }
	./scripts/release-notes.sh "$(RELEASE_TAG)" > $(REPORTS)/release-notes.md
	goreleaser release --clean --release-notes $(REPORTS)/release-notes.md

.PHONY: release-check
release-check: ## Verify the files in dist/ against SHA256SUMS and print the checksums
	@test -f dist/SHA256SUMS || { echo "no dist/SHA256SUMS; run 'make deb' first" >&2; exit 1; }
	cd dist && shasum -a 256 --ignore-missing -c SHA256SUMS
	@echo
	@cat dist/SHA256SUMS

.PHONY: dist
dist: ## Build the single-file delivery tarball from dist/ into out/ (run 'make deb' first)
	@rm -rf "$(DIST_OUT)"
	./scripts/make-dist.sh "$(DIST_DIR)" "$(DIST_OUT)" $(EVIDENCE_DIRS)

.PHONY: ci
ci: ## Run the whole CI pipeline locally, in the same order as GitHub Actions (needs Docker)
	$(MAKE) lint vuln test test-integration deb
	for image in $(CI_IMAGES); do \
		for arch in amd64 arm64; do \
			$(MAKE) test-deb DEB_IMAGE=$$image DEB_ARCH=$$arch || exit 1; \
		done; \
	done
	@echo "CI pipeline passed."

.PHONY: test-deb
test-deb: ## Install-test the .deb in a clean container (DEB_IMAGE=debian:bookworm DEB_ARCH=amd64|arm64)
	@test -n "$(DEB_FILE)" || { echo "no dist/fops_*_$(DEB_ARCH).deb; run 'make deb' first" >&2; exit 1; }
	@mkdir -p bin $(REPORTS)
	CGO_ENABLED=0 GOOS=linux GOARCH=$(DEB_ARCH) go test -c -o bin/integration-$(DEB_ARCH).test ./test/integration
	set -o pipefail; docker run --rm --platform linux/$(DEB_ARCH) \
		-v "$(CURDIR)/dist":/dist:ro -v "$(CURDIR)/bin":/testbin:ro -v "$(CURDIR)/scripts":/scripts:ro \
		$(DEB_IMAGE) bash /scripts/deb-smoke-test.sh /$(DEB_FILE) /testbin/integration-$(DEB_ARCH).test \
		2>&1 | tee "$(REPORTS)/install-test-$(subst :,-,$(DEB_IMAGE))-$(DEB_ARCH).log"

.PHONY: try
try: ## Open a shell in a clean Debian container with fops installed from dist/
	FOPS_IMAGE=$(DEB_IMAGE) ./scripts/try-in-docker.sh dist

.PHONY: clean
clean: ## Remove build and test output
	rm -rf bin build dist $(DIST_OUT) $(REPORTS)

.PHONY: print-%
print-%: # Print a Makefile variable, e.g. `make -s print-GOLANGCI_LINT_VERSION` (used by CI)
	@echo '$($*)'
