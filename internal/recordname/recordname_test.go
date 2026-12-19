// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package recordname

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

// vectorDir holds the test vectors that the issuer's and the client's
// tests share, made by scripts/make-recordname-vectors.sh.
const vectorDir = "../../testdata/recordname/"

type vectors struct {
	Zone  string
	Cases []vector
}

// vector is one CSR, with what it should give or the kind of refusal.
type vector struct {
	Case      string
	DNS       []string // the dNSNames in the CSR, as written
	Names     []string
	Hash      string
	KeyHash   string
	Challenge []string // for each of Names
	Index     []string // for each of Names
	Refuse    string   // a kind of refusal, or empty to accept
	Offending string   // what the refusal's error must name
}

// refusal is the error a vector's kind of refusal wraps, or nil for a
// kind it doesn't know.
func refusal(kind string) error {
	switch kind {
	case "not-dns-name":
		return ErrNotDNSName
	case "no-dns-name":
		return ErrNoDNSName
	case "common-name":
		return ErrCommonName
	case "invalid-name":
		return ErrInvalidName
	}
	return nil
}

func loadVectors(t testing.TB) vectors {
	t.Helper()
	data, err := os.ReadFile(vectorDir + "vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var v vectors
	if err := json.Unmarshal(data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

// checkRefusal fails the test unless err is the refusal kind, and
// names offending.
func checkRefusal(t *testing.T, err error, kind, offending string) {
	t.Helper()
	want := refusal(kind)
	if want == nil {
		t.Fatalf("unknown kind of refusal %q", kind)
	}
	if !errors.Is(err, want) {
		t.Fatalf("error = %v, want %v", err, want)
	}
	if !strings.Contains(err.Error(), offending) {
		t.Errorf("error %q doesn't name %q", err, offending)
	}
}

// Criterion 3: the vectors hold a wildcard, an internationalised name,
// duplicate names in another order, and each kind of CSR to refuse.
func TestVectorsCover(t *testing.T) {
	has := map[string]bool{}
	for _, c := range loadVectors(t).Cases {
		has[c.Refuse] = true
		for _, name := range c.Names {
			has["wildcard"] = has["wildcard"] || strings.HasPrefix(name, "*.")
			has["internationalised"] = has["internationalised"] || strings.Contains(name, "xn--")
		}
		if c.Refuse == "" && len(c.DNS) > len(c.Names) && !slices.IsSorted(c.DNS) {
			has["duplicates in another order"] = true
		}
	}
	for _, want := range []string{"wildcard", "internationalised", "duplicates in another order",
		"not-dns-name", "no-dns-name", "common-name", "invalid-name"} {
		if !has[want] {
			t.Errorf("no vector with %s", want)
		}
	}
}

// Criterion 1: a list of names, as a client's config gives them, is
// normalised and checked as RN-1 to RN-3 say.
func TestNames(t *testing.T) {
	label63 := strings.Repeat("a", 63)
	valid := []struct{ in, want []string }{
		{[]string{"www.example.org", "Example.org", "example.org"}, []string{"example.org", "www.example.org"}},
		{[]string{"a.example.org", "a-b.example.org", "1.example.org"}, []string{"1.example.org", "a-b.example.org", "a.example.org"}},
		{[]string{"example.org", "*.Example.org"}, []string{"*.example.org", "example.org"}},
		{[]string{"XN--BCHER-KVA.example.org"}, []string{"xn--bcher-kva.example.org"}},
		{[]string{label63 + ".example.org", "org"}, []string{label63 + ".example.org", "org"}},
	}
	for _, tt := range valid {
		in := slices.Clone(tt.in)
		if got, err := Names(in); err != nil || !slices.Equal(got, tt.want) {
			t.Errorf("Names(%q) = %q, %v, want %q", tt.in, got, err, tt.want)
		}
		if !slices.Equal(in, tt.in) {
			t.Errorf("Names(%q) changed its argument to %q", tt.in, in)
		}
	}
	for _, in := range [][]string{nil, {}} {
		if _, err := Names(in); !errors.Is(err, ErrNoDNSName) {
			t.Errorf("Names(%q) error = %v, want %v", in, err, ErrNoDNSName)
		}
	}
	// \u212a is a Kelvin sign, which Unicode lowercases to an ASCII k.
	for _, bad := range []string{label63 + "a.example.org", "-www.example.org", "www-.example.org",
		"_www.example.org", "a*.example.org", "**.example.org", "www.*.example.org", "*.*.example.org",
		"*", "*.", "example.org.", "www..example.org", ".example.org", "", "www example.org",
		"b\u00fccher.example.org", "\u212aey.example.org"} {
		_, err := Names([]string{"example.org", bad})
		if !errors.Is(err, ErrInvalidName) || !strings.Contains(err.Error(), fmt.Sprintf("%+q", bad)) {
			t.Errorf("Names(%+q) error = %v, want %v naming it", bad, err, ErrInvalidName)
		}
	}
}

// Criterion 1: the vectors' DNS names, as a client would configure
// them, give the same names or the same refusal as their CSRs.
func TestNamesVectors(t *testing.T) {
	for _, c := range loadVectors(t).Cases {
		if c.Refuse != "" && c.Refuse != "invalid-name" && c.Refuse != "no-dns-name" {
			continue // a refusal only a CSR can earn
		}
		t.Run(c.Case, func(t *testing.T) {
			got, err := Names(c.DNS)
			if c.Refuse != "" {
				checkRefusal(t, err, c.Refuse, c.Offending)
				return
			}
			if err != nil || !slices.Equal(got, c.Names) {
				t.Errorf("Names(%q) = %q, %v, want %q", c.DNS, got, err, c.Names)
			}
		})
	}
}

func readCSR(t testing.TB, c vector) *x509.CertificateRequest {
	t.Helper()
	data, err := os.ReadFile(vectorDir + c.Case + ".csr")
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode(data)
	if block == nil || block.Type != "CERTIFICATE REQUEST" {
		t.Fatalf("%s.csr holds no CSR", c.Case)
	}
	csr, err := x509.ParseCertificateRequest(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	return csr
}

// Criterion 1: each vector's CSR gives its names, or is refused as the
// vector says, the way the issuer will read it.
func TestCSRNamesVectors(t *testing.T) {
	for _, c := range loadVectors(t).Cases {
		t.Run(c.Case, func(t *testing.T) {
			csr := readCSR(t, c)
			// The dNSNames Go's x509 package reads, which skips the SANs
			// it has no field for.
			if !slices.Equal(csr.DNSNames, c.DNS) {
				t.Errorf("Go reads the dNSNames %q, want %q", csr.DNSNames, c.DNS)
			}
			got, err := CSRNames(csr)
			if c.Refuse != "" {
				checkRefusal(t, err, c.Refuse, c.Offending)
				return
			}
			if err != nil || !slices.Equal(got, c.Names) {
				t.Errorf("CSRNames = %q, %v, want %q", got, err, c.Names)
			}
		})
	}
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	der, err := asn1.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

// attribute is a CSR attribute with the given values.
func attribute(t *testing.T, oid asn1.ObjectIdentifier, values ...[]byte) asn1.RawValue {
	t.Helper()
	set := make([]asn1.RawValue, len(values))
	for i, v := range values {
		set[i] = asn1.RawValue{FullBytes: v}
	}
	return asn1.RawValue{FullBytes: mustMarshal(t, struct {
		Type   asn1.ObjectIdentifier
		Values []asn1.RawValue `asn1:"set"`
	}{oid, set})}
}

// extensions is an extensionRequest value asking for a subject
// alternative name extension that holds the DER GeneralNames given.
func extensions(t *testing.T, generalNames []byte) []byte {
	t.Helper()
	return mustMarshal(t, []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 17}, Value: generalNames}})
}

// csrFrom makes a CSR that openssl won't write, from a subject and raw
// attributes, signs it with a fresh key (SEC-2), and parses it.
func csrFrom(t *testing.T, subject pkix.RDNSequence, attributes ...asn1.RawValue) *x509.CertificateRequest {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatal(err)
	}
	tbs := mustMarshal(t, struct {
		Version    int
		Subject    asn1.RawValue
		PublicKey  asn1.RawValue
		Attributes []asn1.RawValue `asn1:"tag:0"`
	}{0, asn1.RawValue{FullBytes: mustMarshal(t, subject)}, asn1.RawValue{FullBytes: spki}, attributes})
	digest := sha256.Sum256(tbs)
	signature, err := ecdsa.SignASN1(rand.Reader, key, digest[:])
	if err != nil {
		t.Fatal(err)
	}
	csr, err := x509.ParseCertificateRequest(mustMarshal(t, struct {
		TBS       asn1.RawValue
		Algorithm pkix.AlgorithmIdentifier
		Signature asn1.BitString
	}{asn1.RawValue{FullBytes: tbs}, pkix.AlgorithmIdentifier{Algorithm: asn1.ObjectIdentifier{1, 2, 840, 10045, 4, 3, 2}},
		asn1.BitString{Bytes: signature, BitLength: 8 * len(signature)}}))
	if err != nil {
		t.Fatal(err)
	}
	return csr
}

// Criterion 1: a URI may hold a password, so a refused URI SAN is named
// by its type, and its value stays out of the error (GO-13).
func TestCSRNamesURIValue(t *testing.T) {
	extensionRequest := asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 14}
	uri := asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 6, Bytes: []byte("https://admin:hunter2@example.org/")}
	csr := csrFrom(t, nil, attribute(t, extensionRequest, extensions(t, mustMarshal(t, []asn1.RawValue{uri}))))
	_, err := CSRNames(csr)
	if !errors.Is(err, ErrNotDNSName) || !strings.Contains(err.Error(), "uniformResourceIdentifier") || strings.Contains(err.Error(), "hunter2") {
		t.Errorf("error = %v, want %v naming the URI's type, without its value", err, ErrNotDNSName)
	}
}

