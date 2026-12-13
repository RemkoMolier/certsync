// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package recordname works out a certificate's names, its HASH and the
// names of its records, as docs/standards/record-names.md says. The
// issuer and the client both use it, so they can't disagree.
package recordname

import (
	"crypto/x509"
	"errors"
	"fmt"
	"slices"
	"strings"
)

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

// Names checks a list of names, as a client's config or a CSR gives
// them, and returns them as RN-2 and RN-3 say: lowercased, without
// duplicates, and sorted bytewise. It refuses an empty list, and a name
// that isn't a valid host name (RN-1). An internationalised name must be
// given as its A-label (xn--...).
func Names(names []string) ([]string, error) {
	if len(names) == 0 {
		return nil, ErrNoDNSName
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		n, err := normalise(name)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// normalise lowercases a name, and checks that it is a valid host name:
// labels of 1 to 63 letters, digits and hyphens, none starting or ending
// with a hyphen, apart from a * that is the whole first label and has a
// label after it.
func normalise(name string) (string, error) {
	n := lowerASCII(name)
	labels := strings.Split(n, ".")
	if labels[0] == "*" {
		if len(labels) == 1 {
			return "", invalid(name, "a wildcard needs a label after it")
		}
		labels = labels[1:]
	}
	for _, label := range labels {
		if reason := checkLabel(label); reason != "" {
			return "", invalid(name, reason)
		}
	}
	return n, nil
}

// checkLabel says what is wrong with a lowercased label, if anything.
func checkLabel(label string) string {
	switch {
	case label == "":
		return "it has an empty label"
	case len(label) > 63:
		return fmt.Sprintf("label %q is longer than 63 characters", label)
	case strings.Contains(label, "*"):
		return "a * must be the whole first label"
	case label[0] == '-' || label[len(label)-1] == '-':
		return fmt.Sprintf("label %q starts or ends with a hyphen", label)
	}
	for _, c := range []byte(label) {
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-') {
			return fmt.Sprintf("label %q holds a character other than an ASCII letter, digit or hyphen", label)
		}
	}
	return ""
}

func invalid(name, reason string) error {
	return fmt.Errorf("%q is %w: %s", name, ErrInvalidName, reason)
}

// lowerASCII lowercases only A to Z, so that no other character, such
// as the Kelvin sign, can turn into a valid one.
func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// CSRNames returns the names a parsed CSR asks for.
func CSRNames(csr *x509.CertificateRequest) ([]string, error) {
	return nil, errors.New("not implemented")
}
