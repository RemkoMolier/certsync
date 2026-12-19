// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package recordname

import (
	"bytes"
	"crypto/x509"
	"encoding/asn1"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The fuzz targets below run their saved inputs in testdata/fuzz/, and
// the shared vectors, with every go test (GO-46).

// isASCII reports whether s holds only ASCII bytes.
func isASCII(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// FuzzNames checks Names against RN-1 to RN-3 as a regular expression
// states them, apart from the code: a name is accepted exactly when it
// is ASCII and, lowercased, a valid host name; it is refused with an
// error that names it; and two names give the same sorted list without
// duplicates in either order (GO-40).
func FuzzNames(f *testing.F) {
	label := `[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?`
	hostName := regexp.MustCompile(`^(\*\.)?` + label + `(\.` + label + `)*$`)
	for _, c := range loadVectors(f).Cases {
		if len(c.DNS) > 0 {
			f.Add(c.DNS[0], c.DNS[len(c.DNS)-1])
		}
	}
	f.Fuzz(func(t *testing.T, a, b string) {
		valid := func(name string) bool { return isASCII(name) && hostName.MatchString(strings.ToLower(name)) }
		for _, name := range []string{a, b} {
			got, err := Names([]string{name})
			if valid(name) {
				if err != nil || !slices.Equal(got, []string{strings.ToLower(name)}) {
					t.Fatalf("Names(%+q) = %+q, %v, want it accepted and lowercased", name, got, err)
				}
			} else if !errors.Is(err, ErrInvalidName) || !strings.Contains(err.Error(), fmt.Sprintf("%+q", name)) {
				t.Fatalf("Names(%+q) = %+q, %v, want %v naming it", name, got, err, ErrInvalidName)
			}
		}
		got, err := Names([]string{a, b})
		reversed, _ := Names([]string{b, a})
		if !valid(a) || !valid(b) {
			if !errors.Is(err, ErrInvalidName) {
				t.Fatalf("Names(%+q, %+q) error = %v, want %v", a, b, err, ErrInvalidName)
			}
			return
		}
		want := []string{strings.ToLower(a), strings.ToLower(b)}
		slices.Sort(want)
		want = slices.Compact(want)
		if err != nil || !slices.Equal(got, want) || !slices.Equal(reversed, want) {
			t.Fatalf("Names(%+q, %+q) = %+q, %v, and %+q in the other order, want %+q", a, b, got, err, reversed, want)
		}
	})
}

// FuzzCSRNames checks what must hold of a CSR that CSRNames accepts. Go's
// x509 package, which the issuer reads it with, finds no IP address,
// email address or URI in it, and its subject alternative name
// extension is exactly Go's dNSNames, written again as primitive
// dNSName entries, so no other kind of name, constructed entry or
// trailing byte is in it. Those names, normalised, are what CSRNames
// returns, with the common name among them. A refusal wraps one of the
// package's sentinels. What lies outside the extension, such as a second
// extensionRequest value or attribute, is for TestCSRNamesHidden.
func FuzzCSRNames(f *testing.F) {
	subjectAltName := asn1.ObjectIdentifier{2, 5, 29, 17}
	for _, c := range loadVectors(f).Cases {
		f.Add(readCSR(f, c).Raw)
	}
	f.Fuzz(func(t *testing.T, der []byte) {
		csr, err := x509.ParseCertificateRequest(der)
		if err != nil {
			return // a CSR Go refuses never reaches CSRNames
		}
		got, err := CSRNames(csr)
		if err != nil {
			for _, kind := range []error{ErrNotDNSName, ErrNoDNSName, ErrCommonName, ErrInvalidName, ErrMalformed} {
				if errors.Is(err, kind) {
					return
				}
			}
			t.Fatalf("CSRNames error = %v, which wraps none of the sentinels", err)
		}
		if n := len(csr.IPAddresses) + len(csr.EmailAddresses) + len(csr.URIs); n > 0 {
			t.Fatalf("CSRNames = %+q, but Go reads %d IP addresses, email addresses or URIs", got, n)
		}
		entries := make([]asn1.RawValue, len(csr.DNSNames))
		for i, name := range csr.DNSNames {
			entries[i] = asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 2, Bytes: []byte(name)}
		}
		dnsNamesOnly, err := asn1.Marshal(entries)
		if err != nil {
			t.Fatal(err)
		}
		for _, ext := range csr.Extensions {
			if ext.Id.Equal(subjectAltName) && !bytes.Equal(ext.Value, dnsNamesOnly) {
				t.Fatalf("CSRNames = %+q, but its subject alternative name extension holds more than Go's dNSNames %+q", got, csr.DNSNames)
			}
		}
		want, err := Names(csr.DNSNames)
		if err != nil || !slices.Equal(got, want) {
			t.Fatalf("CSRNames = %+q, but Go reads the dNSNames %+q", got, csr.DNSNames)
		}
		if cn := csr.Subject.CommonName; cn != "" && !slices.Contains(got, strings.ToLower(cn)) {
			t.Fatalf("CSRNames = %+q, without the common name %+q", got, cn)
		}
	})
}

// FuzzRecordNames checks ChallengeName and IndexName against RN-8 to
// RN-10 as stated here, apart from the code. From a name Names accepts,
// and a zone of ASCII labels of 1 to 63 letters, digits, hyphens and
// underscores, they build NAME.challenge.ZONE and NAME.idx.ZONE, with a
// wildcard's base name and _wildcard, and refuse one longer than 253
// characters. A zone too long for even a one-character name is refused
// as the zone's fault.
func FuzzRecordNames(f *testing.F) {
	zoneLabel := `[a-z0-9_-]{1,63}`
	validZone := regexp.MustCompile(`^` + zoneLabel + `(\.` + zoneLabel + `)*$`)
	v := loadVectors(f)
	for _, c := range v.Cases {
		for _, name := range c.Names {
			f.Add(name, v.Zone)
		}
	}
	builders := []struct {
		function string
		build    func(name, zone string) (string, error)
		middle   string
		label    func(name string) string // the record name's first part
	}{
		{"ChallengeName", ChallengeName, ".challenge.", func(name string) string { return strings.TrimPrefix(name, "*.") }},
		{"IndexName", IndexName, ".idx.", func(name string) string {
			if base, ok := strings.CutPrefix(name, "*."); ok {
				return "_wildcard." + base
			}
			return name
		}},
	}
	f.Fuzz(func(t *testing.T, name, zone string) {
		names, nameErr := Names([]string{name})
		z := strings.ToLower(zone)
		for _, b := range builders {
			got, err := b.build(name, zone)
			var want error
			switch {
			case nameErr != nil:
				want = ErrInvalidName
			case !isASCII(zone) || !validZone.MatchString(z) || len("a"+b.middle+z) > 253:
				want = ErrInvalidZone
			case len(b.label(names[0])+b.middle+z) > 253:
				want = ErrTooLong
			}
			if want != nil {
				if !errors.Is(err, want) {
					t.Fatalf("%s(%+q, %+q) = %q, %v, want %v", b.function, name, zone, got, err, want)
				}
				continue
			}
			if record := b.label(names[0]) + b.middle + z; err != nil || got != record {
				t.Fatalf("%s(%+q, %+q) = %q, %v, want %q", b.function, name, zone, got, err, record)
			}
		}
	})
}