// Criterion 1: CSRs whose other names Go's x509 package parses without
// a word, but doesn't show, are refused.
func TestCSRNamesHidden(t *testing.T) {
	extensionRequest := asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 14}
	dnsName := asn1.RawValue{Class: asn1.ClassContextSpecific, Tag: 2, Bytes: []byte("example.org")}
	san := mustMarshal(t, []asn1.RawValue{dnsName})
	plain := attribute(t, extensionRequest, extensions(t, san))
	if got, err := CSRNames(csrFrom(t, nil, plain)); err != nil || !slices.Equal(got, []string{"example.org"}) {
		t.Fatalf("CSRNames of a plain CSR = %q, %v", got, err)
	}
	unknown := asn1.RawValue{Tag: asn1.TagOctetString, Bytes: []byte{0}}
	// Go reads every extensionRequest attribute; openssl only the first.
	keyUsage := mustMarshal(t, []pkix.Extension{{Id: asn1.ObjectIdentifier{2, 5, 29, 15}, Value: []byte{3, 2, 5, 160}}})
	commonName := func(v any) pkix.RDNSequence {
		return pkix.RDNSequence{{{Type: asn1.ObjectIdentifier{2, 5, 4, 3}, Value: v}}}
	}
	visibleString := asn1.RawValue{Tag: 26, Bytes: []byte("example.org")}
	tests := []struct {
		name string
		csr  *x509.CertificateRequest
		err  error  // the kind of refusal
		want string // what the error must name
	}{
		{"a second value in extensionRequest", csrFrom(t, nil,
			attribute(t, extensionRequest, extensions(t, san), extensions(t, san))), ErrMalformed, "extensionRequest"},
		{"two extensionRequest attributes", csrFrom(t, nil,
			attribute(t, extensionRequest, keyUsage), plain), ErrMalformed, "extensionRequest"},
		{"an attribute that doesn't parse", csrFrom(t, nil, plain, asn1.RawValue{FullBytes: []byte{2, 1, 0}}), ErrMalformed, "attribute"},
		{"bytes after the GeneralNames", csrFrom(t, nil,
			attribute(t, extensionRequest, extensions(t, append(san, 0)))), ErrMalformed, "subject alternative name"},
		{"a GeneralName of no known type", csrFrom(t, nil, attribute(t, extensionRequest,
			extensions(t, mustMarshal(t, []asn1.RawValue{dnsName, unknown})))), ErrNotDNSName, "unknown type"},
		{"a common name that isn't a string", csrFrom(t, commonName(42), plain), ErrCommonName, "isn't a string"},
		{"a common name Go doesn't decode", csrFrom(t, commonName(visibleString), plain), ErrCommonName, "isn't a string"},
		{"a CSR that wasn't parsed", &x509.CertificateRequest{}, ErrMalformed, "CSR"},
	}
	for _, tt := range tests {
		_, err := CSRNames(tt.csr)
		if !errors.Is(err, tt.err) || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: error = %v, want %v naming %q", tt.name, err, tt.err, tt.want)
		}
	}
}

