// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package contextcheck is a fixture for contextcheck (GO-22).
package contextcheck

import "context"

// Run has a context, but calls fresh, which starts a new root.
func Run(ctx context.Context) error {
	if err := step(ctx); err != nil {
		return err
	}
	return fresh() // want: contextcheck
}

func step(ctx context.Context) error { return ctx.Err() }

func fresh() error { return step(context.Background()) }
