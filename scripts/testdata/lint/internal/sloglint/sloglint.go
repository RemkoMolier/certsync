// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package sloglint is a fixture for sloglint (GO-16).
package sloglint

import "log/slog"

// Installed logs through slog's default logger, which GO-16 forbids.
func Installed(name string) {
	slog.Info("installed", "certificate", name) // want: sloglint
}

// Runner logs through the logger it was given.
type Runner struct{ log *slog.Logger }

// NewRunner takes its logger through the constructor.
func NewRunner(log *slog.Logger) *Runner { return &Runner{log: log} }

// Installed logs through the runner's logger.
func (r *Runner) Installed(name string) {
	r.log.Info("installed", "certificate", name)
}

// Global logs through a package-level logger, which GO-16 forbids too.
func Global() { logger.Info("installed") } // want: sloglint

var logger = slog.New(slog.DiscardHandler) // want: gochecknoglobals
