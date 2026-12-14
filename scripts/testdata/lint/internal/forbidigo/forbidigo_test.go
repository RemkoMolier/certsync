// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package forbidigo

import (
	"log"
	"log/slog"
	"net"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	os.Exit(m.Run()) // want: forbidigo
}

// A test may listen on loopback, as a fake at an edge (DOD-3), so
// SEC-17's pattern skips test files. Each of the other rules has a want
// in this file, so that exclusion can't widen to one of them unnoticed.
func TestFake(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err) // want: forbidigo
	}
	slog.Default().Info("fake listening")        // want: forbidigo
	log.Printf("fake listening on %s", l.Addr()) // want: forbidigo
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
}
