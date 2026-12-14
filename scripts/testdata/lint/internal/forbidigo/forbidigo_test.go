// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package forbidigo

import (
	"log"
	"net"
	"testing"
)

// A test may listen on loopback, as a fake at an edge (DOD-3), so
// SEC-17's pattern skips test files. The other patterns still hold in
// tests, so that exclusion can't widen unnoticed.
func TestFake(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	log.Printf("fake listening on %s", l.Addr()) // want: forbidigo
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
}
