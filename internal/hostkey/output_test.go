// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"math/big"
	"os"
	"path/filepath"
	"strings"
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

// TestKeyPrintsOnlyTypeAndPath covers criterion 5: printing a key, with
// any verb, shows its type and path, never its numbers (SEC-1, STS-7).
func TestKeyPrintsOnlyTypeAndPath(t *testing.T) {
	t.Parallel()
	k, path, data, key := ensureKey(t)
	want := "ecdsa-p256 host key " + path
	if got := k.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		for _, v := range []any{k, *k} {
			got := fmt.Sprintf(verb, v)
			if got != want {
				t.Errorf("Sprintf(%q, %T) = %q, want %q", verb, v, got, want)
			}
			assertNoSecret(t, got, data, key)
		}
	}
	// Inside another value, fmt reaches the key through its methods, or
	// at worst shows the address of its private part.
	for _, v := range []any{struct{ Key *hostkey.Key }{k}, struct{ key hostkey.Key }{*k}} {
		assertNoSecret(t, fmt.Sprintf("%+v", v), data, key)
		assertNoSecret(t, fmt.Sprintf("%#v", v), data, key)
	}
}

func TestKeyLogsOnlyTypeAndPath(t *testing.T) {
	t.Parallel()
	k, path, data, key := ensureKey(t)
	for name, handler := range map[string]func(io.Writer) slog.Handler{
		"JSON": func(w io.Writer) slog.Handler { return slog.NewJSONHandler(w, nil) },
		"text": func(w io.Writer) slog.Handler { return slog.NewTextHandler(w, nil) },
	} {
		var buf bytes.Buffer
		slog.New(handler(&buf)).Info("loaded", "key", k, "value", *k)
		line := buf.String()
		assertNoSecret(t, line, data, key)
		if name != "JSON" {
			if want := "key.type=ecdsa-p256 key.path=" + path; !bytes.Contains(buf.Bytes(), []byte(want)) {
				t.Errorf("text log %q doesn't hold %q", line, want)
			}
			continue
		}
		var got struct{ Key, Value map[string]string }
		if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
			t.Fatalf("JSON log %q: %v", line, err)
		}
		want := map[string]string{"type": "ecdsa-p256", "path": path}
		if !maps.Equal(got.Key, want) || !maps.Equal(got.Value, want) {
			t.Errorf("JSON log %q, want key and value to be %v", line, want)
		}
	}
}

// ensureKey makes a P-256 host key, and returns it with its path, the
// file's contents and the key as read from the file.
func ensureKey(t *testing.T) (*hostkey.Key, string, []byte, crypto.Signer) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "host.key")
	k, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", "")
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return k, path, data, readPKCS8(t, path)
}

// assertNoSecret checks that s holds nothing of a key file's data: no PEM
// label, no run of its base64 or other bytes, and, where the key is
// given, none of its private numbers.
func assertNoSecret(t *testing.T, s string, data []byte, key crypto.Signer) {
	t.Helper()
	if strings.Contains(s, "PRIVATE KEY") {
		t.Errorf("%q holds a PEM label", s)
	}
	var body strings.Builder
	for line := range strings.Lines(string(data)) {
		if !strings.HasPrefix(line, "-----") {
			body.WriteString(strings.TrimSpace(line))
		}
	}
	const run = 12
	for b, i := body.String(), 0; i+run <= len(b); i++ {
		if strings.Contains(s, b[i:i+run]) {
			t.Errorf("%q holds part of the key file", s)
			break
		}
	}
	for _, secret := range privateNumbers(t, key) {
		if strings.Contains(strings.ToLower(s), strings.ToLower(secret)) {
			t.Errorf("%q holds a private number of the key", s)
		}
	}
}

// privateNumbers returns a key's private numbers in decimal and hex.
func privateNumbers(t *testing.T, key crypto.Signer) []string {
	t.Helper()
	var nums []*big.Int
	switch k := key.(type) {
	case *ecdsa.PrivateKey:
		b, err := k.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		nums = append(nums, new(big.Int).SetBytes(b))
	case *rsa.PrivateKey:
		nums = append(nums, k.D)
		nums = append(nums, k.Primes...)
	case ed25519.PrivateKey:
		nums = append(nums, new(big.Int).SetBytes(k.Seed()))
	}
	var out []string
	for _, n := range nums {
		out = append(out, n.String(), n.Text(16), hex.EncodeToString(n.Bytes()))
	}
	return out
}
