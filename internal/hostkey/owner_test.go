// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"crypto/elliptic"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/RemkoMolier/certsync/internal/hostkey"
)

// The key belongs to a named owner, and certsync runs as that owner, as
// the maintainer decided on #52 (option A).

func TestEnsureForItsOwner(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "host.key")
	me := userName(t, os.Geteuid())
	k, err := hostkey.Ensure(path, hostkey.ECDSAP256, me, "")
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	assertFile(t, path, 0o600, -1)
	again, err := hostkey.Ensure(path, hostkey.ECDSAP256, me, "")
	if err != nil || !equal(again.Public(), k.Public()) {
		t.Errorf("Ensure again = %v, %v; want the same key", again, err)
	}
}

func TestEnsureRefusesOwnerItRunsNotAs(t *testing.T) {
	t.Parallel()
	other := userName(t, 0)
	if os.Geteuid() == 0 {
		// Root is refused too, for another user's key.
		other = userName(t, 65534)
	}
	for name, data := range map[string][]byte{
		"no key":       nil,
		"existing key": pkcs8PEM(t, newECDSA(t, elliptic.P256())),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := filepath.Join(dir, "host.key")
			if data != nil {
				if err := os.WriteFile(path, data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, err := hostkey.Ensure(path, hostkey.ECDSAP256, other, "")
			if err == nil {
				t.Fatalf("Ensure for user %s, run as user %d, succeeded; want an error", other, os.Geteuid())
			}
			// The path holds the test's name, so look for the users elsewhere.
			rest := strings.ReplaceAll(err.Error(), path, "")
			for _, want := range []string{other, strconv.Itoa(os.Geteuid()), "must run as the key's owner"} {
				if !strings.Contains(rest, want) {
					t.Errorf("Ensure error = %q, want it to say %q", err, want)
				}
			}
			if data == nil {
				assertEmpty(t, dir)
			}
		})
	}
}

func userName(t *testing.T, uid int) string {
	t.Helper()
	u, err := user.LookupId(strconv.Itoa(uid))
	if err != nil {
		t.Skipf("user %d has no name: %v", uid, err)
	}
	return u.Username
}