// Criterion 2: HASH and KEYHASH as RN-4, RN-5 and RN-11 say, the same
// whether from a CSR, as the issuer works them out, or from the key and
// the names as configured, as the client does.
func TestHashVectors(t *testing.T) {
	for _, c := range loadVectors(t).Cases {
		if c.Refuse != "" {
			continue
		}
		t.Run(c.Case, func(t *testing.T) {
			csr := readCSR(t, c)
			spki, err := x509.MarshalPKIXPublicKey(csr.PublicKey)
			if err != nil || !bytes.Equal(spki, csr.RawSubjectPublicKeyInfo) {
				t.Errorf("MarshalPKIXPublicKey gives other bytes than the CSR's SubjectPublicKeyInfo, %v", err)
			}
			for _, names := range [][]string{c.Names, c.DNS} {
				if got, err := Hash(csr.PublicKey, names); err != nil || got != c.Hash {
					t.Errorf("Hash(key, %q) = %q, %v, want %q", names, got, err, c.Hash)
				}
			}
			if got, err := KeyHash(csr.PublicKey); err != nil || got != c.KeyHash {
				t.Errorf("KeyHash = %q, %v, want %q", got, err, c.KeyHash)
			}
		})
	}
}

func TestHashRefuses(t *testing.T) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Hash(key.Public(), []string{"example.org."}); !errors.Is(err, ErrInvalidName) {
		t.Errorf("Hash of an invalid name: error = %v, want %v", err, ErrInvalidName)
	}
	if _, err := Hash(key.Public(), nil); !errors.Is(err, ErrNoDNSName) {
		t.Errorf("Hash of no names: error = %v, want %v", err, ErrNoDNSName)
	}
	// A private key isn't a public key MarshalPKIXPublicKey can encode.
	// The error says which hash failed (GO-10), and keeps x509's error
	// out of the contract (GO-11).
	if got, err := Hash(key, []string{"example.org"}); err == nil || !strings.Contains(err.Error(), "work out the HASH:") || errors.Unwrap(err) != nil {
		t.Errorf("Hash of a private key = %q, %v, want an error that names the HASH and wraps nothing", got, err)
	}
	if got, err := KeyHash(key); err == nil || !strings.Contains(err.Error(), "work out the KEYHASH:") || errors.Unwrap(err) != nil {
		t.Errorf("KeyHash of a private key = %q, %v, want an error that names the KEYHASH and wraps nothing", got, err)
	}
}

