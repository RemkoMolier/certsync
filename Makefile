# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0

# Tools are fetched at exact versions. Go pins their dependencies too;
# npx pins only the tool itself.
STATICCHECK  := honnef.co/go/tools/cmd/staticcheck@2026.2.2
GOVULNCHECK  := golang.org/x/vuln/cmd/govulncheck@v1.10.0
GO_LICENSES  := github.com/google/go-licenses/v2@v2.0.1
MARKDOWNLINT := markdownlint-cli2@0.24.2
LINKCHECK    := markdown-link-check@3.15.0

# Licences a dependency may have (docs/standards/security-review.md, SEC-13).
ALLOWED_LICENSES := MIT,BSD-2-Clause,BSD-3-Clause,ISC,Apache-2.0,MPL-2.0

.PHONY: check fmt vet staticcheck vulncheck test licenses markdown links diagrams

## check: everything CI checks; run it before asking for review
check: fmt vet staticcheck vulncheck test licenses markdown links diagrams

fmt:
	@out="$$(gofmt -l .)" || exit 1; if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

vet:
	go vet ./...

staticcheck:
	go run $(STATICCHECK) ./...

vulncheck:
	go run $(GOVULNCHECK) ./...

# The tests run twice. The race detector needs cgo, but certsync ships as
# static binaries built without cgo (REL-3), where parts of the standard
# library, such as os/user, behave differently, so they run that way too.
test:
	go test -race -shuffle=on ./...
	CGO_ENABLED=0 go test ./...

licenses:
	go run $(GO_LICENSES) check ./... --allowed_licenses=$(ALLOWED_LICENSES)

markdown:
	npx --yes $(MARKDOWNLINT)

links:
	git ls-files '*.md' | xargs npx --yes $(LINKCHECK) --quiet --config .markdown-link-check.json

diagrams:
	scripts/check-diagrams.sh
