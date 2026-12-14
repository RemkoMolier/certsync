// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package staticcheck

import (
	"errors"
	"io"
	"sync"
)

// The default checks that .golangci.yml names for a GO rule, each next to
// code that keeps the rule.

// AtEnd swaps errors.Is's arguments, which SA1032 reports (GO-12).
func AtEnd(err error) bool {
	return errors.Is(io.EOF, err) // want: staticcheck:SA1032
}

// AtEndChecked passes them in order.
func AtEndChecked(err error) bool {
	return errors.Is(err, io.EOF)
}

// Spawn adds to the WaitGroup inside the goroutine, which SA2000 reports
// (GO-24).
func Spawn(n int) {
	var wg sync.WaitGroup
	for range n {
		go func() {
			wg.Add(1) // want: staticcheck:SA2000
			defer wg.Done()
		}()
	}
	wg.Wait()
}

// SpawnChecked adds before it starts the goroutine.
func SpawnChecked(n int) {
	var wg sync.WaitGroup
	for range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
		}()
	}
	wg.Wait()
}

// Counter is shared state guarded by a lock (GO-25).
type Counter struct {
	mu sync.Mutex
	n  int
}

// Touch locks and unlocks with nothing between, which SA2001 reports.
func (c *Counter) Touch() {
	c.mu.Lock()
	c.mu.Unlock() // want: staticcheck:SA2001
}

// Bump defers a second Lock where it meant Unlock, which SA2003 reports.
// SA2003 sees only a lock held in a variable or a parameter, not in a
// field.
func Bump(mu *sync.Mutex, n *int) {
	mu.Lock()
	defer mu.Lock() // want: staticcheck:SA2003
	*n++
}

// Add holds the lock while it changes the state.
func (c *Counter) Add() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.n++
}

// handle is a resource whose Close can't fail, so errcheck has nothing to
// report on it.
type handle struct{}

// Close releases the handle.
func (*handle) Close() {}

func open(fail bool) (*handle, error) {
	if fail {
		return nil, errors.New("open failed")
	}
	return &handle{}, nil
}

// Use defers Close before it checks whether open failed, which SA5001
// reports (GO-27).
func Use(fail bool) error {
	h, err := open(fail)
	defer h.Close() // want: staticcheck:SA5001
	if err != nil {
		return err
	}
	return nil
}

// UseChecked checks first.
func UseChecked(fail bool) error {
	h, err := open(fail)
	if err != nil {
		return err
	}
	defer h.Close()
	return nil
}
