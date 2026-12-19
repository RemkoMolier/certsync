// SPDX-FileCopyrightText: The certsync authors
// SPDX-License-Identifier: Apache-2.0

// The fixtures for scripts/check-lint.sh: a module of their own, under
// testdata, so ordinary builds and lint runs leave them out.
module lintproof

go 1.27

require (
	github.com/matryer/is v0.0.0
	github.com/stretchr/testify v0.0.0
)

replace (
	github.com/matryer/is => ./fake/is
	github.com/stretchr/testify => ./fake/testify
)
