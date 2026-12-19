// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package assert stands in for testify's, so depguard's fixture can
// import it without the real library.
package assert

import "testing"

// Equal stands in for testify's assert.Equal.
func Equal(t *testing.T, want, got any) bool {
	t.Helper()
	return want == got
}
