// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey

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

// ParseType returns the type named s, or an error listing the allowed
// types. It is a stub, so its tests fail.
func ParseType(s string) (Type, error) {
	return "", nil
}
