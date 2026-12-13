// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package hostkey makes a host's private key.
package hostkey

import (
	"fmt"
	"slices"
	"strings"
)

// Type is a kind of host key, by the name the config uses for it.
type Type string

// The types of host key certsync makes and uses.
const (
	ECDSAP384 Type = "ecdsa-p384"
	ECDSAP256 Type = "ecdsa-p256"
	RSA3072   Type = "rsa-3072"
	RSA4096   Type = "rsa-4096"
)

// Default is the type of a new key when none is configured: ECDSA
// P-384, as Let's Encrypt recommends.
const Default = ECDSAP384

// types lists every allowed type, the default first.
var types = []Type{ECDSAP384, ECDSAP256, RSA3072, RSA4096}

// ParseType returns the type named s, or an error listing the allowed
// types.
func ParseType(s string) (Type, error) {
	t := Type(s)
	if !slices.Contains(types, t) {
		return "", unknownType(s)
	}
	return t, nil
}

func unknownType(s string) error {
	return fmt.Errorf("unknown host key type %q; %s", s, allowed())
}

func allowed() string {
	names := make([]string, len(types))
	for i, t := range types {
		names[i] = string(t)
	}
	return "allowed: " + strings.Join(names, ", ")
}
