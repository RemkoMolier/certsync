// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package noctx is a fixture for noctx (GO-21).
package noctx

import (
	"context"
	"os/exec"
)

// Reload runs a command that can't be cancelled, which GO-21 forbids.
func Reload() error {
	return exec.Command("true").Run() // want: noctx
}

// ReloadContext runs it under the caller's context.
func ReloadContext(ctx context.Context) error {
	return exec.CommandContext(ctx, "true").Run()
}
