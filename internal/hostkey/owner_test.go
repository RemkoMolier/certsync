// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"crypto/elliptic"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/RemkoMolier/certsync/internal/hostkey"
)

// The key belongs to a named owner, and certsync runs as that owner or
// as root, as the maintainer decided on #52 (option A).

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
	if os.Geteuid() == 0 {
		t.Skip("root may make and use a key for any user")
	}
	other := userName(t, 0)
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

// TestEnsureAsRootForOwner runs only as root, such as in a user
// namespace: `unshare --map-auto --map-root-user` with the test binary.
func TestEnsureAsRootForOwner(t *testing.T) {
	t.Parallel()
	if os.Geteuid() != 0 {
		t.Skip("only root may make or use a key for another user; run the tests as root, such as in a user namespace, to cover this")
	}
	u, err := user.Lookup("nobody")
	if err != nil {
		t.Skipf("no user nobody to own the key: %v", err)
	}
	uid, _ := strconv.Atoi(u.Uid)
	primary, _ := strconv.Atoi(u.Gid)
	rootGroup := groupName(t, 0)
	// A group the new file has from neither root nor its owner.
	otherGroup, otherGID := "", 0
	for gid := 1; gid < 1000 && otherGroup == ""; gid++ {
		if g, err := user.LookupGroupId(strconv.Itoa(gid)); err == nil && gid != primary {
			otherGroup, otherGID = g.Name, gid
		}
	}
	if otherGroup == "" {
		t.Skip("no group but 0 and nobody's to give the key")
	}

	t.Run("makes the key as its owner", func(t *testing.T) {
		t.Parallel()
		for _, tt := range []struct {
			group string
			mode  fs.FileMode
			gid   int
		}{{"", 0o600, primary}, {rootGroup, 0o640, 0}, {otherGroup, 0o640, otherGID}} {
			path := filepath.Join(t.TempDir(), "host.key")
			if _, err := hostkey.Ensure(path, hostkey.ECDSAP256, u.Username, tt.group); err != nil {
				t.Fatalf("group %q: Ensure: %v", tt.group, err)
			}
			fi, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			st := fi.Sys().(*syscall.Stat_t)
			if fi.Mode() != tt.mode || int(st.Uid) != uid || int(st.Gid) != tt.gid {
				t.Errorf("group %q: made %v, owner %d, group %d; want %v, owner %d, group %d", tt.group, fi.Mode(), st.Uid, st.Gid, tt.mode, uid, tt.gid)
			}
			assertOnly(t, path)
		}
	})
	t.Run("accepts a key its owner holds", func(t *testing.T) {
		t.Parallel()
		key := newECDSA(t, elliptic.P256())
		path := writeKeyFile(t, pkcs8PEM(t, key), 0o600)
		if err := os.Chown(path, uid, primary); err != nil {
			t.Fatal(err)
		}
		k, err := hostkey.Ensure(path, hostkey.ECDSAP256, u.Username, "")
		if err != nil || !equal(k.Public(), key.Public()) {
			t.Errorf("Ensure = %v, %v; want the key its owner holds", k, err)
		}
	})
	t.Run("refuses a folder others may write", func(t *testing.T) {
		t.Parallel()
		for _, tt := range []struct {
			name  string
			owner int
			mode  fs.FileMode
			acl   bool
			ok    bool
		}{
			{"root's, 0700", 0, 0o700, false, true},
			{"the owner's, 0755", uid, 0o755, false, true},
			{"root's, group may write", 0, 0o770, false, false},
			{"root's, others may write", 0, 0o757, false, false},
			{"root's, sticky, all may write", 0, 0o1777, false, false},
			{"root's, with an access ACL", 0, 0o700, true, false},
			{"another user's", 1, 0o700, false, false},
		} {
			dir := t.TempDir()
			if err := os.Chown(dir, tt.owner, 0); err != nil {
				t.Fatal(err)
			}
			if err := os.Chmod(dir, tt.mode); err != nil {
				t.Fatal(err)
			}
			if tt.acl {
				// It lets another user read the folder, but no one write it.
				setACL(t, dir, "system.posix_acl_access", 4)
			}
			_, err := hostkey.Ensure(filepath.Join(dir, "host.key"), hostkey.ECDSAP256, u.Username, "")
			if tt.ok && err != nil {
				t.Errorf("%s: Ensure: %v", tt.name, err)
			}
			if !tt.ok {
				if err == nil || !strings.Contains(err.Error(), "may write its folder "+dir) {
					t.Errorf("%s: Ensure error = %v, want one saying others may write its folder %s", tt.name, err, dir)
				}
				assertEmpty(t, dir)
			}
		}
	})
	t.Run("refuses a folder that is a FIFO", func(t *testing.T) {
		t.Parallel()
		dir := filepath.Join(t.TempDir(), "keys")
		if err := syscall.Mkfifo(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := hostkey.Ensure(filepath.Join(dir, "host.key"), hostkey.ECDSAP256, u.Username, "")
			done <- err
		}()
		select {
		case err := <-done:
			if err == nil || !strings.Contains(err.Error(), dir+": not a directory") {
				t.Errorf("Ensure error = %v, want one saying its folder is not a folder", err)
			}
		case <-time.After(10 * time.Second):
			t.Fatal("Ensure hadn't returned after 10 seconds")
		}
	})
	t.Run("refuses a key root holds", func(t *testing.T) {
		t.Parallel()
		key := newECDSA(t, elliptic.P256())
		data := pkcs8PEM(t, key)
		path := writeKeyFile(t, data, 0o600)
		_, err := hostkey.Ensure(path, hostkey.ECDSAP256, u.Username, "")
		if want := fmt.Sprintf("it is owned by user 0, not %d", uid); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("Ensure error = %v, want it to say %q", err, want)
		}
		assertNoSecret(t, err.Error(), data, key)
	})
}

func userName(t *testing.T, uid int) string {
	t.Helper()
	u, err := user.LookupId(strconv.Itoa(uid))
	if err != nil {
		t.Skipf("user %d has no name: %v", uid, err)
	}
	return u.Username
}
