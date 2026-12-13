// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Command certsync is a fixture for what only cmd/certsync may do: read
// flags (GO-5) and exit (GO-14).
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	verbose := flag.Bool("v", false, "say more")
	flag.Parse()
	if *verbose {
		_, _ = fmt.Fprintln(os.Stderr, "verbose")
	}
	os.Exit(0)
}
