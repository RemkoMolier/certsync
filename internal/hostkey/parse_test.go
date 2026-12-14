// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"regexp"
	"testing"
)

// FuzzParse feeds parse any file (GO-46). It must not panic, a key it
// returns must be of the type it names, and an error must quote nothing
// of the data (GO-13): no byte that isn't printable ASCII, and no run of
// base64 as long as a line of a PEM body or a header's value, such as an
// IV, would leave. The saved inputs in testdata/fuzz hold no key (SEC-1);
// the keys below are made fresh (SEC-2).
func FuzzParse(f *testing.F) {
	p256, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		f.Fatal(err)
	}
	pkcs8, err := x509.MarshalPKCS8PrivateKey(p256)
	if err != nil {
		f.Fatal(err)
	}
	sec1, err := x509.MarshalECPrivateKey(p256)
	if err != nil {
		f.Fatal(err)
	}
	rsa2048, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		f.Fatal(err)
	}
	f.Add(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: pkcs8}))
	f.Add(pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: sec1}))
	f.Add(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(rsa2048)}))
	curves := map[Type]elliptic.Curve{ECDSAP384: elliptic.P384(), ECDSAP256: elliptic.P256()}
	bits := map[Type]int{RSA3072: 3072, RSA4096: 4096}
	quotes := regexp.MustCompile(`[^ -~]|[A-Za-z0-9+/=]{16}`)
	f.Fuzz(func(t *testing.T, data []byte) {
		key, typ, err := parse(data)
		if err != nil {
			if key != nil || typ != "" {
				t.Errorf("parse returned a key, of type %q, with its error", typ)
			}
			if msg := err.Error(); quotes.MatchString(msg) {
				t.Errorf("parse error %q may quote the data", msg)
			}
			return
		}
		var ok bool
		switch pub := key.Public().(type) {
		case *ecdsa.PublicKey:
			ok = pub.Curve == curves[typ]
		case *rsa.PublicKey:
			ok = pub.N.BitLen() == bits[typ]
		}
		if !ok {
			t.Errorf("parse returned a %T as type %q", key, typ)
		}
	})
}
