// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package gochecknoinits is a fixture for gochecknoinits (GO-7).
package gochecknoinits

// Setup is what a caller runs, rather than an init function.
type Setup struct{ ready bool }

// NewSetup sets up through a constructor, as GO-7 asks.
func NewSetup() *Setup { return &Setup{ready: true} }

// Ready says whether it is set up.
func (s *Setup) Ready() bool { return s.ready }

func init() { // want: gochecknoinits
	_ = NewSetup()
}
