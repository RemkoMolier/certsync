// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package hostkey makes a host's private key and reads it back.
//
// The key never leaves the host (SEC-3). Its file belongs to a given
// owner, such as the client's user, and is readable by nobody else, or
// also by a configured group of the services that use it (SEC-4), and a
// new key gets no ACL. certsync makes or uses it as that owner or as
// root. An existing key is never overwritten, and is refused unless the
// owner holds it, when it is a symbolic link, or when anyone else may
// access its file, by its mode or by an access ACL. The package logs
// nothing, and neither its errors nor a printed or logged [Key] hold any
// of the key's contents (SEC-1, STS-7).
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

// Ensure returns the host key at path. If there is none, it first makes
// one of type t. The key belongs to the user named owner, and is readable
// by nobody else, or also by the group named group unless that is empty.
//
// An empty owner means the effective user: the client's user then needs
// no name, which a build without cgo can't look up for users that only
// the name service knows, such as systemd's dynamic users. certsync must
// run as the owner, or as root. As root, it makes a key for another
// owner with that owner's primary group, unless group is given, uses
// only a key that owner holds, and refuses a folder that anyone but root
// and the owner may write. The folders above that one must be writable
// by root alone, which isn't checked: whoever may write them can put a
// link to another folder in its place. Ensure never overwrites a file at
// path, and never follows a symbolic link there, so as root, the owner
// can't point it at another file.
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
	uid, primary, err := lookupOwner(owner)
	if err != nil {
		return nil, err
	}
	gid, err := lookupGroup(group)
	if err != nil {
		return nil, err
	}
	asRoot := false // certsync runs as root for another user
	if euid := os.Geteuid(); euid != uid {
		if euid != 0 {
			return nil, fmt.Errorf("it belongs to user %s, but certsync runs as user %s; certsync must run as the key's owner, or as root", userName(uid), userName(euid))
		}
		asRoot = true
		if err := checkFolder(filepath.Dir(path), uid); err != nil {
			return nil, err
		}
	}
	f, err := openKey(path)
	if errors.Is(err, fs.ErrNotExist) {
		// Run as the owner, certsync owns the new file already, and leaves
		// its group alone when none is configured.
		newUID, newGID, mode := -1, gid, fs.FileMode(0o600)
		if asRoot {
			newUID = uid
			if gid == -1 {
				newGID = primary
			}
		}
		if gid != -1 {
			mode = 0o640
		}
		var k *Key
		if k, err = create(path, t, newUID, newGID, mode); !errors.Is(err, fs.ErrExist) {
			return k, err
		}
		// Another process made the key at the same moment: use that one.
		f, err = openKey(path)
	}
	if err != nil {
		return nil, err
	}
	// Closing a file only read can't lose data (GO-28).
	defer func() { _ = f.Close() }()
	return load(f, uid, gid)
}

// checkFolder refuses the key's folder dir unless only root and user uid
// may write it. Run as root for another user, certsync works in it, and
// anyone else who may write it could swap files there between its steps.
// It opens dir only as a folder, so a FIFO there fails at once instead
// of blocking.
func checkFolder(dir string, uid int) error {
	d, err := os.OpenFile(dir, os.O_RDONLY|syscall.O_DIRECTORY, 0)
	if err != nil {
		return err
	}
	// Closing a folder only read can't lose data (GO-28).
	defer func() { _ = d.Close() }()
	fi, err := d.Stat()
	if err != nil {
		return err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("its folder's owner can't be read")
	}
	acl, err := hasAccessACL(d)
	if err != nil {
		return fmt.Errorf("check its folder for an access ACL: %w", err)
	}
	mode, owner := fi.Mode().Perm(), int(st.Uid)
	if (owner == 0 || owner == uid) && mode&0o022 == 0 && !acl {
		return nil
	}
	return fmt.Errorf("refused, since users other than root and %d may write its folder %s: found mode %04o, owner %d, access ACL %t; want owner 0 or %d, no write for group or others, and no access ACL", uid, dir, mode, owner, acl, uid)
}

