// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package usetesting

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTemp(t *testing.T) {
	dir, err := os.MkdirTemp("", "fixture") // want: usetesting
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	if err := os.WriteFile(filepath.Join(t.TempDir(), "f"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestTempFile(t *testing.T) {
	f, err := os.CreateTemp("", "fixture") // want: usetesting
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Remove(f.Name()) })
	_ = f.Close()
	if filepath.Dir(f.Name()) == os.TempDir() { // want: usetesting
		t.Log("in the system's temporary folder")
	}
}
