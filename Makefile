.PHONY: run
run: ## Start the provider in debug mode.
	go run main.go --debug

.PHONY: help
help: ## Show common development, regeneration, and automation commands.
	@awk -F ':.*## ' 'BEGIN { print "Usage: make <target>\n" } /^[a-z][a-z0-9-]*:.*## / { printf "  %-27s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)
	@printf '\n%s\n' 'Set SPEAKEASY_API_KEY for generation. Set C1_SHA=<sha> to require a particular deployed revision.'

.PHONY: build
build: ## Build the provider.
	go build -v ./...

.PHONY: install
install: build
	go install -v ./...

.PHONY: lint
lint:
	golangci-lint run --timeout=3m

.PHONY: fmt
fmt:
	find . -name '*.go' -not -path './vendor/*' | xargs gofmt -s -w -e

# vendor: Updates go.mod/go.sum and rebuilds the vendor directory.
#
# Run this after 'make gen' or any change that affects dependencies.
# The vendor directory must stay in sync with go.mod for builds to work.
.PHONY: vendor
vendor:
	go mod tidy
	go mod vendor

APIGW_VERSION := v0.7.0
C1_SHA ?=
export PATH := $(CURDIR)/bin:$(PATH)

.PHONY: refresh-spec refresh-and-gen prepare-spec check-spec check-speakeasy install-speakeasy gen verify-spec verify-deployed-spec
refresh-spec: bin/specinputs ## Pin the OpenAPI spec and companion overlays served by Insulator.
	bin/specinputs refresh $(if $(C1_SHA),--revision "$(C1_SHA)") $(if $(filter 1,$(REFRESH_IF_AVAILABLE)),--if-available)

refresh-and-gen: refresh-spec ## Refresh the pin, then regenerate the provider and docs in this checkout.
	$(MAKE) gen

bin/tfoverlay: Makefile
	GOBIN="$(CURDIR)/bin" go install github.com/ductone/protoc-gen-apigw/cmd/tfoverlay@$(APIGW_VERSION)

check-speakeasy:
	@PINNED_VERSION=$$(awk '/^speakeasyVersion:/{print $$2}' .speakeasy/workflow.yaml); \
	INSTALLED_VERSION=$$(speakeasy --version 2>/dev/null | sed -n '1s/^speakeasy version //p'); \
	if [ -z "$$PINNED_VERSION" ] || [ "$$INSTALLED_VERSION" != "$$PINNED_VERSION" ]; then \
		echo "Expected Speakeasy $$PINNED_VERSION, found $${INSTALLED_VERSION:-none}"; \
		exit 1; \
	fi

install-speakeasy: bin/specinputs ## Install the pinned Speakeasy CLI into bin/ on Linux.
	bin/specinputs install-speakeasy "$(CURDIR)/bin"

