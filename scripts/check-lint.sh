#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Proves that each linter .golangci.yml enables still catches what it
# should, and accepts code that follows its rule (docs/standards/go.md,
# Checks). It lints a copy of the fixtures in scripts/testdata/lint with
# the repository's config, and compares the findings with the fixtures'
# "want:" comments, each naming a linter, or a linter and its check, such
# as staticcheck:ST1000, on the line where the finding is expected. A
# finding without a want, a want without a finding, and an enabled linter
# without a want all fail.
#
# bidichk's fixture is written into the copy at run time, so that the
# repository holds no bidirectional character (SEC-16).
#
# Usage: scripts/check-lint.sh COMMAND..., where COMMAND runs golangci-lint.
set -eu

if [ $# -eq 0 ]; then
	echo "usage: $0 golangci-lint-command..." >&2
	exit 2
fi

root=$(cd "$(dirname "$0")/.." && pwd)
config=$root/.golangci.yml
# Lint with the Go release that the repository's go.mod selects.
GOTOOLCHAIN=$(cd "$root" && go env GOVERSION)
export GOTOOLCHAIN

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
mkdir "$work/fixtures"
cp -R "$root/scripts/testdata/lint/." "$work/fixtures/"

mkdir "$work/fixtures/internal/bidichk"
{
	printf '%s\n' '// SPDX-FileCopyrightText: The certsync authors' '// SPDX-License-Identifier: Apache-2.0' ''
	printf '%s\n' '// Package bidichk is a fixture for bidichk (SEC-16).' 'package bidichk' ''
	printf '// Name hides a right-to-left override here: \342\200\256. want: bidichk\n'
	printf '%s\n' 'func Name() string { return "name" }'
} >"$work/fixtures/internal/bidichk/bidichk.go"

cd "$work/fixtures"

# Findings, as "file:line linter", or "file:line linter:CHECK" where the
# message starts with the check, as staticcheck's and gosec's do. Every
# finding on a line is reported, so a wanted one can't hide another.
"$@" run --config "$config" --issues-exit-code=0 --show-stats=false --uniq-by-line=false \
	--output.tab.path=stdout --output.tab.colors=false ./... >"$work/found.txt"
awk '{
	split($1, pos, ":")
	label = $2
	if ($3 ~ /^[A-Z]+[0-9]+:$/) label = label ":" substr($3, 1, length($3) - 1)
	print pos[1] ":" pos[2] " " label
}' "$work/found.txt" | sort -u >"$work/got"

# Wants, from "want:" comments, in the same form.
grep -rn --include='*.go' 'want:' internal cmd | while IFS=: read -r file line rest; do
	for label in ${rest#*want: }; do
		case $label in
		*[!a-zA-Z0-9:]*) break ;;
		esac
		echo "$file:$line $label"
	done
done | sort -u >"$work/want"

status=0
missed=$(comm -23 "$work/want" "$work/got")
if [ -n "$missed" ]; then
	echo "Not caught, though a fixture wants it:"
	echo "$missed"
	status=1
fi
extra=$(comm -13 "$work/want" "$work/got")
if [ -n "$extra" ]; then
	echo "Reported where no fixture wants it:"
	echo "$extra"
	status=1
fi

# Every enabled linter needs a fixture. The list comes from golangci-lint
# itself; if it can't give one, the proof fails rather than check nothing.
if ! "$@" linters --config "$config" >"$work/linters.txt"; then
	echo "Can't list the enabled linters: golangci-lint linters failed."
	exit 1
fi
sed -n '/^Enabled/,/^$/s/^\([a-z0-9]*\):.*/\1/p' "$work/linters.txt" | sort -u >"$work/enabled"
if [ ! -s "$work/enabled" ]; then
	echo "Can't list the enabled linters: golangci-lint linters listed none."
	exit 1
fi
cut -d' ' -f2 "$work/want" | cut -d: -f1 | sort -u >"$work/proven"
unproven=$(comm -23 "$work/enabled" "$work/proven")
if [ -n "$unproven" ]; then
	echo "Enabled, but no fixture wants a finding from:"
	echo "$unproven"
	status=1
fi

if [ "$status" -eq 0 ]; then
	echo "lint proof: $(wc -l <"$work/got") findings, each one wanted, from all $(wc -l <"$work/enabled") enabled linters"
fi
exit "$status"
