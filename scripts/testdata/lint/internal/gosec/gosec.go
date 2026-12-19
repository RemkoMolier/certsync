// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package gosec is a fixture for gosec's G402 (SEC-11).
package gosec

import "crypto/tls"

// Insecure turns certificate verification off, which SEC-11 forbids.
func Insecure() *tls.Config {
	return &tls.Config{InsecureSkipVerify: true} // want: gosec:G402
}

// Verified keeps it on.
func Verified() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS12}
}
