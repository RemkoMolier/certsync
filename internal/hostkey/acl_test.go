// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"crypto/elliptic"
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/RemkoMolier/certsync/internal/hostkey"
)

// TestEnsureGivesNewKeyNoACL covers criterion 1: a default ACL on the
// folder must not let anyone else read a new key (SEC-4).
func TestEnsureGivesNewKeyNoACL(t *testing.T) {
	t.Parallel()
	for _, group := range []string{"", groupName(t, os.Getgid())} {
		dir := t.TempDir()
		setACL(t, dir, "system.posix_acl_default", 4)
		path := filepath.Join(dir, "host.key")
		if _, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", group); err != nil {
			t.Fatalf("group %q: Ensure: %v", group, err)
		}
		if n, err := syscall.Getxattr(path, "system.posix_acl_access", nil); !errors.Is(err, syscall.ENODATA) {
			t.Errorf("group %q: the new key has an access ACL (%d bytes, %v), want none", group, n, err)
		}
	}
}

// TestEnsureRefusesKeyWithACL covers criterion 4: an access ACL may let
// others read a key whose mode looks right. Even an ACL whose mask shuts
// its other user out is refused, since a chmod would let that user in.
func TestEnsureRefusesKeyWithACL(t *testing.T) {
	t.Parallel()
	primary := groupName(t, os.Getgid())
	for _, tt := range []struct {
		name  string
		mode  fs.FileMode
		group string
		mask  uint16
	}{
		{"another user may read", 0o640, primary, 4},
		{"another user is masked out", 0o600, "", 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			key := newECDSA(t, elliptic.P256())
			data := pkcs8PEM(t, key)
			path := writeKeyFile(t, data, tt.mode)
			setACL(t, path, "system.posix_acl_access", tt.mask)
			before := stateOf(t, path)
			if before.info.Mode().Perm() != tt.mode {
				t.Fatalf("the ACL left mode %04o, want %04o", before.info.Mode().Perm(), tt.mode)
			}
			_, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", tt.group)
			if err == nil {
				t.Fatal("Ensure used a key with an access ACL, want an error")
			}
			if msg := err.Error(); !strings.Contains(msg, path) || !strings.Contains(msg, "access ACL") {
				t.Errorf("Ensure error = %q, want one naming %s and its access ACL", msg, path)
			}
			assertNoSecret(t, err.Error(), data, key)
			assertUnchanged(t, path, before)
		})
	}
}

// TestEnsureSaysWhenProcIsMissing runs only where /proc isn't mounted,
// such as in a user and mount namespace with tmpfs over /proc. The ACL
// calls reach the file through /proc/self/fd, so they fail there.
func TestEnsureSaysWhenProcIsMissing(t *testing.T) {
	t.Parallel()
	if _, err := os.Stat("/proc/self/fd"); err == nil {
		t.Skip("/proc is mounted; run the tests with tmpfs over /proc, such as in a mount namespace, to cover this")
	}
	for name, data := range map[string][]byte{
		"no key":       nil,
		"existing key": pkcs8PEM(t, newECDSA(t, elliptic.P256())),
	} {
		path := filepath.Join(t.TempDir(), "host.key")
		if data != nil {
			path = writeKeyFile(t, data, 0o600)
		}
		_, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", "")
		if err == nil || !strings.Contains(err.Error(), "/proc/self/fd/") || !strings.Contains(err.Error(), "is /proc mounted?") {
			t.Errorf("%s: Ensure error = %v, want one naming /proc/self/fd and asking whether /proc is mounted", name, err)
		}
		if data == nil {
			assertEmpty(t, filepath.Dir(path))
		}
	}
}

// setACL sets the ACL attr of path to one that lets another user read,
// within mask, and skips the test where the file system has no ACLs.
func setACL(t *testing.T, path, attr string, mask uint16) {
	t.Helper()
	// Linux keeps an ACL as a version, then entries of a tag, permissions
	// and an ID: the owner, another user, the group, the mask, others.
	const undefined = 0xffffffff
	acl := binary.LittleEndian.AppendUint32(nil, 2)
	for _, e := range []struct {
		tag, perm uint16
		id        uint32
	}{
		{0x01, 6, undefined},
		{0x02, 4, uint32(os.Geteuid() + 1)},
		{0x04, 4, undefined},
		{0x10, mask, undefined},
		{0x20, 0, undefined},
	} {
		acl = binary.LittleEndian.AppendUint16(acl, e.tag)
		acl = binary.LittleEndian.AppendUint16(acl, e.perm)
		acl = binary.LittleEndian.AppendUint32(acl, e.id)
	}
	err := syscall.Setxattr(path, attr, acl, 0)
	if errors.Is(err, syscall.EOPNOTSUPP) {
		t.Skipf("the file system of %s has no ACLs, so they can't be tested here", path)
	}
	if err != nil {
		t.Fatalf("set %s on %s: %v", attr, path, err)
	}
}
