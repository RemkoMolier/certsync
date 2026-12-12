#!/bin/sh
# SPDX-FileCopyrightText: The certsync authors
# SPDX-License-Identifier: Apache-2.0
#
# Creates or updates every label in .github/labels.json, with the
# GitHub CLI. Labels not in the file are left alone.
set -eu

file="${1:-.github/labels.json}"

# Check and read the whole file first: in a pipeline, a missing, empty or
# malformed file would fail only jq, and the run would still succeed.
jq -e 'type == "array"' "$file" >/dev/null
labels=$(jq -c '.[]' "$file")

printf '%s\n' "$labels" | while read -r label; do
	[ -n "$label" ] || continue
	name=$(printf '%s' "$label" | jq -r .name)
	color=$(printf '%s' "$label" | jq -r .color)
	description=$(printf '%s' "$label" | jq -r .description)
	gh label create "$name" --color "$color" --description "$description" --force
done
