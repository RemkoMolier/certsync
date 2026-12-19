// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/RemkoMolier/certsync/internal/hostkey"
)

// allowedTypes returns the names of the allowed types, written out here
// rather than taken from the package.
func allowedTypes() []string {
	return []string{"ecdsa-p384", "ecdsa-p256", "rsa-3072", "rsa-4096"}
}

func TestParseType(t *testing.T) {
	t.Parallel()
	for _, tt := range []struct {
		in   string
		want hostkey.Type
	}{
		{"ecdsa-p384", hostkey.ECDSAP384},
		{"ecdsa-p256", hostkey.ECDSAP256},
		{"rsa-3072", hostkey.RSA3072},
		{"rsa-4096", hostkey.RSA4096},
	} {
		got, err := hostkey.ParseType(tt.in)
		if err != nil || got != tt.want {
			t.Errorf("ParseType(%q) = %q, %v; want %q, nil", tt.in, got, err, tt.want)
		}
	}
}

func TestParseTypeRefusesOthers(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"", "rsa-2048", "rsa-1024", "rsa-8192", "ecdsa-p521", "ed25519", "ECDSA-P384", " ecdsa-p384", "rsa-4096 "} {
		got, err := hostkey.ParseType(in)
		if err == nil {
			t.Errorf("ParseType(%q) = %q, nil; want an error", in, got)
			continue
		}
		msg := err.Error()
		if !strings.Contains(msg, strconv.Quote(in)) {
			t.Errorf("ParseType(%q) error %q doesn't name the value", in, msg)
		}
		for _, allowed := range allowedTypes() {
			if !strings.Contains(msg, allowed) {
				t.Errorf("ParseType(%q) error %q doesn't list %s", in, msg, allowed)
			}
		}
	}
}
