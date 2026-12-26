// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build go1.24

package hkdf

import "crypto/subtle"

func withDataIndependentTiming(f func()) {
	subtle.WithDataIndependentTiming(f)
}
