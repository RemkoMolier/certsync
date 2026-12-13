// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package depguard is a fixture for depguard: only cmd/certsync reads
// flags (GO-5), and tests use the standard library's testing packages
// only (GO-41).
package depguard

import (
	"flag" // want: depguard
	"strings"
)

// Name reads a flag, which only cmd/certsync may do.
func Name() string { return strings.TrimSpace(flag.Arg(0)) }
