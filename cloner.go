// Copyright 2024 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build go1.25

package sha3

import "hash"

// Cloner is the standard library's hash.Cloner on Go 1.25 and later.
type Cloner = hash.Cloner
