#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Proves that each linter .golangci.yml enables still catches what it
# should, and accepts code that follows its rule (docs/standards/go.md,
# Checks). It lints a copy of the fixtures in scripts/testdata/lint with the
# repository's config, and compares the findings with the fixtures' "want:"
# comments, each naming a linter, or a linter and its check, such as
# staticcheck:ST1000, on the line where the finding is expected. A finding
# without a want, a want without a finding, and an enabled linter without a
# want all fail. So does a config setting that makes golangci-lint exit 0 on
# findings or report only new code, but not a flag in make lint's recipe.
#
# bidichk's fixture is written into the copy at run time, so that the
# repository holds no bidirectional character (SEC-16).
#
# Usage: scripts/check-lint.sh COMMAND..., where COMMAND runs golangci-lint.
set -eu

# git's repository variables, which a hook in a linked worktree gets,
# would point the proof's git at the caller's repository.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset $(git rev-parse --local-env-vars)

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
# dash doesn't run the EXIT trap when a signal ends it, so exit instead.
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
mkdir "$work/fixtures"
cp -R "$root/scripts/testdata/lint/." "$work/fixtures/"

mkdir "$work/fixtures/internal/bidichk"
{
	printf '%s\n' '// SPDX-FileCopyrightText: The certsync authors' '// SPDX-License-Identifier: Apache-2.0' ''
	printf '%s\n' '// Package bidichk is a fixture for bidichk (SEC-16).' 'package bidichk' ''
	printf '// Name hides a right-to-left override here: \342\200\256. want: bidichk\n'
	printf '%s\n' 'func Name() string { return "name" }'
} >"$work/fixtures/internal/bidichk/bidichk.go"

# The copy is a git repository whose last commit changes nothing, so a
# setting that limits golangci-lint to new code, such as issues.new or
# new-from-rev, finds nothing and fails the proof. Its git acts only on
# the copy: without the caller's repository variables, global or system
# config, and with no hooks, not even a template's.
fixturegit() {
	GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 \
		GIT_AUTHOR_NAME=lint-proof GIT_AUTHOR_EMAIL=lint-proof@example.invalid \
		GIT_COMMITTER_NAME=lint-proof GIT_COMMITTER_EMAIL=lint-proof@example.invalid \
		git -c core.hooksPath=/dev/null -C "$work/fixtures" "$@"
}
fixturegit init -q -b main
fixturegit add -A
fixturegit commit -q -m "the fixtures"
fixturegit commit -q --allow-empty -m "nothing new"

cd "$work/fixtures"

# Findings, as "file:line linter", or "file:line linter:CHECK" where the
# message starts with the check, as staticcheck's and gosec's do. The run
# takes every setting from the config, as make lint does: sameline's
# fixture fails if issues.uniq-by-line lets a wanted finding hide another,
# and the run must exit with status 1, as make lint needs to fail.
run_status=0
"$@" run --config "$config" --show-stats=false \
	--output.tab.path=stdout --output.tab.colors=false ./... >"$work/found.txt" || run_status=$?
if [ "$run_status" -gt 1 ]; then
	echo "golangci-lint run exited with status $run_status: it failed, or a setting changed the status it gives on findings."
	exit 1
fi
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

if [ "$run_status" -ne 1 ]; then
	echo "golangci-lint run exited $run_status, not 1, though the fixtures hold findings, so make lint would pass on them."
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
