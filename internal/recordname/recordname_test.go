// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package recordname

import (
	"encoding/json"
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
	Refuse    string   // a key of refusals, or empty to accept
	Offending string   // what the refusal's error must name
}

var refusals = map[string]error{
	"not-dns-name": ErrNotDNSName,
	"no-dns-name":  ErrNoDNSName,
	"common-name":  ErrCommonName,
	"invalid-name": ErrInvalidName,
}

func loadVectors(t *testing.T) vectors {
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
	want, ok := refusals[kind]
	if !ok {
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
		if !errors.Is(err, ErrInvalidName) || !strings.Contains(err.Error(), fmt.Sprintf("%q", bad)) {
			t.Errorf("Names(%q) error = %v, want %v naming it", bad, err, ErrInvalidName)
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
