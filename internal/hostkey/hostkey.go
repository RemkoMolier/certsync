// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package hostkey makes a host's private key.
package hostkey

import (
	"crypto"
	"errors"
	"io"
)

// Key is a host's private key, as a [crypto.Signer].
type Key struct {
	signer crypto.Signer
}

// Public returns the key's public half.
func (k Key) Public() crypto.PublicKey { return k.signer.Public() }

// Sign signs digest with the key, as [crypto.Signer] describes.
func (k Key) Sign(random io.Reader, digest []byte, opts crypto.SignerOpts) ([]byte, error) {
	return k.signer.Sign(random, digest, opts)
}

// Ensure makes a host key of type t at path. It is a stub, so its tests
// fail.
func Ensure(path string, t Type, owner, group string) (*Key, error) {
	return nil, errors.New("not made yet")
}
