// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package forbidigo

import (
	"net"
	"testing"
)

// A test may listen on loopback, as a fake at an edge (DOD-3), so
// SEC-17's pattern skips test files.
func TestFake(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
}
