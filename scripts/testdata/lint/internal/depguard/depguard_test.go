// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

package depguard

import (
	"testing"
	"testing/synctest"

	"github.com/matryer/is"              // want: depguard
	"github.com/stretchr/testify/assert" // want: depguard
)

func TestName(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		assert.Equal(t, "", Name())
	})
}

func TestNameAgain(t *testing.T) {
	is.New(t).Equal("", Name())
}
