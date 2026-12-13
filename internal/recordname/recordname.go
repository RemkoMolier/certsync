// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package recordname works out a certificate's names, its HASH and the
// names of its records, as docs/standards/record-names.md says. The
// issuer and the client both use it, so they can't disagree.
package recordname

import "errors"

// The kinds of refusal. Each error that wraps one names the offending
// name or subject alternative name.
var (
	// ErrNotDNSName is a subject alternative name of a type other
	// than dNSName (RN-1).
	ErrNotDNSName = errors.New("not a DNS name")
	// ErrNoDNSName is a CSR or list without any DNS name (RN-1).
	ErrNoDNSName = errors.New("no DNS name")
	// ErrCommonName is a subject common name that is not among the
	// DNS names (RN-1).
	ErrCommonName = errors.New("not among the DNS names")
	// ErrInvalidName is a name that isn't a valid host name (RN-1).
	ErrInvalidName = errors.New("not a valid host name")
)

// Names checks a list of names and returns them normalised.
func Names(names []string) ([]string, error) {
	return nil, errors.New("not implemented")
}
