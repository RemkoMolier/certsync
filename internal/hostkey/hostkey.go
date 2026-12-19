// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package hostkey makes a host's private key.
//
// The key never leaves the host (SEC-3). Its file belongs to the user
// certsync runs as, and is readable by nobody else, or also by a
// configured group of the services that use it (SEC-4), and a new key
// gets no ACL. A file already at the key's path is never overwritten,
// and is refused until certsync can use an existing key. The package
// logs nothing, and neither its errors nor a printed or logged [Key]
// hold any of the key's contents (SEC-1, STS-7).
package hostkey

import (
	"crypto"
	"crypto/x509"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"syscall"
)

// Key is a host's private key, as a [crypto.Signer]. Printing or logging
// it shows only its type and path, never its numbers (SEC-1, STS-7).
type Key struct {
	signer crypto.Signer
	typ    Type
	path   string
}

// Public returns the key's public half.
func (k Key) Public() crypto.PublicKey { return k.signer.Public() }

// Sign signs digest with the key, as [crypto.Signer] describes.
func (k Key) Sign(random io.Reader, digest []byte, opts crypto.SignerOpts) ([]byte, error) {
	return k.signer.Sign(random, digest, opts)
}

// String names the key's type and path.
func (k Key) String() string { return fmt.Sprintf("%s host key %s", k.typ, k.path) }

// Format prints the key as String does, whatever the verb, so no verb
// prints its numbers.
func (k Key) Format(f fmt.State, verb rune) { io.WriteString(f, k.String()) }

// LogValue logs the key as its type and path.
func (k Key) LogValue() slog.Value {
	return slog.GroupValue(slog.String("type", string(k.typ)), slog.String("path", k.path))
}

// errExists refuses a file already at the key's path.
var errExists = errors.New("a file is there already; certsync never overwrites a key, and using an existing one isn't supported yet")

// Ensure makes a host key of type t at path, and returns it. The key
// belongs to the user named owner, and is readable by nobody else, or
// also by the group named group unless that is empty.
//
// An empty owner means the effective user: the client's user then needs
// no name, which a build without cgo can't look up for users that only
// the name service knows, such as systemd's dynamic users. certsync must
// run as the owner. Ensure never overwrites a file at path, and refuses
// one until certsync can use an existing key.
func Ensure(path string, t Type, owner, group string) (*Key, error) {
	k, err := ensure(path, t, owner, group)
	if err != nil {
		return nil, fmt.Errorf("host key %s: %v", path, err)
	}
	return k, nil
}

