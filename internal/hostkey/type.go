// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"fmt"
	"slices"
	"strconv"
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

// types returns every allowed type, the default first.
func types() []Type { return []Type{ECDSAP384, ECDSAP256, RSA3072, RSA4096} }

// ParseType returns the type named s, or an error listing the allowed
// types.
func ParseType(s string) (Type, error) {
	t := Type(s)
	if !slices.Contains(types(), t) {
		return "", unknownType(s)
	}
	return t, nil
}

func unknownType(s string) error {
	return fmt.Errorf("unknown host key type %q; %s", s, allowed())
}

func allowed() string {
	ts := types()
	names := make([]string, len(ts))
	for i, t := range ts {
		names[i] = string(t)
	}
	return "allowed: " + strings.Join(names, ", ")
}

// generate makes a new key of type t.
func generate(t Type) (crypto.Signer, error) {
	switch t {
	case ECDSAP384:
		return ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	case ECDSAP256:
		return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	case RSA3072:
		return rsa.GenerateKey(rand.Reader, 3072)
	case RSA4096:
		return rsa.GenerateKey(rand.Reader, 4096)
	}
	return nil, unknownType(string(t))
}

// typeOf returns the type of key, named as the config names it, or an
// error when certsync doesn't allow it.
func typeOf(key any) (Type, error) {
	var name string
	switch k := key.(type) {
	case *ecdsa.PrivateKey:
		name = "ecdsa-" + strings.ToLower(strings.ReplaceAll(k.Curve.Params().Name, "-", ""))
	case *rsa.PrivateKey:
		name = "rsa-" + strconv.Itoa(k.N.BitLen())
	default:
		name = fmt.Sprintf("%T", key)
	}
	if t := Type(name); slices.Contains(types(), t) {
		return t, nil
	}
	return "", fmt.Errorf("it holds a key of type %s, which certsync doesn't allow; %s", name, allowed())
}
