#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Tests that the fmt and markdown targets leave out other branches'
# worktrees in .worktrees/, yet still check every other file, and that
# fmt fails when git can't list the files or gofmt can't parse one. It
# runs this repository's Makefile and markdownlint config in a scratch
# repository, so it never touches the clone it runs from.
set -eu

# Keep the caller's settings out of the test: git's repository variables,
# such as GIT_COMMON_DIR, would point git at the clone this runs from, and
# git and make config, make flags and CDPATH would change the results.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset CDPATH GNUMAKEFLAGS MAKEFLAGS MAKELEVEL MFLAGS $(git rev-parse --local-env-vars)
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1

root=$(cd "$(dirname "$0")/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# dash doesn't run the EXIT trap when a signal ends it, so exit instead.
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM
repo=$tmp/repo
out=$tmp/out
status=0

# expect pass|fail TARGET WHAT [REGEX]: runs make TARGET in the scratch
# repository, checks that it passes or fails, and that a line of its
# output matches REGEX.
expect() {
	if make -s -C "$repo" "$2" >"$out" 2>&1; then result=pass; else result=fail; fi
	if [ "$result" != "$1" ]; then
		echo "FAIL: make $2 should $1: $3"
		sed 's/^/  /' "$out"
		status=1
	elif [ -n "${4-}" ] && ! grep -qE -- "$4" "$out"; then
		echo "FAIL: make $2 should print a line matching $4: $3"
		sed 's/^/  /' "$out"
		status=1
	else
		echo "ok: make $2 should $1: $3"
	fi
}

# An unformatted Go file, and a Markdown file with three lint errors.
bad_go() { printf 'package main\nfunc  bad( ) {  }\n' >"$1"; }
bad_md() { printf '# Bad\n\n\n\ntext' >"$1"; }

mkdir "$repo"
cp "$root/Makefile" "$root/.gitignore" "$root/.markdownlint-cli2.jsonc" "$repo/"
printf 'package main\n\nfunc main() {}\n' >"$repo/main.go"
printf '# Scratch\n\nText.\n' >"$repo/README.md"
git -C "$repo" init -q -b main
git -C "$repo" add -A
git -C "$repo" -c user.name=test -c user.email=test@example.invalid commit -q -m scratch

# Another branch's worktree, with work in progress that fails both checks.
git -C "$repo" worktree add -q -b wip .worktrees/wip
bad_go "$repo/.worktrees/wip/bad.go"
bad_md "$repo/.worktrees/wip/bad.md"

expect pass fmt "leave out files in .worktrees/"
expect pass markdown "leave out files in .worktrees/"

printf 'package main\n\nfunc dash() {}\n' >"$repo/-dash.go"
expect pass fmt "read a file named -dash.go as a file, not a flag"
rm "$repo/-dash.go"

mkdir "$repo/cmd"
bad_go "$repo/bad.go"
bad_go "$repo/cmd/bad.go"
bad_md "$repo/bad.md"
expect fail fmt "catch an untracked file at the top" '^bad\.go$'
expect fail fmt "catch an untracked file in a folder" '^cmd/bad\.go$'
expect fail markdown "catch an untracked file outside .worktrees/" '^bad\.md:'
rm "$repo/bad.go" "$repo/cmd/bad.go" "$repo/bad.md"

printf 'package main\nfunc broken( {\n' >"$repo/cmd/broken.go"
expect fail fmt "fail when gofmt can't parse a file" 'broken\.go'
rm "$repo/cmd/broken.go"

# Last, since it breaks the scratch repository.
printf 'broken' >"$repo/.git/index"
expect fail fmt "fail when git can't list the files" 'index'

exit "$status"