bin/specinputs: $(wildcard tools/specinputs/*.go)
	go build -o $@ ./tools/specinputs

verify-spec: bin/specinputs ## Verify the spec and companion checksums against the lock file.
	bin/specinputs verify

verify-deployed-spec: bin/specinputs ## Check the pin against Insulator using SPEC_BASE for the initial pin.
	scripts/verify-deployed-spec.sh

prepare-spec: check-speakeasy bin/tfoverlay bin/specinputs ## Apply the provider overlay and pinned C1 companions.
	bin/specinputs prepare

check-spec: check-speakeasy bin/tfoverlay bin/specinputs ## Verify the prepared OpenAPI is reproducible from the pin.
	bin/specinputs check

gen: prepare-spec ## Regenerate the provider and docs from the current pin and overlay.yaml.
	speakeasy generate sdk -s openapi-applied.yaml -o . -l terraform -d
	$(MAKE) apply-patches
	$(MAKE) vendor
	$(MAKE) verify-pagination
	$(MAKE) generate-docs
	$(MAKE) check

# These targets handle Git and GitHub operations for the scheduled refresh.
.PHONY: commit-refreshed-inputs open-regeneration-pr
commit-refreshed-inputs: ## Commit a refreshed pin and emit PR metadata to stdout or PR_METADATA.
	scripts/commit-refreshed-inputs.sh

open-regeneration-pr: bin/specinputs bin/check ## Commit generation output, push OUTPUT_BRANCH, and open the PR.
	scripts/open-regeneration-pr.sh

# bin/check: static-audit binary with subcommands that surface regen drift —
# constructors generated but not registered, registered constructors missing
# example HCL or rendered docs, tfsdk: tags violating snake_case / reserved
# keyword rules, and TODO markers in Speakeasy-generated code. Output is
# informational by default; pass -strict to upgrade findings to exit 1 for
# CI gating once the historical backlog is clean. See IGA-1741.
bin/check: $(wildcard tools/check/*.go)
	go build -o $@ ./tools/check

# check: run every audit subcommand. Default target invoked at the end of
# `make gen` so reviewers see drift surfaced inline rather than discovering
# it post-merge.
.PHONY: check
check: bin/check
	@./bin/check all

# Per-subcommand convenience targets — same binary, narrower scope.
.PHONY: check-unregistered
check-unregistered: bin/check
	@./bin/check unregistered

.PHONY: check-new-unregistered
check-new-unregistered: bin/check ## Fail on new unregistered resources or data sources relative to REGISTRATION_BASE.
	@scripts/check-new-unregistered.sh

.PHONY: check-docs-coverage
check-docs-coverage: bin/check
	@./bin/check docs-coverage

.PHONY: check-tag-parity
check-tag-parity: bin/check
	@./bin/check tag-parity

.PHONY: check-todo-markers
check-todo-markers: bin/check
	@./bin/check todo-markers

# apply-patches: applies every unified-diff patch in patches/ in filename order.
# These are hand-fixes for Speakeasy regressions that the regen wipes on every
# run. Ignore alignment changes in generated Go and format patched files again.
# See patches/README.md.
.PHONY: apply-patches
apply-patches:
	@for patch in patches/*.patch; do \
		[ -e "$$patch" ] || continue; \
		echo "Applying $$patch"; \
		git apply --ignore-space-change "$$patch" || { echo "ERROR: failed to apply $$patch"; exit 1; }; \
		git apply --numstat "$$patch" | cut -f3 | while IFS= read -r file; do \
			case "$$file" in *.go) gofmt -w "$$file" || exit 1 ;; esac; \
		done || exit 1; \
	done
	

.PHONY: test
test: ## Run the Go test suite.
	go test -v -cover -timeout=120s -parallel=4 ./...

# verify-pagination: Checks that pagination loops use assignment, not declaration.
#
# Speakeasy had a bug where pagination loops used variable shadowing:
#   res, err := res.Next()  // BROKEN - shadows outer res
# instead of assignment:
#   res, err = res.Next()   // CORRECT - reuses outer res
#
# This check scans data sources for the broken pattern and fails if found.
.PHONY: verify-pagination
verify-pagination:
	@echo "Checking pagination pattern in data sources..."
	@if grep -r 'res, err := res\.Next()' internal/provider/*_data_source.go 2>/dev/null; then \
		echo ""; \
		echo "ERROR: Found broken pagination pattern (declaration instead of assignment)"; \
		echo "The pagination fix has regressed. See CLAUDE.md for details."; \
		exit 1; \
	fi
	@echo "Pagination pattern OK"

# pre-commit: Validates the codebase before committing changes.
#
# This target runs the essential validation checks that should pass before
# any code is committed, particularly after running 'make gen' to regenerate
# from the OpenAPI spec.
#
# Checks performed (in order):
#   1. build    - Ensures all generated code compiles successfully
#   2. lint     - Runs golangci-lint for static analysis and code quality
#   3. test     - Runs unit tests (not acceptance tests, which need credentials)
#   4. generate-docs - Regenerates tfplugindocs to ensure docs match the provider schema
#
# After completion, review 'git diff' for updates from 'make generate-docs'.
# Include the updated docs in the generated docs commit.
#
# Note: This does NOT run 'make testacc' (acceptance tests) as those require
# CONDUCTORONE_CLIENT_ID, CONDUCTORONE_CLIENT_SECRET, and CONDUCTORONE_SERVER_URL
# environment variables to be configured.
.PHONY: pre-commit
pre-commit: build lint test generate-docs verify-pagination ## Run the provider's pre-commit checks.

.PHONY: testacc
testacc:
	TF_ACC=1 go test -v -cover -timeout=5m ./...

# install-hooks: Configures git to use the project's hooks from .githooks/
#
# This sets the git hooksPath to use the hooks in .githooks/, which includes:
#   - pre-push: Runs 'make pre-commit' before pushing to remote
#
# Run this once after cloning the repository to enable the hooks.
# To bypass hooks temporarily, use --no-verify (e.g., 'git push --no-verify').
.PHONY: install-hooks
install-hooks:
	git config core.hooksPath .githooks
	chmod +x .githooks/*
	@echo "Git hooks installed. Pre-push validation is now enabled."
	@echo "Note: golangci-lint v1.x (>= v1.63.0) is required for 'make lint' to work."
	@echo "      Install: go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8"

# tfplugindocs subcommands (generate / validate).
#
# --provider-name matches what Speakeasy's CI uses (filepath.Base of the
# checkout dir = "terraform-provider-conductorone"), so output is stable
# regardless of local worktree name.
#
# We build the binary (pinned via tools/tools.go) and invoke it from the repo
# root so its --provider-dir / --examples-dir / --templates-dir defaults
# resolve to the repo's own directories. Running tfplugindocs as
# `cd tools && go run ...` is functionally equivalent but obscures the default
# resolution and rebuilds the binary on every invocation.
bin/tfplugindocs:
	go build -o $@ github.com/hashicorp/terraform-plugin-docs/cmd/tfplugindocs

# generate-docs: regenerate docs/ from the live provider schema + templates/ + examples/.
.PHONY: generate-docs
generate-docs: bin/tfplugindocs ## Regenerate the Terraform Registry docs from the registered schema.
	./bin/tfplugindocs generate --provider-name terraform-provider-conductorone

.PHONY: check-generated-docs
check-generated-docs: generate-docs ## Regenerate docs and fail if the tracked checkout changes.
	@git diff --compact-summary --exit-code || { echo "Unexpected differences after code generation. Run 'make generate-docs' and commit."; exit 1; }

# validate-docs: lint the generated docs structure (frontmatter, schema, links).
# Read-only; safe to run in CI alongside generate.
.PHONY: validate-docs
validate-docs: bin/tfplugindocs
	./bin/tfplugindocs validate --provider-name terraform-provider-conductorone
