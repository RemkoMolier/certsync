#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Tests scripts/check-lint.sh itself: the proof must fail, not pass, when
# it can't tell which linters are enabled (DOD-2). It runs the proof with
# a golangci-lint that works, except that "golangci-lint linters" either
# lists nothing, or lists the linters and then fails.
#
# Usage: scripts/check-lint-test.sh COMMAND..., where COMMAND runs
# golangci-lint.
set -eu

if [ $# -eq 0 ]; then
	echo "usage: $0 golangci-lint-command..." >&2
	exit 2
fi

root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

# The wrapper splits REAL_LINT into words on purpose: it holds a command
# and its arguments, such as "go run module@version".
cat >"$work/golangci-lint" <<'EOF'
#!/bin/sh
if [ "$1" = linters ]; then
	case $LINTERS_FAULT in
	empty) exit 0 ;;
	fail) $REAL_LINT "$@"; exit 1 ;;
	esac
fi
exec $REAL_LINT "$@"
EOF
chmod +x "$work/golangci-lint"
REAL_LINT=$*
export REAL_LINT

status=0
for fault in empty fail; do
	if LINTERS_FAULT=$fault "$root/scripts/check-lint.sh" "$work/golangci-lint" >"$work/out" 2>&1; then
		echo "The proof passed though \"golangci-lint linters\" was made to $fault:"
		cat "$work/out"
		status=1
	elif ! grep -q "Can't list the enabled linters" "$work/out"; then
		echo "The proof failed, but not on the linter list, when \"golangci-lint linters\" was made to $fault:"
		cat "$work/out"
		status=1
	fi
done

if [ "$status" -eq 0 ]; then
	echo "lint proof self-test: it fails when the linter list is empty or its command fails"
fi
exit "$status"