func ensure(path string, t Type, owner, group string) (*Key, error) {
	if _, err := ParseType(string(t)); err != nil {
		return nil, err
	}
	uid, err := lookupOwner(owner)
	if err != nil {
		return nil, err
	}
	gid, err := lookupGroup(group)
	if err != nil {
		return nil, err
	}
	if euid := os.Geteuid(); euid != uid {
		return nil, fmt.Errorf("it belongs to user %s, but certsync runs as user %s; certsync must run as the key's owner", userName(uid), userName(euid))
	}
	if _, err := os.Lstat(path); err == nil {
		return nil, errExists
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	// certsync owns the new file already, and leaves its group alone when
	// none is configured.
	mode := fs.FileMode(0o600)
	if gid != -1 {
		mode = 0o640
	}
	k, err := create(path, t, gid, mode)
	if errors.Is(err, fs.ErrExist) {
		// Another process made a key at the same moment.
		return nil, errExists
	}
	return k, err
}

// lookupOwner returns the ID of the user named name, or, if name is
// empty, the effective user's ID.
func lookupOwner(name string) (int, error) {
	if name == "" {
		return os.Geteuid(), nil
	}
	u, err := user.Lookup(name)
	if err != nil {
		return 0, fmt.Errorf("look up owner: %v", err)
	}
	uid, err := strconv.Atoi(u.Uid)
	if err != nil {
		return 0, fmt.Errorf("user %s has ID %q: %v", name, u.Uid, err)
	}
	return uid, nil
}

// lookupGroup returns the ID of the group named name, or -1 if name is
// empty.
func lookupGroup(name string) (int, error) {
	if name == "" {
		return -1, nil
	}
	g, err := user.LookupGroup(name)
	if err != nil {
		return 0, fmt.Errorf("look up group: %v", err)
	}
	gid, err := strconv.Atoi(g.Gid)
	if err != nil {
		return 0, fmt.Errorf("group %s has ID %q: %v", name, g.Gid, err)
	}
	return gid, nil
}

// userName names the user with ID uid, by name too where it has one.
func userName(uid int) string {
	if u, err := user.LookupId(strconv.Itoa(uid)); err == nil {
		return fmt.Sprintf("%s (%d)", u.Username, uid)
	}
	return strconv.Itoa(uid)
}

// create makes a key of type t and writes it to path through a
// temporary file in the same folder, so path holds either nothing or the
// whole key. It links that file into place rather than renaming it,
// since a link fails where path exists, where a rename would replace a
// key another process made at the same moment. The new file gets group
// gid, unless that is -1, and mode mode. A symbolic link at path counts
// as a file there, so create fails rather than follow it. After a
// failure, it removes the temporary file, and its error says so where
// that fails too.
func create(path string, t Type, gid int, mode fs.FileMode) (*Key, error) {
	signer, err := generate(t)
	if err != nil {
		return nil, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(signer)
	if err != nil {
		return nil, err
	}
	data := pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})
	dir := filepath.Dir(path)
	tmp, err := writeTemp(dir, "."+filepath.Base(path)+".*.tmp", data, gid, mode)
	if err != nil {
		return nil, err
	}
	linkErr := os.Link(tmp, path)
	if err := errors.Join(linkErr, os.Remove(tmp)); err != nil {
		return nil, err
	}
	if err := syncDir(dir); err != nil {
		return nil, err
	}
	return &Key{signer: signer, typ: t, path: path}, nil
}

// writeTemp writes data to a new temporary file in dir and returns its
// name. The file gets group gid, unless that is -1, set on the open file.
// Its mode is set explicitly, so the umask doesn't matter, and it has no
// access ACL, which it would get from a default ACL on dir. After a
// failure, it removes the file, and its error says so where that fails
// too.
func writeTemp(dir, pattern string, data []byte, gid int, mode fs.FileMode) (name string, err error) {
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return "", err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			err = errors.Join(err, os.Remove(f.Name()))
		}
	}()
	err = onFile(f, func(path string) error { return syscall.Removexattr(path, aclAccess) })
	if err != nil && !errors.Is(err, syscall.ENODATA) && !errors.Is(err, syscall.EOPNOTSUPP) {
		return "", err
	}
	if gid != -1 {
		if err := f.Chown(-1, gid); err != nil {
			return "", err
		}
	}
	if err := f.Chmod(mode); err != nil {
		return "", err
	}
	if _, err := f.Write(data); err != nil {
		return "", err
	}
	if err := f.Sync(); err != nil {
		return "", err
	}
	return f.Name(), nil
}

// aclAccess is the extended attribute that holds a file's access ACL.
const aclAccess = "system.posix_acl_access"

// onFile calls fn with a path to the open file f itself, through /proc,
// for the system calls package syscall offers only by path. Where that
// path doesn't exist, /proc isn't mounted, and the error says so.
func onFile(f *os.File, fn func(path string) error) error {
	rc, err := f.SyscallConn()
	if err != nil {
		return err
	}
	var path string
	var fnErr error
	if err := rc.Control(func(fd uintptr) {
		path = "/proc/self/fd/" + strconv.Itoa(int(fd))
		fnErr = fn(path)
	}); err != nil {
		return err
	}
	if errors.Is(fnErr, fs.ErrNotExist) {
		return fmt.Errorf("%s: %v; is /proc mounted?", path, fnErr)
	}
	return fnErr
}

// syncDir makes a change to the entries of dir durable.
func syncDir(dir string) error {
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	err = d.Sync()
	if cerr := d.Close(); err == nil {
		err = cerr
	}
	return err
}
