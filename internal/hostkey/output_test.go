// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"crypto"
	"crypto/rand"
	"crypto/x509"
	"path/filepath"
	"testing"

	"github.com/RemkoMolier/certsync/internal/hostkey"
)

var _ crypto.Signer = (*hostkey.Key)(nil)

func TestKeySigns(t *testing.T) {
	t.Parallel()
	k, err := hostkey.Ensure(filepath.Join(t.TempDir(), "host.key"), hostkey.ECDSAP256, "", "")
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	der, err := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{DNSNames: []string{"host.example.org"}}, k)
	if err != nil {
		t.Fatalf("make a CSR: %v", err)
	}
	csr, err := x509.ParseCertificateRequest(der)
	if err != nil {
		t.Fatal(err)
	}
	if err := csr.CheckSignature(); err != nil || !equal(csr.PublicKey, k.Public()) {
		t.Errorf("the CSR isn't signed by the host key: %v", err)
	}
}
