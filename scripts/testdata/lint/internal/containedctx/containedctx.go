// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package containedctx is a fixture for containedctx (GO-22).
package containedctx

import "context"

// Job stores a context, which GO-22 forbids.
type Job struct {
	ctx  context.Context // want: containedctx
	name string
}

// Task takes its context as a parameter instead.
type Task struct{ name string }

// Run uses the stored context.
func (j Job) Run() error { return j.ctx.Err() }

// Name names the job.
func (j Job) Name() string { return j.name }

// Run takes the caller's context.
func (t Task) Run(ctx context.Context) (string, error) { return t.name, ctx.Err() }
