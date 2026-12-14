// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package errcheck is a fixture for errcheck (GO-28).
package errcheck

import (
	"fmt"
	"io"
	"os"
)

// Save drops the errors from Sync and Close, which decide whether the
// data was persisted.
func Save(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		return err
	}
	f.Sync()  // want: errcheck
	f.Close() // want: errcheck
	return nil
}

// SaveChecked returns them.
func SaveChecked(f *os.File, data []byte) error {
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// Secret redacts itself (GO-19). A Formatter can't report a failed write,
// so errcheck leaves these writes alone.
type Secret struct{ value string }

// Format writes a placeholder whatever the verb.
func (s Secret) Format(f fmt.State, _ rune) {
	io.WriteString(f, "[redacted]")
	fmt.Fprint(f, "")
	fmt.Fprintf(f, "")
	f.Write(nil)
}

// Len uses the value.
func (s Secret) Len() int { return len(s.value) }
