// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package hostkey_test

import (
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"io/fs"
	"os"
	"os/user"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"

	"github.com/RemkoMolier/certsync/internal/hostkey"
)

// Every key in these tests is made at run time (SEC-2).

func TestEnsureMakesKeyOfEachType(t *testing.T) {
	t.Parallel()
	for _, typ := range []hostkey.Type{hostkey.ECDSAP384, hostkey.ECDSAP256, hostkey.RSA3072, hostkey.RSA4096} {
		t.Run(string(typ), func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "host.key")
			k, err := hostkey.Ensure(path, typ, "", "")
			if err != nil {
				t.Fatalf("Ensure: %v", err)
			}
			if got := describe(k.Public()); got != string(typ) {
				t.Errorf("made a %s key, want %s", got, typ)
			}
			if !equal(readPKCS8(t, path).Public(), k.Public()) {
				t.Error("the key in the file isn't the key returned")
			}
			assertFile(t, path, 0o600, -1)
			assertOnly(t, path)
		})
	}
}

func TestEnsureMakesP384ByDefault(t *testing.T) {
	t.Parallel()
	k, err := hostkey.Ensure(filepath.Join(t.TempDir(), "host.key"), hostkey.Default, "", "")
	if err != nil {
		t.Fatalf("Ensure: %v", err)
	}
	if got := describe(k.Public()); got != "ecdsa-p384" {
		t.Errorf("default made a %s key, want ecdsa-p384", got)
	}
}

func TestEnsureMakesKeyForGroup(t *testing.T) {
	t.Parallel()
	groups := map[string]int{"primary": os.Getgid()}
	if gid, ok := supplementaryGroup(); ok {
		groups["supplementary"] = gid
	}
	for name, gid := range groups {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "host.key")
			if _, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", groupName(t, gid)); err != nil {
				t.Fatalf("Ensure: %v", err)
			}
			assertFile(t, path, 0o640, gid)
			assertOnly(t, path)
		})
	}
}

// TestEnsureModeIgnoresUmask changes the process's umask, so it must not
// run in parallel with any other test.
func TestEnsureModeIgnoresUmask(t *testing.T) {
	group := groupName(t, os.Getgid())
	for _, umask := range []int{0, 0o277} {
		for _, tt := range []struct {
			group string
			mode  fs.FileMode
		}{{"", 0o600}, {group, 0o640}} {
			dir := t.TempDir()
			old := syscall.Umask(umask)
			_, err := hostkey.Ensure(filepath.Join(dir, "host.key"), hostkey.ECDSAP256, "", tt.group)
			syscall.Umask(old)
			if err != nil {
				t.Fatalf("umask %04o, group %q: Ensure: %v", umask, tt.group, err)
			}
			assertFile(t, filepath.Join(dir, "host.key"), tt.mode, -1)
		}
	}
}

func TestEnsureRefusesUnknownType(t *testing.T) {
	t.Parallel()
	for _, typ := range []hostkey.Type{"", "rsa-2048", "ecdsa-p521", "ed25519"} {
		dir := t.TempDir()
		path := filepath.Join(dir, "host.key")
		_, err := hostkey.Ensure(path, typ, "", "")
		if err == nil {
			t.Errorf("Ensure(%q) made a key, want an error", typ)
			continue
		}
		for _, allowed := range allowedTypes() {
			if !strings.Contains(err.Error(), allowed) {
				t.Errorf("Ensure(%q) error %q doesn't list %s", typ, err, allowed)
			}
		}
		assertEmpty(t, dir)
	}
}

func TestEnsureRefusesUnknownGroup(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "host.key")
	_, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", "certsync-test-no-such-group")
	if err == nil || !strings.Contains(err.Error(), "certsync-test-no-such-group") || !strings.Contains(err.Error(), path) {
		t.Errorf("Ensure error = %v, want one naming the group and the path", err)
	}
	assertEmpty(t, dir)
}

func TestEnsureLeavesNoTemporaryFileOnFailure(t *testing.T) {
	t.Parallel()
	t.Run("dangling symlink at the path", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		path := filepath.Join(dir, "host.key")
		if err := os.Symlink(filepath.Join(dir, "missing"), path); err != nil {
			t.Fatal(err)
		}
		if _, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", ""); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("Ensure error = %v, want one naming the path", err)
		}
		assertOnly(t, path)
		if fi, err := os.Lstat(path); err != nil || fi.Mode().Type() != fs.ModeSymlink {
			t.Errorf("the symlink at the path was replaced")
		}
	})
	t.Run("group the user is not in", func(t *testing.T) {
		t.Parallel()
		if os.Geteuid() == 0 {
			t.Skip("root may give a file any group")
		}
		if groups, _ := os.Getgroups(); os.Getgid() == 0 || slices.Contains(groups, 0) {
			t.Skip("the user is in group 0")
		}
		dir := t.TempDir()
		path := filepath.Join(dir, "host.key")
		if _, err := hostkey.Ensure(path, hostkey.ECDSAP256, "", groupName(t, 0)); err == nil || !strings.Contains(err.Error(), path) {
			t.Errorf("Ensure error = %v, want one naming the path", err)
		}
		assertEmpty(t, dir)
	})
}

