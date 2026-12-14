// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package sameline is a fixture for the proof itself: where two linters
// report the same line, the proof must see both findings, so that a
// wanted one can't hide another.
package sameline

import "os"

// Size defers Close before it checks Open's error, which SA5001 reports
// (GO-27), and drops Close's error, which errcheck reports (GO-28).
func Size(name string) (int64, error) {
	f, err := os.Open(name)
	defer f.Close() // want: errcheck staticcheck:SA5001
	if err != nil {
		return 0, err
	}
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}
