// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package forbidigo is a fixture for forbidigo's patterns (GO-14, GO-16,
// SEC-17).
package forbidigo

import (
	"context"
	"log"
	"log/slog"
	"net"
	"net/http"
	"os"
)

// Exit exits outside cmd/certsync, which GO-14 forbids.
func Exit() {
	os.Exit(1) // want: forbidigo
}

// Fatal logs and exits, which GO-14 forbids.
func Fatal() {
	log.Fatal("failed") // want: forbidigo
}

// Print logs through the log package's global logger, which GO-16 forbids.
func Print() {
	log.Printf("printed") // want: forbidigo
}

// Default fetches slog's default logger, which GO-16 forbids.
func Default() *slog.Logger {
	return slog.Default() // want: forbidigo
}

// Listen listens, which SEC-17 forbids. noctx's finding on the same call
// is left out, so it is reported once.
func Listen() error {
	l, err := net.Listen("tcp", "127.0.0.1:0") // want: forbidigo
	if err != nil {
		return err
	}
	return l.Close()
}

// ListenContext listens too.
func ListenContext(ctx context.Context) error {
	var lc net.ListenConfig
	l, err := lc.Listen(ctx, "tcp", "127.0.0.1:0") // want: forbidigo
	if err != nil {
		return err
	}
	return l.Close()
}

// Serve serves HTTP, which SEC-17 forbids.
func Serve() error {
	return http.ListenAndServe("127.0.0.1:0", nil) // want: forbidigo
}

// Dial makes an outgoing connection, which SEC-17 allows.
func Dial(ctx context.Context, logger *slog.Logger) error {
	var d net.Dialer
	c, err := d.DialContext(ctx, "udp", "127.0.0.1:53")
	if err != nil {
		logger.Error("dial", "err", err)
		return err
	}
	return c.Close()
}
