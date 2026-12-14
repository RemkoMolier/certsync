# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0

# Tools are fetched at exact versions. Go pins their dependencies too;
# npx pins only the tool itself.
GOLANGCI_LINT := github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
GOVULNCHECK  := golang.org/x/vuln/cmd/govulncheck@v1.10.0
GO_LICENSES  := github.com/google/go-licenses/v2@v2.0.1
MARKDOWNLINT := markdownlint-cli2@0.24.2
LINKCHECK    := markdown-link-check@3.15.0

# Licences a dependency may have (docs/standards/security-review.md, SEC-13).
ALLOWED_LICENSES := MIT,BSD-2-Clause,BSD-3-Clause,ISC,Apache-2.0,MPL-2.0

.PHONY: check fmt vet lint lint-proof vulncheck test licenses markdown links diagrams worktrees

## check: everything CI checks; run it before asking for review
check: fmt vet lint lint-proof vulncheck test licenses markdown links diagrams worktrees

# The Go files git tracks or would add, so other worktrees in .worktrees/ are
# left out. The :(glob) pattern matches at every depth even with
# GIT_GLOB_PATHSPECS set, and GIT_LITERAL_PATHSPECS=0 keeps it a pattern.
GO_FILES := GIT_LITERAL_PATHSPECS=0 git ls-files -z --cached --others --exclude-standard -- ':(glob)**/*.go'

# Listing the files once on their own first makes fmt fail when git can't
# list them, which the pipe would hide. It needs an xargs with -0 and -r, as
# GNU xargs has, and -- keeps gofmt from reading a name such as -x.go as a flag.
fmt:
	@$(GO_FILES) >/dev/null || exit 1; out="$$($(GO_FILES) | xargs -0 -r gofmt -l --)" || exit 1; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

# go vet's default checks, among them printf for a misused %w (GO-11),
# errorsas (GO-12), waitgroup (GO-24), copylocks (GO-25) and lostcancel
# (GO-27).
vet:
	go vet ./...

# The linters .golangci.yml enables, staticcheck among them, each with
# its GO or SEC rule; go vet runs on its own, above.
lint:
	go run $(GOLANGCI_LINT) config verify
	go run $(GOLANGCI_LINT) run ./...

# Proves on fixtures that each linter in .golangci.yml catches what it
# should, then tests that the proof fails when it can't list the linters,
# or when a setting would let make lint pass on findings.
lint-proof:
	scripts/check-lint.sh go run $(GOLANGCI_LINT)
	scripts/check-lint-test.sh go run $(GOLANGCI_LINT)

# Known vulnerabilities in dependencies (DEP-2) and, through go.mod's
# toolchain line, in the standard library (GO-48).
vulncheck:
	go run $(GOVULNCHECK) ./...

# The tests run twice (GO-47). The race detector, which GO-24 and GO-25
# rely on, needs cgo, but certsync ships as static binaries built without
# cgo (REL-3), where parts of the standard library, such as os/user,
# behave differently, so they run that way too.
test:
	go test -race -shuffle=on ./...
	CGO_ENABLED=0 go test ./...

licenses:
	go run $(GO_LICENSES) check ./... --allowed_licenses=$(ALLOWED_LICENSES)

markdown:
	npx --yes --prefer-offline $(MARKDOWNLINT)

links:
	git ls-files '*.md' | xargs npx --yes $(LINKCHECK) --quiet --config .markdown-link-check.json

diagrams:
	scripts/check-diagrams.sh

worktrees:
	scripts/test-worktrees.sh
