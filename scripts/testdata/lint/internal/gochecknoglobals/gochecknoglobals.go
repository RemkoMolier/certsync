// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package gochecknoglobals is a fixture for gochecknoglobals (GO-7).
package gochecknoglobals

import (
	"errors"
	"regexp"
)

// ErrNotFound is a sentinel error, which GO-7 allows.
var ErrNotFound = errors.New("not found")

var label = regexp.MustCompile(`^[a-z0-9-]+$`)

//nolint:gochecknoglobals // an immutable table, which GO-7 allows
var kinds = map[string]int{"a": 1}

var count int // want: gochecknoglobals

// Next changes count, which GO-7 forbids.
func Next() int {
	count++
	return count + len(kinds) + len(label.String())
}