// TestEnsureRefusesExistingFile covers criterion 3 while certsync uses
// no existing key: whatever is at the path is refused and left as it was.
func TestEnsureRefusesExistingFile(t *testing.T) {
	t.Parallel()
	data := pkcs8PEM(t, newECDSA(t, elliptic.P256()))
	for name, create := range map[string]func(path string) error{
		"key":    func(path string) error { return os.WriteFile(path, data, 0o600) },
		"folder": func(path string) error { return os.Mkdir(path, 0o700) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			path := filepath.Join(t.TempDir(), "host.key")
			if err := create(path); err != nil {
				t.Fatal(err)
			}
			before, err := os.Lstat(path)
			if err != nil {
				t.Fatal(err)
			}
			_, err = hostkey.Ensure(path, hostkey.ECDSAP256, "", "")
			// The path holds the test's name, so look for the reason elsewhere.
			if err == nil || !strings.Contains(err.Error(), path) || !strings.Contains(strings.ReplaceAll(err.Error(), path, ""), "never overwrites") {
				t.Errorf("Ensure error = %v, want one naming the path and saying certsync never overwrites a key", err)
			}
			after, err := os.Lstat(path)
			if err != nil || !os.SameFile(before, after) || after.Mode() != before.Mode() || !after.ModTime().Equal(before.ModTime()) {
				t.Errorf("the %s at the path was changed", name)
			}
			assertOnly(t, path)
		})
	}
}

// TestEnsureConcurrently: of processes that make the key at once, one
// writes it and the others are refused, so none overwrites another's.
func TestEnsureConcurrently(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "host.key")
	const n = 8
	keys := make([]*hostkey.Key, n)
	errs := make([]error, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			keys[i], errs[i] = hostkey.Ensure(path, hostkey.ECDSAP256, "", "")
		})
	}
	close(start)
	wg.Wait()
	stored := readPKCS8(t, path)
	made := 0
	for i := range n {
		switch {
		case errs[i] == nil:
			made++
			if !equal(keys[i].Public(), stored.Public()) {
				t.Errorf("Ensure %d returned another key than the one in the file", i)
			}
		case !strings.Contains(errs[i].Error(), "never overwrites"):
			t.Errorf("Ensure %d: %v; want a key, or a refusal of the one another made", i, errs[i])
		}
	}
	if made != 1 {
		t.Errorf("%d of %d calls made a key, want 1", made, n)
	}
	assertOnly(t, path)
}

// describe names a public key's type as hostkey.Type does, so that
// other types read the same way, such as ecdsa-p521 or rsa-2048.
func describe(pub crypto.PublicKey) string {
	switch p := pub.(type) {
	case *ecdsa.PublicKey:
		return "ecdsa-" + strings.ToLower(strings.ReplaceAll(p.Curve.Params().Name, "-", ""))
	case *rsa.PublicKey:
		return "rsa-" + strconv.Itoa(p.N.BitLen())
	}
	return fmt.Sprintf("%T", pub)
}

// readPKCS8 reads the key at path, which must be PKCS #8 in PEM.
func readPKCS8(t *testing.T, path string) crypto.Signer {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	block, rest := pem.Decode(data)
	if block == nil || block.Type != "PRIVATE KEY" || len(rest) > 0 {
		t.Fatalf("%s doesn't hold exactly one PKCS #8 PEM block", path)
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return key.(crypto.Signer)
}

func newECDSA(t *testing.T, curve elliptic.Curve) *ecdsa.PrivateKey {
	t.Helper()
	k, err := ecdsa.GenerateKey(curve, rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return k
}

func pkcs8PEM(t *testing.T, key crypto.Signer) []byte {
	t.Helper()
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
}

func equal(a, b crypto.PublicKey) bool {
	return a.(interface{ Equal(crypto.PublicKey) bool }).Equal(b)
}

// assertFile checks that the file at path has exactly the mode given, is
// owned by the effective user, and, unless gid is -1, has that group.
func assertFile(t *testing.T, path string, mode fs.FileMode, gid int) {
	t.Helper()
	fi, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !fi.Mode().IsRegular() || fi.Mode().Perm() != mode || fi.Mode()&(fs.ModeSetuid|fs.ModeSetgid|fs.ModeSticky) != 0 {
		t.Errorf("%s has mode %v, want a regular file with %v", path, fi.Mode(), mode)
	}
	st := fi.Sys().(*syscall.Stat_t)
	if int(st.Uid) != os.Geteuid() {
		t.Errorf("%s is owned by %d, want %d", path, st.Uid, os.Geteuid())
	}
	if gid != -1 && int(st.Gid) != gid {
		t.Errorf("%s has group %d, want %d", path, st.Gid, gid)
	}
}

// assertOnly checks that path is the only entry in its folder, so no
// temporary file was left behind.
func assertOnly(t *testing.T, path string) {
	t.Helper()
	if got := names(t, filepath.Dir(path)); !slices.Equal(got, []string{filepath.Base(path)}) {
		t.Errorf("folder holds %q, want only %q", got, filepath.Base(path))
	}
}

func assertEmpty(t *testing.T, dir string) {
	t.Helper()
	if got := names(t, dir); len(got) > 0 {
		t.Errorf("folder holds %q, want nothing", got)
	}
}

func names(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	return names
}

func groupName(t *testing.T, gid int) string {
	t.Helper()
	g, err := user.LookupGroupId(strconv.Itoa(gid))
	if err != nil {
		t.Skipf("group %d has no name: %v", gid, err)
	}
	return g.Name
}

// supplementaryGroup returns a group the user is in other than its
// primary group, which an unprivileged user may give its own files.
func supplementaryGroup() (int, bool) {
	groups, _ := os.Getgroups()
	for _, gid := range groups {
		if gid != os.Getgid() {
			if _, err := user.LookupGroupId(strconv.Itoa(gid)); err == nil {
				return gid, true
			}
		}
	}
	return 0, false
}
