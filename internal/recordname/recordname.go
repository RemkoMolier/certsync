// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package recordname works out a certificate's names, its HASH and the
// names of its records, as docs/standards/record-names.md says. The
// issuer and the client will both use it, so they can't disagree.
package recordname

import (
	"crypto"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/hex"
	"errors"
	"fmt"
	"net/netip"
	"slices"
	"strings"
)

// The kinds of refusal. Each error that wraps one names the offending
// name or subject alternative name.
var (
	// ErrNotDNSName is a subject alternative name of a type other
	// than dNSName (RN-1).
	ErrNotDNSName = errors.New("not a DNS name")
	// ErrNoDNSName is a CSR or list without any DNS name (RN-1).
	ErrNoDNSName = errors.New("no DNS name")
	// ErrCommonName is a subject common name that is not among the
	// DNS names (RN-1).
	ErrCommonName = errors.New("not among the DNS names")
	// ErrInvalidName is a name that isn't a valid host name (RN-1).
	ErrInvalidName = errors.New("not a valid host name")
	// ErrMalformed is a CSR that Go's x509 package parses, but whose
	// attributes or subject alternative name extension can't be read in
	// full, or with an extensionRequest attribute that doesn't hold
	// exactly one value, or more than one such attribute. A caller can
	// count it as a CSR that doesn't parse. A subject alternative name or
	// common name that parsers read differently, such as a constructed
	// dNSName, is refused under RN-1 instead.
	ErrMalformed = errors.New("malformed CSR")
	// ErrTooLong is a name whose challenge or index name would be
	// longer than 253 characters (RN-10).
	ErrTooLong = errors.New("longer than 253 characters")
	// ErrInvalidZone is an issuer's zone that is empty or has an empty
	// label.
	ErrInvalidZone = errors.New("not a valid zone")
)

