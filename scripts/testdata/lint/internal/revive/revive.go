// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package revive is a fixture for revive's context-as-argument rule (GO-21).
package revive

import "context"

// Late takes its context last, which GO-21 forbids.
func Late(name string, ctx context.Context) (string, error) { // want: revive
	return name, ctx.Err()
}

// First takes it first.
func First(ctx context.Context, name string) (string, error) {
	return name, ctx.Err()
}
