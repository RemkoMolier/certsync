// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"crypto/elliptic"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/RemkoMolier/certsync/internal/hostkey"
)

func TestEnsureRefusesKeyOthersCanAccess(t *testing.T) {
	t.Parallel()
	primary := groupName(t, os.Getgid())
	gid, ok := supplementaryGroup()
	for _, tt := range []struct {
		name  string
		mode  fs.FileMode
		group string
		why   string
	}{
		{"0644", 0o644, "", "others may access it"},
		{"0604", 0o604, "", "others may access it"},
		{"0601", 0o601, "", "others may access it"},
		{"0660 with its group", 0o660, primary, "its group may do more than read it"},
		{"0610 with its group", 0o610, primary, "its group may do more than read it"},
		{"0640 without a group", 0o640, "", "no group is configured"},
		{"0640 with another group", 0o640, "another", "the configured group is"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.group == "another" {
				if !ok {
					t.Skip("the user is in no group but its primary one")
				}
				tt.group = groupName(t, gid)
			}
			key := newECDSA(t, elliptic.P256())
			data := pkcs8PEM(t, key)
			path := writeKeyFile(t, data, tt.mode)
			before := stateOf(t, path)
			_, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", tt.group)
			if err == nil {
				t.Fatalf("Ensure used a key with mode %04o and group %q, want an error", tt.mode, tt.group)
			}
			msg := err.Error()
			if !strings.Contains(msg, path) {
				t.Errorf("Ensure error = %q, want it to name %s", msg, path)
			}
			// The path holds the test's name, so look for the rest elsewhere.
			rest := strings.ReplaceAll(msg, path, "")
			for _, want := range []string{
				tt.why,
				fmt.Sprintf("mode %04o", tt.mode),
				fmt.Sprintf("owner %d", os.Geteuid()),
				fmt.Sprintf("group %d", os.Getegid()),
			} {
				if !strings.Contains(rest, want) {
					t.Errorf("Ensure error = %q, want it to say %q", msg, want)
				}
			}
			assertNoSecret(t, msg, data, key)
			assertUnchanged(t, path, before)
		})
	}
}

func TestEnsureAcceptsKeyOnlyItsUsersCanRead(t *testing.T) {
	t.Parallel()
	primary := groupName(t, os.Getgid())
	for _, tt := range []struct {
		mode  fs.FileMode
		group string
	}{
		{0o600, ""},
		{0o400, ""},
		{0o600, primary},
		{0o640, primary},
	} {
		key := newECDSA(t, elliptic.P256())
		path := writeKeyFile(t, pkcs8PEM(t, key), tt.mode)
		k, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", tt.group)
		if err != nil {
			t.Errorf("mode %04o, group %q: Ensure: %v", tt.mode, tt.group, err)
		} else if !equal(k.Public(), key.Public()) {
			t.Errorf("mode %04o, group %q: Ensure returned another key", tt.mode, tt.group)
		}
	}
}

func TestEnsureRefusesKeyOfOtherOwner(t *testing.T) {
	t.Parallel()
	path := "/etc/passwd"
	if os.Geteuid() == 0 {
		path = writeKeyFile(t, pkcs8PEM(t, newECDSA(t, elliptic.P256())), 0o600)
		if err := os.Chown(path, 65534, -1); err != nil {
			t.Fatal(err)
		}
	}
	fi, err := os.Stat(path)
	if err != nil || int(fi.Sys().(*syscall.Stat_t).Uid) == os.Geteuid() {
		t.Skipf("no file owned by another user at %s", path)
	}
	owner := fi.Sys().(*syscall.Stat_t).Uid
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("can't read %s: %v", path, err)
	}
	_, err = hostkey.Ensure(path, hostkey.ECDSAP256, "", "")
	if err == nil {
		t.Fatalf("Ensure used %s, owned by %d, want an error", path, owner)
	}
	if want := fmt.Sprintf("it is owned by user %d, not %d", owner, os.Geteuid()); !strings.Contains(err.Error(), want) {
		t.Errorf("Ensure error = %q, want it to say %q", err, want)
	}
	assertNoSecret(t, err.Error(), data, nil)
}

func TestEnsureRefusesOtherThanRegularFile(t *testing.T) {
	t.Parallel()
	for name, create := range map[string]func(path string) error{
		"folder": func(path string) error { return os.Mkdir(path, 0o700) },
		// Opening a FIFO to read waits for a writer, unless it doesn't block.
		"FIFO": func(path string) error { return syscall.Mkfifo(path, 0o600) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "host.key")
			if err := create(path); err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				_, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", "")
				done <- err
			}()
			select {
			case err := <-done:
				if err == nil || !strings.Contains(err.Error(), "not a regular file") {
					t.Errorf("Ensure error = %v, want one saying the path is not a regular file", err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("Ensure hadn't returned after 10 seconds")
			}
		})
	}
}

// TestEnsureRefusesSymlink: the key is certsync's own file, and as root,
// following a link there would let its owner point root at any file.
func TestEnsureRefusesSymlink(t *testing.T) {
	t.Parallel()
	target := writeKeyFile(t, pkcs8PEM(t, newECDSA(t, elliptic.P256())), 0o600)
	before := stateOf(t, target)
	for name, to := range map[string]string{
		"to a key": target,
		"dangling": filepath.Join(t.TempDir(), "missing"),
	} {
		path := filepath.Join(t.TempDir(), "host.key")
		if err := os.Symlink(to, path); err != nil {
			t.Fatal(err)
		}
		_, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", "")
		if err == nil || !strings.Contains(strings.ReplaceAll(err.Error(), path, ""), "is a symbolic link, which certsync doesn't follow") {
			t.Errorf("%s: Ensure error = %v, want one saying the path is a symbolic link", name, err)
		}
		assertOnly(t, path)
		if fi, err := os.Lstat(path); err != nil || fi.Mode().Type() != fs.ModeSymlink {
			t.Errorf("%s: the symlink at the path was replaced", name)
		}
	}
	assertUnchanged(t, target, before)
}
