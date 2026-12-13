// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package thelper

import (
	"testing"
	"testing/synctest"
)

func check(t *testing.T, got, want int) { // want: thelper
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func checkHelped(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("got %d, want %d", got, want)
	}
}

func TestSum(t *testing.T) {
	check(t, 1+1, 2)
	checkHelped(t, 2+2, 4)
	t.Run("sub", func(t *testing.T) { checkHelped(t, 1, 1) })
	synctest.Test(t, func(t *testing.T) { checkHelped(t, 3, 3) })
}
