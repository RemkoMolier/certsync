// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Command certsync gets certificates from Let's Encrypt at home and
// publishes them in DNS, where each edge host fetches its own.
//
// Nothing is implemented yet; this stub only sets out the commands.
package main

import (
	"fmt"
	"io"
	"os"
)

const usage = `usage: certsync <command> [arguments]

commands:
  issuer   order certificates and publish them in DNS
  client   install this host's certificates from DNS
  csr      make a CSR for this host's key
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// run carries out one command and returns the exit status.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		_, _ = fmt.Fprint(stderr, usage)
		return 2
	}
	switch args[0] {
	case "help", "-h", "--help":
		_, _ = fmt.Fprint(stdout, usage)
		return 0
	case "issuer", "client", "csr":
		_, _ = fmt.Fprintf(stderr, "certsync %s: not implemented yet\n", args[0])
		return 1
	default:
		_, _ = fmt.Fprintf(stderr, "certsync: unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}
