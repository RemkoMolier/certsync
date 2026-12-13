// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package nolintlint is a fixture for nolintlint (GO-4).
package nolintlint

var unexplained int /* want: nolintlint */ //nolint:gochecknoglobals

var unspecific int /* want: nolintlint */ //nolint // names no linter

//nolint:gochecknoglobals // an immutable table, explained
var table = map[string]int{"a": 1}

// Sum uses the globals, so they aren't unused.
func Sum() int {
	return unexplained + unspecific + table["a"] //nolint:errcheck // nothing to suppress. want: nolintlint
}
