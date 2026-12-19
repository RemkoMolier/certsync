// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package errorlint is a fixture for errorlint (GO-11, GO-12).
package errorlint

import (
	"errors"
	"fmt"
	"io/fs"
)

// ErrGone is part of Wrap's contract.
var ErrGone = errors.New("gone")

// Is compares with ==, which GO-12 forbids.
func Is(err error) bool {
	return err == ErrGone // want: errorlint
}

// As asserts the type, which GO-12 forbids.
func As(err error) bool {
	_, ok := err.(*fs.PathError) // want: errorlint
	return ok
}

// Wrap uses errors.Is and errors.As, wraps only ErrGone, and formats the
// rest with %v, as GO-11 allows.
func Wrap(err error) error {
	if errors.Is(err, ErrGone) {
		return fmt.Errorf("look up: %w", ErrGone)
	}
	var pe *fs.PathError
	if errors.As(err, &pe) {
		return fmt.Errorf("look up %s: %v", pe.Path, err)
	}
	return nil
}