// Names checks a list of names, as a client's config or a CSR gives
// them, and returns them as RN-2 and RN-3 say: lowercased, without
// duplicates, and sorted bytewise. It refuses an empty list, and a name
// that isn't a valid host name (RN-1). An internationalised name must be
// given as its A-label (xn--...).
func Names(names []string) ([]string, error) {
	if len(names) == 0 {
		return nil, ErrNoDNSName
	}
	out := make([]string, 0, len(names))
	for _, name := range names {
		n, err := normalise(name)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	slices.Sort(out)
	return slices.Compact(out), nil
}

// normalise lowercases a name, and checks that it is a valid host name:
// labels of 1 to 63 letters, digits and hyphens, none starting or ending
// with a hyphen, apart from a * that is the whole first label and has a
// label after it.
func normalise(name string) (string, error) {
	n := lowerASCII(name)
	labels := strings.Split(n, ".")
	if labels[0] == "*" {
		if len(labels) == 1 {
			return "", invalid(name, "a wildcard needs a label after it")
		}
		labels = labels[1:]
	}
	for _, label := range labels {
		if reason := checkLabel(label); reason != "" {
			return "", invalid(name, reason)
		}
	}
	return n, nil
}

// checkLabel says what is wrong with a lowercased label, if anything.
func checkLabel(label string) string {
	switch {
	case label == "":
		return "it has an empty label"
	case len(label) > 63:
		return fmt.Sprintf("label %+q is longer than 63 characters", label)
	case strings.Contains(label, "*"):
		return "a * must be the whole first label"
	case label[0] == '-' || label[len(label)-1] == '-':
		return fmt.Sprintf("label %+q starts or ends with a hyphen", label)
	}
	for _, c := range []byte(label) {
		if !('a' <= c && c <= 'z' || '0' <= c && c <= '9' || c == '-') {
			return fmt.Sprintf("label %+q holds a character other than an ASCII letter, digit or hyphen", label)
		}
	}
	return ""
}

func invalid(name, reason string) error {
	return fmt.Errorf("%+q is %w: %s", name, ErrInvalidName, reason)
}

// lowerASCII lowercases only A to Z, so that no other character, such
// as the Kelvin sign, can turn into a valid one.
func lowerASCII(s string) string {
	b := []byte(s)
	for i, c := range b {
		if 'A' <= c && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// CSRNames returns the names a parsed CSR asks for, as RN-1 to RN-3
// say: its subject alternative names, which must all be DNS names,
// checked and normalised by Names. Every subject common name must be
// among them.
//
// It reads the subject alternative names itself, since Go's x509
// package skips those it has no field for, such as an otherName or a
// constructed dNSName. For the same reason it refuses a CSR with an
// attribute that doesn't parse, which x509 skips, with an
// extensionRequest attribute that holds more than one value, of which
// x509 reads only the first, or with more than one extensionRequest
// attribute, of which openssl shows only the first.
func CSRNames(csr *x509.CertificateRequest) ([]string, error) {
	if err := checkAttributes(csr.RawTBSCertificateRequest); err != nil {
		return nil, err
	}
	subjectAltName := asn1.ObjectIdentifier{2, 5, 29, 17}
	var dnsNames []string
	for _, ext := range csr.Extensions {
		if !ext.Id.Equal(subjectAltName) {
			continue
		}
		var sans []asn1.RawValue
		if rest, err := asn1.Unmarshal(ext.Value, &sans); err != nil || len(rest) > 0 {
			return nil, fmt.Errorf("%w: its subject alternative name extension doesn't parse", ErrMalformed)
		}
		for _, san := range sans {
			if san.Class != asn1.ClassContextSpecific || san.Tag != 2 || san.IsCompound {
				return nil, fmt.Errorf("subject alternative name %s is %w", describe(san), ErrNotDNSName)
			}
			dnsNames = append(dnsNames, string(san.Bytes))
		}
	}
	names, err := Names(dnsNames)
	if err != nil {
		return nil, err
	}
	commonName := asn1.ObjectIdentifier{2, 5, 4, 3}
	for _, atv := range csr.Subject.Names {
		if !atv.Type.Equal(commonName) {
			continue
		}
		cn, ok := atv.Value.(string)
		if !ok {
			return nil, fmt.Errorf("a common name that isn't a string is %w", ErrCommonName)
		}
		if _, found := slices.BinarySearch(names, lowerASCII(cn)); !found {
			return nil, fmt.Errorf("common name %+q is %w", cn, ErrCommonName)
		}
	}
	return names, nil
}

// checkAttributes refuses the attributes CSRNames would not see in full.
func checkAttributes(tbs []byte) error {
	var req struct {
		Version    int
		Subject    asn1.RawValue
		PublicKey  asn1.RawValue
		Attributes []asn1.RawValue `asn1:"tag:0"`
	}
	if _, err := asn1.Unmarshal(tbs, &req); err != nil {
		return fmt.Errorf("%w: %v", ErrMalformed, err)
	}
	extensionRequest := asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 14}
	requests := 0
	for _, raw := range req.Attributes {
		var attr struct {
			Type   asn1.ObjectIdentifier
			Values []asn1.RawValue `asn1:"set"`
		}
		if rest, err := asn1.Unmarshal(raw.FullBytes, &attr); err != nil || len(rest) > 0 {
			return fmt.Errorf("%w: an attribute doesn't parse", ErrMalformed)
		}
		if !attr.Type.Equal(extensionRequest) {
			continue
		}
		requests++
		if len(attr.Values) != 1 {
			return fmt.Errorf("%w: its extensionRequest attribute holds %d values, not 1", ErrMalformed, len(attr.Values))
		}
	}
	if requests > 1 {
		return fmt.Errorf("%w: it has %d extensionRequest attributes, not 1", ErrMalformed, requests)
	}
	return nil
}

// describe names a subject alternative name that isn't a dNSName, with
// its value where that is an email address or an IP address. Any other
// is named by its type only, such as a URI, which may hold a password
// that must not reach an error (GO-13).
func describe(san asn1.RawValue) string {
	// The types of GeneralName in RFC 5280, by their tag.
	types := [...]string{"otherName", "rfc822Name", "dNSName", "x400Address",
		"directoryName", "ediPartyName", "uniformResourceIdentifier", "iPAddress", "registeredID"}
	if san.Class != asn1.ClassContextSpecific || san.Tag >= len(types) {
		return fmt.Sprintf("of unknown type (class %d, tag %d)", san.Class, san.Tag)
	}
	name := types[san.Tag]
	switch {
	case san.Tag == 2: // a primitive one is a DNS name
		return "constructed " + name
	case san.IsCompound:
		return name
	case san.Tag == 1:
		return fmt.Sprintf("%s %+q", name, san.Bytes)
	case san.Tag == 7:
		if ip, ok := netip.AddrFromSlice(san.Bytes); ok {
			return name + " " + ip.String()
		}
	}
	return name
}

// Hash returns the HASH of a certificate for a public key and names, as
// RN-4 and RN-5 say: the first 16 bytes of SHA-256 over the key's DER
// SubjectPublicKeyInfo, then the names joined by newlines, in lowercase
// hexadecimal. It checks and normalises the names with Names first, so
// a caller can't get another HASH by passing them otherwise.
//
// The key is encoded by x509.MarshalPKIXPublicKey, so the issuer, with
// a CSR's key, and the client, with its own, hash the same bytes.
func Hash(pub crypto.PublicKey, names []string) (string, error) {
	names, err := Names(names)
	if err != nil {
		return "", err
	}
	return hash(pub, []byte(strings.Join(names, "\n")))
}

// KeyHash returns the KEYHASH of a public key, as RN-11 says: the first
// 16 bytes of SHA-256 over its DER SubjectPublicKeyInfo, in lowercase
// hexadecimal.
func KeyHash(pub crypto.PublicKey) (string, error) {
	return hash(pub, nil)
}

// hash is the first 16 bytes of SHA-256 over the key's DER
// SubjectPublicKeyInfo and the suffix, in lowercase hexadecimal.
func hash(pub crypto.PublicKey, suffix []byte) (string, error) {
	spki, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(append(spki, suffix...))
	return hex.EncodeToString(sum[:16]), nil
}

// ChallengeName returns NAME.challenge.ZONE, where a name's challenge
// is answered, and where a wildcard uses its base name (RN-8). The zone
// is the issuer's, such as _certsync.example.net. It is lowercased, and
// refused if it is empty or has an empty label, as a dot at either end
// gives.
func ChallengeName(name, zone string) (string, error) {
	n, z, err := recordParts(name, zone)
	if err != nil {
		return "", err
	}
	return limit("challenge", name, strings.TrimPrefix(n, "*.")+".challenge."+z)
}

// IndexName returns NAME.idx.ZONE, where the PTR records of a name's
// certificates are, and where a wildcard's * is written _wildcard
// (RN-9). It checks the zone as ChallengeName does.
func IndexName(name, zone string) (string, error) {
	n, z, err := recordParts(name, zone)
	if err != nil {
		return "", err
	}
	if rest, ok := strings.CutPrefix(n, "*."); ok {
		n = "_wildcard." + rest
	}
	return limit("index", name, n+".idx."+z)
}

// recordParts normalises a name and the issuer's zone for a record name.
func recordParts(name, zone string) (n, z string, err error) {
	if n, err = normalise(name); err != nil {
		return "", "", err
	}
	z = lowerASCII(zone)
	if slices.Contains(strings.Split(z, "."), "") {
		return "", "", fmt.Errorf("%+q is %w: it is empty or has an empty label", zone, ErrInvalidZone)
	}
	return n, z, nil
}

// limit refuses a record name longer than 253 characters (RN-10).
func limit(kind, name, recordName string) (string, error) {
	if len(recordName) > 253 {
		return "", fmt.Errorf("the %s name of %+q is %w", kind, name, ErrTooLong)
	}
	return recordName, nil
}
