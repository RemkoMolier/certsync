// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"bytes"
	"crypto"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/asn1"
	"encoding/pem"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/RemkoMolier/certsync/internal/hostkey"
)

func TestEnsureUsesExistingKey(t *testing.T) {
	t.Parallel()
	p384 := newECDSA(t, elliptic.P384())
	p256 := newECDSA(t, elliptic.P256())
	rsa3072, err := rsa.GenerateKey(rand.Reader, 3072)
	if err != nil {
		t.Fatal(err)
	}
	sec1, err := x509.MarshalECPrivateKey(p256)
	if err != nil {
		t.Fatal(err)
	}
	p256Params, err := asn1.Marshal(asn1.ObjectIdentifier{1, 2, 840, 10045, 3, 1, 7})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		key  crypto.Signer
		data []byte
	}{
		{"configured type", p384, pkcs8PEM(t, p384)},
		{"other allowed type", p256, pkcs8PEM(t, p256)},
		{"SEC 1", p256, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: sec1})},
		{"SEC 1 after EC parameters", p256, append(
			pem.EncodeToMemory(&pem.Block{Type: "EC PARAMETERS", Bytes: p256Params}),
			pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: sec1})...)},
		{"PKCS #1", rsa3072, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsa3072)})},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeKeyFile(t, tt.data, 0o600)
			before := stateOf(t, path)
			k, err := hostkey.Ensure(path, hostkey.ECDSAP384, "", "")
			if err != nil {
				t.Fatalf("Ensure: %v", err)
			}
			if !equal(k.Public(), tt.key.Public()) {
				t.Error("Ensure returned another key than the one in the file")
			}
			assertUnchanged(t, path, before)
			assertOnly(t, path)
		})
	}
}

func TestEnsureRefusesBadKeyFile(t *testing.T) {
	t.Parallel()
	garbage := make([]byte, 512)
	rand.Read(garbage)
	p521 := newECDSA(t, elliptic.P521())
	_, ed, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	rsa2048, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	const encrypted = "its key is encrypted, but certsync needs it unencrypted, protected by its file's owner and mode instead"
	for _, tt := range []struct {
		name string
		key  crypto.Signer
		data []byte
		why  string
	}{
		{"empty", nil, nil, "no PEM block"},
		{"garbage", nil, garbage, "no PEM block"},
		{"other PEM block", nil, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: garbage}), "no PKCS #8, SEC 1 or PKCS #1 key"},
		{"PEM that doesn't parse", nil, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: garbage}), "doesn't parse"},
		// As openssl pkcs8 -topk8 -v2 aes-256-cbc writes it.
		{"PKCS #8 encrypted", nil, pem.EncodeToMemory(&pem.Block{Type: "ENCRYPTED PRIVATE KEY", Bytes: garbage}), encrypted},
		// As openssl ec -aes256 writes it, with the IV in DEK-Info.
		{"OpenSSL encrypted", nil, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Headers: map[string]string{
			"Proc-Type": "4,ENCRYPTED", "DEK-Info": fmt.Sprintf("AES-256-CBC,%X", garbage[:16]),
		}, Bytes: garbage}), encrypted},
		{"ecdsa-p521", p521, pkcs8PEM(t, p521), "ecdsa-p521"},
		{"ed25519", ed, pkcs8PEM(t, ed), "ed25519"},
		{"rsa-2048", rsa2048, pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsa2048)}), "rsa-2048"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			path := writeKeyFile(t, tt.data, 0o600)
			before := stateOf(t, path)
			_, err := hostkey.Ensure(path, hostkey.ECDSAP384, "", "")
			if err == nil {
				t.Fatal("Ensure used the file, want an error")
			}
			// The path holds the test's name, so look for why elsewhere.
			if msg := err.Error(); !strings.Contains(msg, path) || !strings.Contains(strings.ReplaceAll(msg, path, ""), tt.why) {
				t.Errorf("Ensure error = %q, want one naming %s and saying %q", msg, path, tt.why)
			}
			assertNoSecret(t, err.Error(), tt.data, tt.key)
			assertUnchanged(t, path, before)
			assertOnly(t, path)
		})
	}
}

// TestEnsureRefusesHugeKeyFile: a file at the path may be of any size,
// and certsync reads none past its limit, 64 KiB, into memory.
func TestEnsureRefusesHugeKeyFile(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		size int64
		ok   bool
	}{{64 << 10, true}, {64<<10 + 1, false}, {512 << 20, false}} {
		key := newECDSA(t, elliptic.P256())
		path := writeKeyFile(t, pkcs8PEM(t, key), 0o600)
		// The zeros after the key take no space on disk.
		if err := os.Truncate(path, tt.size); err != nil {
			t.Fatal(err)
		}
		k, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", "")
		switch {
		case tt.ok && (err != nil || !equal(k.Public(), key.Public())):
			t.Errorf("%d bytes: Ensure = %v, %v; want the key in the file", tt.size, k, err)
		case !tt.ok && (err == nil || !strings.Contains(err.Error(), fmt.Sprintf("it holds %d bytes, more than the 65536", tt.size))):
			t.Errorf("%d bytes: Ensure error = %v, want one saying the file is too large", tt.size, err)
		}
	}
}

// writeKeyFile writes data to host.key in a new folder, with exactly the
// mode given, and returns its path.
func writeKeyFile(t *testing.T, data []byte, mode fs.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "host.key")
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
	return path
}

type fileState struct {
	data []byte
	info fs.FileInfo
}

func stateOf(t *testing.T, path string) fileState {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fileState{data, info}
}

// assertUnchanged checks that the file at path is the same file, with
// the same contents, mode and time, as before.
func assertUnchanged(t *testing.T, path string, before fileState) {
	t.Helper()
	after := stateOf(t, path)
	if !bytes.Equal(after.data, before.data) || !os.SameFile(after.info, before.info) ||
		after.info.Mode() != before.info.Mode() || !after.info.ModTime().Equal(before.info.ModTime()) {
		t.Errorf("%s was changed", path)
	}
}
