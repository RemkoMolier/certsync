#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Tests scripts/check-lint.sh itself: the proof must fail, not pass, when
# it can't tell which linters are enabled (DOD-2), and when a setting
# would let make lint pass on findings. It runs the proof with a
# golangci-lint that works, but with one fault:
# - "golangci-lint linters" lists nothing, or lists the linters and then
#   fails;
# - "golangci-lint run" gets a flag that stands for such a setting in
#   .golangci.yml: run.issues-exit-code 0, issues.new, new-from-rev or
#   new-from-merge-base.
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

# The wrapper splits REAL_LINT and RUN_FAULT into words on purpose: they
# hold a command and its arguments, such as "go run module@version".
cat >"$work/golangci-lint" <<'EOF'
#!/bin/sh
case $1 in
linters)
	case $LINTERS_FAULT in
	empty) exit 0 ;;
	fail) $REAL_LINT "$@"; exit 1 ;;
	esac
	;;
run)
	if [ -n "$RUN_FAULT" ]; then
		shift
		exec $REAL_LINT run $RUN_FAULT "$@"
	fi
	;;
esac
exec $REAL_LINT "$@"
EOF
chmod +x "$work/golangci-lint"
REAL_LINT=$*
LINTERS_FAULT=
RUN_FAULT=
export REAL_LINT LINTERS_FAULT RUN_FAULT

status=0
cases=0

# expect FAULT MESSAGE: with the fault set in the environment, the proof
# must fail, and say MESSAGE.
expect() {
	cases=$((cases + 1))
	if "$root/scripts/check-lint.sh" "$work/golangci-lint" >"$work/out" 2>&1; then
		echo "The proof passed with $1:"
		cat "$work/out"
		status=1
	elif ! grep -q "$2" "$work/out"; then
		echo "The proof failed with $1, but didn't say \"$2\":"
		cat "$work/out"
		status=1
	fi
}

LINTERS_FAULT=empty
expect '"golangci-lint linters" listing nothing' "Can't list the enabled linters"
LINTERS_FAULT=fail
expect '"golangci-lint linters" failing after it lists' "Can't list the enabled linters"
LINTERS_FAULT=

RUN_FAULT=--issues-exit-code=0
expect "run.issues-exit-code 0" "exited 0, not 1"
for RUN_FAULT in --new --new-from-rev=HEAD --new-from-merge-base=main; do
	expect "$RUN_FAULT" "Not caught"
done
RUN_FAULT=

if [ "$status" -eq 0 ]; then
	echo "lint proof self-test: the proof fails in each of its $cases faults"
fi
exit "$status"