// Criterion 2: the challenge and index names as RN-7 to RN-9 say,
// wildcards included.
func TestRecordNamesVectors(t *testing.T) {
	v := loadVectors(t)
	for _, c := range v.Cases {
		for i, name := range c.Names {
			got, err := ChallengeName(name, v.Zone)
			checkRecordName(t, "ChallengeName", name, got, err, c.Challenge[i])
			got, err = IndexName(name, v.Zone)
			checkRecordName(t, "IndexName", name, got, err, c.Index[i])
		}
	}
	if got, err := IndexName("*.Example.org", v.Zone); err != nil || got != "_wildcard.example.org.idx."+v.Zone {
		t.Errorf("IndexName doesn't normalise: %q, %v", got, err)
	}
	if _, err := ChallengeName("example.org.", v.Zone); !errors.Is(err, ErrInvalidName) {
		t.Errorf("ChallengeName of an invalid name: error = %v, want %v", err, ErrInvalidName)
	}
}

// Criterion 2: the ZONE of RN-8 and RN-9 is lowercased, and refused
// with an error that blames it where a label isn't 1 to 63 ASCII
// letters, digits, hyphens and underscores, so no record name ends in a
// dot, drops the zone or holds a confusable character, and RN-10 counts
// the zone as written to DNS.
func TestRecordNamesZone(t *testing.T) {
	builders := map[string]func(name, zone string) (string, error){"ChallengeName": ChallengeName, "IndexName": IndexName}
	invalid := []string{
		"", ".", "_certsync.example.net.", "._certsync.example.net", "_certsync..example.net",
		strings.Repeat("a", 64) + ".example.net",
		"_certsync.example net",
		"_certsync.example\x00.net",
		"*.example.net",
		"_certsync.\u212aexample.net", // a Kelvin sign, which lowerASCII keeps
	}
	for function, build := range builders {
		for _, zone := range invalid {
			_, err := build("example.org", zone)
			if !errors.Is(err, ErrInvalidZone) || !strings.Contains(err.Error(), fmt.Sprintf("%+q", zone)) {
				t.Errorf("%s(%q, %+q) error = %v, want %v naming the zone", function, "example.org", zone, err, ErrInvalidZone)
			}
		}
	}
	const zone = "_CertSync.Example.NET"
	if got, err := ChallengeName("*.example.org", zone); err != nil || got != "example.org.challenge._certsync.example.net" {
		t.Errorf("ChallengeName(%q, %q) = %q, %v", "*.example.org", zone, got, err)
	}
	if got, err := IndexName("*.example.org", zone); err != nil || got != "_wildcard.example.org.idx._certsync.example.net" {
		t.Errorf("IndexName(%q, %q) = %q, %v", "*.example.org", zone, got, err)
	}
}

