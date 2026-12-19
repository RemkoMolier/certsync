// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// Package staticcheck is a fixture for staticcheck: the six style checks
// certsync adds, the default checks the GO rules rely on (rules.go), a
// sample of the other default checks, and the checks it leaves off.
package staticcheck

import (
	"errors"
	"strings"
)

// T is a type for the receiver-name check.
type T struct{}

// A names its receiver t. ST1016 reports at the type's first method.
func (t T) A() {} // want: staticcheck:ST1016

// B names it x.
func (x T) B() {}

// ServeHttp breaks Go's initialisms.
func ServeHttp() {} // want: staticcheck:ST1003

// does something. want: staticcheck:ST1020
func Exported() {}

// a type. want: staticcheck:ST1021
type Other struct{}

// a value. want: staticcheck:ST1022
const Value = 1

// Fail returns an error string that ST1005, a default check, rejects.
func Fail() error {
	return errors.New("Something failed.") // want: staticcheck:ST1005
}

// Has uses strings.Index where S1003, a default check, wants strings.Contains.
func Has(s string) bool {
	return strings.Index(s, "x") != -1 // want: staticcheck:S1003
}

// Trim drops the result of a call without side effects, which SA4017, a
// default check, reports.
func Trim(s string) string {
	strings.TrimSpace(s) // want: staticcheck:SA4017
	return s
}

// Off holds what the checks left off would report: SA9003's empty branch,
// ST1023's redundant type, and QF1001's De Morgan rewrite.
func Off(a, b bool) int {
	var n int = 1
	if !(a && b) {
		n = 2
	}
	if a {
	}
	return n
}
