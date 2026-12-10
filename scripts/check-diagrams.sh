#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Checks that every Mermaid block marked with
#   <!-- diagram:NAME:start --> ... <!-- diagram:NAME:end -->
# in a Markdown file matches docs/explanation/diagrams/NAME.mmd exactly.
set -eu

dir=docs/explanation/diagrams
status=0

for file in $(git ls-files '*.md'); do
	for name in $(sed -n 's/^<!-- diagram:\([a-z0-9-]*\):start -->$/\1/p' "$file"); do
		source="$dir/$name.mmd"
		if [ ! -f "$source" ]; then
			echo "$file: diagram '$name' has no source $source"
			status=1
			continue
		fi
		block=$(sed -n "/^<!-- diagram:$name:start -->\$/,/^<!-- diagram:$name:end -->\$/p" "$file" |
			sed '1,2d;$d' | sed '$d')
		if [ "$block" != "$(cat "$source")" ]; then
			echo "$file: diagram '$name' differs from $source"
			status=1
		fi
	done
done

exit "$status"