// Criterion 2: a zone too long for even the shortest challenge or index
// name, that of a one-character name, is refused with an error that
// blames the zone, not the name, as RN-10 would.
func TestRecordNamesZoneTooLong(t *testing.T) {
	long := strings.Repeat(strings.Repeat("z", 63)+".", 3) // 192 characters
	tests := []struct {
		function string
		build    func(name, zone string) (string, error)
		max      int // the longest zone, 253 less a.challenge. or a.idx.
	}{
		{"ChallengeName", ChallengeName, 241},
		{"IndexName", IndexName, 247},
	}
	for _, tt := range tests {
		zone := long + strings.Repeat("z", tt.max-len(long))
		if got, err := tt.build("a", zone); err != nil || len(got) != 253 {
			t.Errorf("%s with a zone of %d characters: got %d characters, %v, want 253", tt.function, len(zone), len(got), err)
		}
		zone += "z"
		if _, err := tt.build("a", zone); !errors.Is(err, ErrInvalidZone) || !strings.Contains(err.Error(), fmt.Sprintf("%+q", zone)) {
			t.Errorf("%s with a zone of %d characters: error = %v, want %v naming the zone", tt.function, len(zone), err, ErrInvalidZone)
		}
	}
}

// checkRecordName fails the test unless a record name is want, or, where
// want is "too-long", unless RN-10 refused it with an error naming name.
func checkRecordName(t *testing.T, function, name, got string, err error, want string) {
	t.Helper()
	if want == "too-long" {
		if !errors.Is(err, ErrTooLong) || !strings.Contains(err.Error(), name) {
			t.Errorf("%s(%q) error = %v, want %v naming it", function, name, err, ErrTooLong)
		}
	} else if err != nil || got != want {
		t.Errorf("%s(%q) = %q, %v, want %q", function, name, got, err, want)
	}
}

// Criterion 2: RN-10 refuses a name whose challenge or index name would
// be longer than 253 characters, and the error names it.
func TestRecordNamesTooLong(t *testing.T) {
	const zone = "_certsync.example.net"
	long := strings.Repeat(strings.Repeat("a", 63)+".", 3) // 192 characters
	b := func(n int) string { return strings.Repeat("b", n) }
	tests := []struct {
		name  string
		build func(name, zone string) (string, error)
		ok    bool // the record name is 253 characters, rather than 254
	}{
		{long + b(29), ChallengeName, true},
		{long + b(30), ChallengeName, false},
		{"*." + long + b(29), ChallengeName, true},
		{long + b(35), IndexName, true},
		{long + b(36), IndexName, false},
		// _wildcard is 8 characters longer than the * it stands for.
		{"*." + long + b(25), IndexName, true},
		{"*." + long + b(26), IndexName, false},
	}
	for i, tt := range tests {
		got, err := tt.build(tt.name, zone)
		if tt.ok && (err != nil || len(got) != 253) {
			t.Errorf("%d: got %d characters, %v, want 253", i, len(got), err)
		}
		if !tt.ok && (!errors.Is(err, ErrTooLong) || !strings.Contains(err.Error(), tt.name)) {
			t.Errorf("%d: error = %v, want %v naming the name", i, err, ErrTooLong)
		}
	}
}