// lookupOwner returns the ID of the user named name and of its primary
// group, or, if name is empty, the effective user's ID and -1.
func lookupOwner(name string) (uid, gid int, err error) {
	if name == "" {
		return os.Geteuid(), -1, nil
	}
	u, err := user.Lookup(name)
	if err != nil {
		return 0, 0, fmt.Errorf("look up owner: %v", err)
	}
	if uid, err = strconv.Atoi(u.Uid); err != nil {
		return 0, 0, fmt.Errorf("user %s has ID %q: %v", name, u.Uid, err)
	}
	if gid, err = strconv.Atoi(u.Gid); err != nil {
		return 0, 0, fmt.Errorf("user %s has group ID %q: %v", name, u.Gid, err)
	}
	return uid, gid, nil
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

// openKey opens the file at path to read it. It doesn't block, so a
// FIFO there is refused as not a regular file instead of waited on, and
// it doesn't follow a symbolic link there, which as root would let the
// key's owner point certsync at any file.
func openKey(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if errors.Is(err, syscall.ELOOP) {
		return nil, errors.New("it is a symbolic link, which certsync doesn't follow")
	}
	return f, err
}

// maxSize is the most bytes a key file may hold. The largest key
// certsync makes, RSA 4096 in PEM, takes about 3.3 KiB, so this leaves
// room for a key made by hand, while a huge file at the path can't make
// certsync read it all into memory.
const maxSize = 64 << 10

// load checks who may access the file f, then reads the key in it.
func load(f *os.File, uid, gid int) (*Key, error) {
	if err := checkAccess(f, uid, gid); err != nil {
		return nil, err
	}
	// The file may have grown since its size was checked.
	data, err := io.ReadAll(io.LimitReader(f, maxSize))
	if err != nil {
		return nil, err
	}
	key, t, err := parse(data)
	if err != nil {
		return nil, err
	}
	return &Key{signer: key, typ: t, path: f.Name()}, nil
}

// checkAccess refuses the file f unless it is a regular file of at most
// maxSize bytes, owned by user uid, which nobody else may access but
// group gid, and that only to read it, and which has no access ACL. It
// checks the open file rather than its path, so the file can't be
// swapped between the check and the read.
func checkAccess(f *os.File, uid, gid int) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return errors.New("it is not a regular file")
	}
	if fi.Size() > maxSize {
		return fmt.Errorf("it holds %d bytes, more than the %d of any key certsync reads", fi.Size(), maxSize)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("its owner can't be read")
	}
	acl, err := hasAccessACL(f)
	if err != nil {
		return fmt.Errorf("check for an access ACL: %v", err)
	}
	mode, fileUID, fileGID := fi.Mode().Perm(), int(st.Uid), int(st.Gid)
	var why string
	switch {
	case fileUID != uid:
		why = fmt.Sprintf("it is owned by user %d, not %d", fileUID, uid)
	case mode&0o007 != 0:
		why = "others may access it"
	case mode&0o030 != 0: // the group may write or execute
		why = "its group may do more than read it"
	case mode&0o040 != 0 && gid == -1:
		why = "its group may read it, but no group is configured"
	case mode&0o040 != 0 && fileGID != gid:
		why = fmt.Sprintf("its group may read it, but the configured group is %d", gid)
	case acl:
		why = "it has an access ACL, which may let others access it"
	default:
		return nil
	}
	want := fmt.Sprintf("owner %d, and no access for group or others", uid)
	if gid != -1 {
		want = fmt.Sprintf("owner %d, at most read for group %d, and no access for others", uid, gid)
	}
	return fmt.Errorf("refused, since %s: found mode %04o, owner %d, group %d; want %s", why, mode, fileUID, fileGID, want)
}

