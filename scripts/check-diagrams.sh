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
	for name in $(sed -n 's/^<!-- diagram:\([a-z0-9-]*\):start -->$/\1/p' "$file"); do
		used="$used $name"
		source="$dir/$name.mmd"
		if [ ! -f "$source" ]; then
			fail "$file: diagram '$name' has no source $source"
			continue
		fi
		section=$(sed -n "/^<!-- diagram:$name:start -->\$/,/^<!-- diagram:$name:end -->\$/p" "$file")
		if ! printf '%s\n' "$section" | grep -q "^<!-- diagram:$name:end -->\$"; then
			fail "$file: diagram '$name' has no end marker"
			continue
		fi
		if [ "$(printf '%s\n' "$section" | sed -n 2p)" != '```mermaid' ] ||
			[ "$(printf '%s\n' "$section" | tail -n 2 | head -n 1)" != '```' ]; then
			fail "$file: diagram '$name' must be one \`\`\`mermaid block between its markers"
			continue
		fi
		block=$(printf '%s\n' "$section" | sed '1,2d;$d' | sed '$d')
		if [ "$block" != "$(cat "$source")" ]; then
			fail "$file: diagram '$name' differs from $source"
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
