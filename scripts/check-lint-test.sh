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
# It also runs the proof as a hook in a linked worktree would, with git's
# variables pointing at another repository, which must stay untouched.
#
# Usage: scripts/check-lint-test.sh COMMAND..., where COMMAND runs
# golangci-lint.
set -eu

# The victim set-up below must not act on the caller's repository either.
# shellcheck disable=SC2046 # git prints one variable name per line.
unset $(git rev-parse --local-env-vars)

if [ $# -eq 0 ]; then
	echo "usage: $0 golangci-lint-command..." >&2
	exit 2
fi

root=$(cd "$(dirname "$0")/.." && pwd)
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
# dash doesn't run the EXIT trap when a signal ends it, so exit instead.
trap 'exit 129' HUP
trap 'exit 130' INT
trap 'exit 143' TERM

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

# A victim repository stands for the caller's. git's variables point at
# it, its config at a hook, and git's template at another hook, also its
# core.fsmonitor; each hook leaves a mark if it runs.
victim=$work/victim
mkdir -p "$victim" "$work/hooks" "$work/template/hooks"
for hook in "$work/hooks/pre-commit" "$work/template/hooks/pre-commit"; do
	printf '#!/bin/sh\ntouch "%s.ran"\n' "$hook" >"$hook"
	chmod +x "$hook"
done
printf '[core]\n\tfsmonitor = %s\n' "$work/template/hooks/pre-commit" >"$work/template/config"
victimgit() {
	GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1 \
		GIT_AUTHOR_NAME=victim GIT_AUTHOR_EMAIL=victim@example.invalid \
		GIT_COMMITTER_NAME=victim GIT_COMMITTER_EMAIL=victim@example.invalid \
		git -c core.hooksPath=/dev/null -C "$victim" "$@"
}
victimstate() {
	victimgit rev-parse HEAD
	cksum <"$victim/.git/index"
	victimgit status --porcelain
}
victimgit init -q
echo victim >"$victim/file"
victimgit add file
victimgit commit -q -m victim
before=$(victimstate)

cases=$((cases + 1))
if ! GIT_DIR=$victim/.git GIT_INDEX_FILE=$victim/.git/index \
	GIT_CONFIG_PARAMETERS="'core.hookspath'='$work/hooks'" GIT_TEMPLATE_DIR=$work/template \
	"$root/scripts/check-lint.sh" "$work/golangci-lint" >"$work/out" 2>&1; then
	echo "The proof failed with git's variables pointing at another repository:"
	cat "$work/out"
	status=1
fi
if [ "$(victimstate)" != "$before" ]; then
	echo "The proof changed the repository git's variables point at."
	status=1
fi
for mark in "$work/hooks/pre-commit.ran" "$work/template/hooks/pre-commit.ran"; do
	if [ -e "$mark" ]; then
		echo "The proof ran a hook it was given: ${mark%.ran}."
		status=1
	fi
done

if [ "$status" -eq 0 ]; then
	echo "lint proof self-test: the proof fails in each of its $((cases - 1)) faults, and leaves another repository alone"
fi
exit "$status"
