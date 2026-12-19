// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Command certsync is a fixture for what only cmd/certsync may do: read
// flags (GO-5) and exit (GO-14). Each of forbidigo's other rules has a
// want here, so its exclusion for cmd/ can't widen to one of them
// unnoticed.
package main

import (
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net"
	"os"
)

func main() {
	verbose := flag.Bool("v", false, "say more")
	flag.Parse()
	if *verbose {
		_, _ = fmt.Fprintln(os.Stderr, "verbose")
	}
	if flag.NArg() > 0 {
		log.Fatal("takes no arguments") // want: forbidigo
	}
	_, _ = net.Listen("tcp", "127.0.0.1:0") // want: forbidigo
	slog.Default().Info("listening")        // want: forbidigo
	log.Printf("done")                      // want: forbidigo
	os.Exit(0)
}
