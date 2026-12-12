#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Checks that every Mermaid block marked with
#   <!-- diagram:NAME:start -->
#   ```mermaid
#   ...
#   ```
#   <!-- diagram:NAME:end -->
# in a Markdown file matches docs/explanation/diagrams/NAME.mmd exactly,
# and that every diagram source is used at least once. The README must
# show the flow diagram.
set -eu

dir=docs/explanation/diagrams
status=0
fail() {
	echo "$1"
	status=1
}

grep -q '^<!-- diagram:flow:start -->$' README.md || fail "README.md: the flow diagram's markers are missing"

for file in $(git ls-files '*.md' '*.mmd'); do
	if grep -q "$(printf '\r')" "$file"; then
		fail "$file: has CR line endings"
	fi
done

used=""
for file in $(git ls-files '*.md'); do
	# One entry per start marker, as LINE:NAME, so each copy is checked on
	# its own, even when a file shows the same diagram twice.
	for entry in $(grep -n '^<!-- diagram:[a-z0-9-]*:start -->$' "$file" |
		sed 's/^\([0-9]*\):<!-- diagram:\([a-z0-9-]*\):start -->$/\1:\2/'); do
		start=${entry%%:*}
		name=${entry#*:}
		used="$used $name"
		source="$dir/$name.mmd"
		if [ ! -f "$source" ]; then
			fail "$file:$start: diagram '$name' has no source $source"
			continue
		fi
		# From this start marker to the first end marker after it.
		section=$(sed -n "$start,\$p" "$file" | sed -n "1,/^<!-- diagram:$name:end -->\$/p")
		if ! printf '%s\n' "$section" | grep -q "^<!-- diagram:$name:end -->\$"; then
			fail "$file:$start: diagram '$name' has no end marker"
			continue
		fi
		if [ "$(printf '%s\n' "$section" | sed -n 2p)" != '```mermaid' ] ||
			[ "$(printf '%s\n' "$section" | tail -n 2 | head -n 1)" != '```' ]; then
			fail "$file:$start: diagram '$name' must be one \`\`\`mermaid block between its markers"
			continue
		fi
		# The trailing x keeps command substitution from dropping trailing
		# newlines, so extra blank lines at the end count as a difference.
		block=$(printf '%s\n' "$section" | sed '1,2d;$d' | sed '$d'; echo x)
		if [ "$block" != "$(cat "$source"; echo x)" ]; then
			fail "$file:$start: diagram '$name' differs from $source"
		fi
	done
done

for source in "$dir"/*.mmd; do
	name=$(basename "$source" .mmd)
	case " $used " in
	*" $name "*) ;;
	*) fail "$source: not shown in any Markdown file" ;;
	esac
done

exit "$status"
