// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package is stands in for matryer/is, so depguard's fixture can import it
// without the real library.
package is

import "testing"

// I stands in for is.I.
type I struct{ t *testing.T }

// New stands in for is.New.
func New(t *testing.T) *I { return &I{t: t} }

// Equal stands in for is.I.Equal.
func (i *I) Equal(a, b any) {
	i.t.Helper()
	if a != b {
		i.t.Fatalf("%v != %v", a, b)
	}
}
