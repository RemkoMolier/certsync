// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package unused is a fixture for unused, staticcheck's U1000.
package unused

// Used is called from outside the package.
func Used() int { return helper() }

func helper() int { return 1 }

func spare() int { return 2 } // want: unused