// parse returns the key in data, a PEM file in PKCS #8, SEC 1 or
// PKCS #1, and its type, and refuses an encrypted key and a key of a
// type certsync doesn't allow. Its errors never quote the data.
func parse(data []byte) (crypto.Signer, Type, error) {
	block, rest := pem.Decode(data)
	if block != nil && block.Type == "EC PARAMETERS" {
		// openssl ecparam -genkey writes the curve before the key.
		block, _ = pem.Decode(rest)
	}
	if block == nil {
		return nil, "", errors.New("it holds no PEM block")
	}
	// PKCS #8 marks an encrypted key by its block's type, and OpenSSL's
	// older form by a header (RFC 1421). certsync signs unattended, so it
	// has no passphrase to give.
	if block.Type == "ENCRYPTED PRIVATE KEY" || block.Headers["Proc-Type"] == "4,ENCRYPTED" {
		return nil, "", errors.New("its key is encrypted, but certsync needs it unencrypted, protected by its file's owner and mode instead")
	}
	var key any
	var err error
	switch block.Type {
	case "PRIVATE KEY":
		key, err = x509.ParsePKCS8PrivateKey(block.Bytes)
	case "EC PRIVATE KEY":
		key, err = x509.ParseECPrivateKey(block.Bytes)
	case "RSA PRIVATE KEY":
		key, err = x509.ParsePKCS1PrivateKey(block.Bytes)
	default:
		return nil, "", errors.New("its PEM block holds no PKCS #8, SEC 1 or PKCS #1 key")
	}
	if err != nil {
		// The parser's error is left out, in case it ever quotes the data.
		return nil, "", errors.New("its key doesn't parse")
	}
	t, err := typeOf(key)
	if err != nil {
		return nil, "", err
	}
	return key.(crypto.Signer), t, nil
}

// create makes a key of type t and writes it to path through a
// temporary file in the same folder, so path holds either nothing or the
// whole key. It links that file into place rather than renaming it,
// since a link fails where path exists, where a rename would replace a
// key another process made at the same moment. The new file gets owner
// uid and group gid, unless either is -1, and mode mode. A symbolic link
// at path counts as a file there, so create fails rather than follow it.
// After a failure, it removes the temporary file, and its error says so
// where that fails too.
func create(path string, t Type, uid, gid int, mode fs.FileMode) (*Key, error) {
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
	tmp, err := writeTemp(dir, "."+filepath.Base(path)+".*.tmp", data, uid, gid, mode)
	if err != nil {
		return nil, err
	}
	linkErr := os.Link(tmp, path)
	// Removing a name never follows a link, so as root, a link the owner
	// put in place of the temporary file can't make it remove another.
	if err := errors.Join(linkErr, os.Remove(tmp)); err != nil {
		return nil, err
	}
	if err := syncDir(dir); err != nil {
		return nil, err
	}
	return &Key{signer: signer, typ: t, path: path}, nil
}

// writeTemp writes data to a new temporary file in dir and returns its
// name. The file gets owner uid and group gid, unless either is -1, set
// on the open file. Its mode is set explicitly, so the umask doesn't
// matter, and it has no access ACL, which it would get from a default ACL
// on dir. After a failure, it removes the file, and its error says so
// where that fails too.
func writeTemp(dir, pattern string, data []byte, uid, gid int, mode fs.FileMode) (name string, err error) {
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
	if uid != -1 || gid != -1 {
		if err := f.Chown(uid, gid); err != nil {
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

// hasAccessACL reports whether the open file f has an access ACL.
func hasAccessACL(f *os.File) (bool, error) {
	err := onFile(f, func(path string) error {
		_, err := syscall.Getxattr(path, aclAccess, nil)
		return err
	})
	if errors.Is(err, syscall.ENODATA) || errors.Is(err, syscall.EOPNOTSUPP) {
		return false, nil
	}
	return err == nil, err
}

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
