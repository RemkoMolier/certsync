// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"encoding/binary"
	"errors"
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

// TestEnsureSaysWhenProcIsMissing runs only where /proc isn't mounted,
// such as in a user and mount namespace with tmpfs over /proc. The ACL
// calls reach the file through /proc/self/fd, so they fail there.
func TestEnsureSaysWhenProcIsMissing(t *testing.T) {
	t.Parallel()
	if _, err := os.Stat("/proc/self/fd"); err == nil {
		t.Skip("/proc is mounted; run the tests with tmpfs over /proc, such as in a mount namespace, to cover this")
	}
	dir := t.TempDir()
	_, err := hostkey.Ensure(filepath.Join(dir, "host.key"), hostkey.ECDSAP256, "", "")
	if err == nil || !strings.Contains(err.Error(), "/proc/self/fd/") || !strings.Contains(err.Error(), "is /proc mounted?") {
		t.Errorf("Ensure error = %v, want one naming /proc/self/fd and asking whether /proc is mounted", err)
	}
	assertEmpty(t, dir)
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
